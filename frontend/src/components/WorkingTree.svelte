<script lang="ts">
  import * as api from '../lib/api'
  import type { Change, HunkOp, Operation, Status } from '../lib/api'
  import { confirm } from '../lib/confirm.svelte'
  import { draftFor } from '../lib/draft.svelte'
  import { tabs } from '../lib/tabs.svelte'
  import DiffView, { type HunkAction } from './DiffView.svelte'
  import Icon from './Icon.svelte'
  import { stashChanges } from '../lib/actions'
  import { openMenu } from '../lib/menu.svelte'
  import { t, tn } from '../lib/i18n.svelte'

  let { status, op, hasHead, onresolve, onhistory }: {
    status: Status
    op: Operation // merge, rebase… in progress (kind '' when none)
    hasHead: boolean
    onresolve: (path: string) => void // open the merge editor
    onhistory: (path: string) => void // open the file history view
  } = $props()

  // Conflicts where only one side still has the file (the other deleted it,
  // or it was renamed away there): the side that kept it, null if neither.
  // These have nothing to merge line by line: the file is kept or deleted.
  type Side = 'ours' | 'theirs'
  const keptBy: Record<string, Side | null> = { UD: 'ours', AU: 'ours', DU: 'theirs', UA: 'theirs', DD: null }
  const oneSided = (c: Change) => !!c.conflict && c.conflict in keptBy
  const contentConflicts = $derived(status.conflicted.filter((c) => !oneSided(c)))
  const deleteConflicts = $derived(status.conflicted.filter(oneSided))

  const oursName = $derived(op.ours || 'HEAD')
  const theirsName = $derived(op.theirs || t('incoming'))
  const sideName = (s: Side) => (s === 'ours' ? oursName : theirsName)
  const other = (s: Side): Side => (s === 'ours' ? 'theirs' : 'ours')
  // The side whose version is "delete": the one without the file.
  const deleteSide = (c: Change): Side => other(keptBy[c.conflict!] ?? 'theirs')

  function deleteNote(c: Change) {
    const kept = keptBy[c.conflict!]
    return kept
      ? t('deleted in {name}', { name: sideName(other(kept)) })
      : t('deleted in both')
  }

  async function keepAll() {
    const by = (s: Side) => deleteConflicts.filter((c) => keptBy[c.conflict!] === s).map((c) => c.path)
    await run(async () => {
      for (const s of ['ours', 'theirs'] as Side[]) if (by(s).length) await api.resolveWith(s, by(s))
    })
  }

  async function deleteAll() {
    const paths = deleteConflicts.map((c) => c.path)
    const ok = await confirm({
      title: t('Delete files'),
      message: tn(
        paths.length,
        'The file will be deleted, and the changes the other branch made to it will be lost.',
        'The {n} files will be deleted, and the changes the other branch made to them will be lost.',
      ),
      commands: [`git rm -- ${paths.join(' ')}`],
      action: t('Delete'),
    })
    if (!ok) return
    await run(async () => {
      for (const s of ['ours', 'theirs'] as Side[]) {
        const group = deleteConflicts.filter((c) => deleteSide(c) === s).map((c) => c.path)
        if (group.length) await api.resolveWith(s, group)
      }
    })
  }

  // During a merge or rebase the files the other branch deleted cleanly can
  // number hundreds; they're folded into one row so the conflicts stay visible.
  let showDeleted = $state(false)
  const foldDeleted = $derived(op.kind !== '' && status.staged.filter((c) => c.status === 'D').length > 1)
  const stagedShown = $derived(foldDeleted ? status.staged.filter((c) => c.status !== 'D') : status.staged)
  const stagedDeleted = $derived(foldDeleted ? status.staged.filter((c) => c.status === 'D') : [])

  // New files have no history yet; a staged rename has it under the old name.
  const historyMenu = (e: MouseEvent, c: Change) => {
    const isNew = c.status === '?' || c.status === 'A'
    openMenu(e, [{
      label: t('Show file history'),
      action: () => onhistory(c.oldPath || c.path),
      disabled: isNew || !hasHead,
      hint: isNew ? t('no commits') : undefined,
    }])
  }

  // The panel is remounted per tab, so the draft is fixed for its lifetime.
  const draft = draftFor(tabs.active)

  let error = $state('')
  let busy = $state(false)
  let sel = $state<{ path: string; staged: boolean } | null>(null)
  let diff = $state<string | null>(null)

  const total = $derived(status.staged.length + status.unstaged.length + status.conflicted.length)

  // Keep the selected file if it still exists; otherwise pick the first one.
  const selected = $derived.by(() => {
    const list = (staged: boolean) => (staged ? status.staged : status.unstaged)
    if (sel) {
      const c = list(sel.staged).find((c) => c.path === sel!.path)
      if (c) return { change: c, staged: sel.staged }
    }
    if (status.unstaged.length) return { change: status.unstaged[0], staged: false }
    if (stagedShown.length) return { change: stagedShown[0], staged: true }
    if (status.staged.length) return { change: status.staged[0], staged: true }
    return null
  })

  // Reload the diff whenever the status refreshes (files changed on disk)
  // or the selection moves. Late responses are dropped.
  let seq = 0
  $effect(() => {
    const s = selected
    void status // dependency: refresh on every new status
    const id = ++seq
    if (!s) {
      diff = null
      return
    }
    api
      .workingDiff(s.change, s.staged)
      .then((d) => id === seq && (diff = d))
      .catch((e) => id === seq && (diff = String(e)))
  })

  async function run(fn: () => Promise<unknown>) {
    error = ''
    busy = true
    try {
      await fn()
    } catch (e) {
      error = String(e)
    } finally {
      busy = false
    }
  }

  async function discardFile(c: Change) {
    await run(async () => {
      const commands = await api.discardPlan([c.path])
      const message = c.status === '?'
        ? t('The untracked file {path} will be deleted. This cannot be undone.', { path: c.path })
        : t('The unstaged changes to {path} will be lost. This cannot be undone.', { path: c.path })
      const ok = await confirm({
        title: t('Discard changes'),
        message,
        commands,
        action: t('Discard'),
      })
      if (ok) await api.discard([c.path])
    })
  }

  async function onhunk(i: number, op: HunkOp) {
    if (!diff) return
    const d = diff
    await run(async () => {
      if (op === 'discard') {
        const cmd = await api.hunkPlan(d, i, op)
        const ok = await confirm({
          title: t('Discard hunk'),
          message: t('This hunk will be removed from the file in the working tree. This cannot be undone.'),
          commands: [cmd],
          action: t('Discard'),
        })
        if (!ok) return
      }
      await api.applyHunk(d, i, op)
    })
  }

  const hunkActions = $derived<HunkAction[]>(
    selected?.staged
      ? [{ op: 'unstage', label: t('Unstage hunk') }]
      : [
          { op: 'stage', label: t('Stage hunk') },
          { op: 'discard', label: t('Discard'), danger: true },
        ],
  )

  // --- commit box -----------------------------------------------------------

  let saved: { summary: string; body: string } | null = null

  async function toggleAmend() {
    if (draft.amend) {
      saved = { summary: draft.summary, body: draft.body }
      await run(async () => {
        const msg = await api.lastCommitMessage()
        const [summary, ...rest] = msg.split('\n')
        draft.summary = summary
        draft.body = rest.join('\n').trim()
      })
    } else if (saved) {
      draft.summary = saved.summary
      draft.body = saved.body
      saved = null
    }
  }

  const stageAllFirst = $derived(status.staged.length === 0 && status.unstaged.length > 0 && !draft.amend)
  const canCommit = $derived(
    !busy &&
      draft.summary.trim() !== '' &&
      status.conflicted.length === 0 &&
      (draft.amend || status.staged.length > 0 || stageAllFirst),
  )
  const commitLabel = $derived(
    draft.amend
      ? t('Amend last commit')
      : stageAllFirst
        ? t('Stage all and commit ({n})', { n: status.unstaged.length })
        : tn(status.staged.length, 'Commit {n} file', 'Commit {n} files'),
  )

  async function doCommit() {
    if (!canCommit) return
    await run(async () => {
      await api.commit(draft.summary, draft.body, draft.amend, stageAllFirst)
      draft.summary = ''
      draft.body = ''
      draft.amend = false
      saved = null
    })
  }

  function commitKeys(e: KeyboardEvent) {
    if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) {
      e.preventDefault()
      doCommit()
    }
  }

  const isSel = (c: Change, staged: boolean) =>
    selected?.staged === staged && selected.change.path === c.path
</script>

<div class="wt">
  {#if error}
    <div class="error">
      <span>{error}</span>
      <button onclick={() => (error = '')} title={t('Close')}><Icon name="x" /></button>
    </div>
  {/if}

  <div class="lists">
    {#if contentConflicts.length}
      <section>
        <header><h3 class="conflict">{t('Conflicts ({n})', { n: contentConflicts.length })}</h3></header>
        <ul>
          {#each contentConflicts as c (c.path)}
            <li class="conflicted">
              <button class="file" onclick={() => onresolve(c.path)} oncontextmenu={(e) => historyMenu(e, c)} title={t('Open the conflict editor')}>
                <span class="status s-U">U</span>
                <span class="path">{c.path}</span>
              </button>
              <span class="actions always">
                <button class="small accent" disabled={busy} onclick={() => onresolve(c.path)}>{t('Resolve…')}</button>
                <button class="small" disabled={busy} title="git checkout --ours" onclick={() => run(() => api.resolveWith('ours', [c.path]))}>{t('Ours')}</button>
                <button class="small" disabled={busy} title="git checkout --theirs" onclick={() => run(() => api.resolveWith('theirs', [c.path]))}>{t('Theirs')}</button>
                <button class="small" disabled={busy} title={t('I already resolved it in my editor (git add)')} onclick={() => run(() => api.markResolved([c.path]))}><Icon name="check" /></button>
              </span>
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    {#if deleteConflicts.length}
      <section>
        <header>
          <h3 class="conflict" title={t('One branch deleted these files and the other changed them: keep each file with its changes, or delete it.')}>
            {t('Deleted in one branch ({n})', { n: deleteConflicts.length })}
          </h3>
          {#if deleteConflicts.some((c) => keptBy[c.conflict!])}
            <button class="small" disabled={busy} onclick={keepAll}>{t('Keep all')}</button>
          {/if}
          <button class="small" disabled={busy} onclick={deleteAll}>{t('Delete all')}</button>
        </header>
        <ul>
          {#each deleteConflicts as c (c.path)}
            {@const kept = keptBy[c.conflict!]}
            <li class="conflicted">
              <button class="file" onclick={() => onresolve(c.path)} oncontextmenu={(e) => historyMenu(e, c)} title={t('See what would be lost')}>
                <span class="status s-D">D</span>
                <span class="path">{c.path}</span>
                <span class="why">{deleteNote(c)}</span>
              </button>
              <span class="actions always">
                {#if kept}
                  <button
                    class="small"
                    disabled={busy}
                    title={t('Keep the version from {name}', { name: sideName(kept) }) + ` (git checkout --${kept})`}
                    onclick={() => run(() => api.resolveWith(kept, [c.path]))}
                  >{t('Keep')}</button>
                {/if}
                <button class="small" disabled={busy} title="git rm" onclick={() => run(() => api.resolveWith(deleteSide(c), [c.path]))}>{t('Delete')}</button>
              </span>
            </li>
          {/each}
        </ul>
      </section>
    {/if}

    <section>
      <header>
        <h3>{t('Unstaged ({n})', { n: status.unstaged.length })}</h3>
        {#if status.unstaged.length}
          <button class="small" disabled={busy} onclick={() => run(api.stageAll)}>{t('Stage all')}</button>
        {/if}
      </header>
      <ul>
        {#each status.unstaged as c (c.path)}
          <li class:active={isSel(c, false)}>
            <button class="file" onclick={() => (sel = { path: c.path, staged: false })} oncontextmenu={(e) => historyMenu(e, c)}>
              <span class="status s-{c.status === '?' ? 'A' : c.status}">{c.status === '?' ? 'N' : c.status}</span>
              <span class="path" title={c.path}>{c.path}</span>
            </button>
            <span class="actions">
              <button class="icon" disabled={busy} title={t('Discard changes')} onclick={() => discardFile(c)}>
                <Icon name="trash" />
              </button>
              <button class="small" disabled={busy} onclick={() => run(() => api.stage([c.path]))}>{t('Stage')}</button>
            </span>
          </li>
        {:else}
          <li class="none">{t('Nothing pending')}</li>
        {/each}
      </ul>
    </section>

    <section>
      <header>
        <h3>{t('Staged ({n})', { n: status.staged.length })}</h3>
        {#if status.staged.length}
          <button class="small" disabled={busy} onclick={() => run(api.unstageAll)}>{t('Unstage all')}</button>
        {/if}
      </header>
      <ul>
        {#if stagedDeleted.length}
          <li class="folded">
            <button class="file" onclick={() => (showDeleted = !showDeleted)} aria-expanded={showDeleted}>
              <span class="caret" class:open={showDeleted}>›</span>
              <span class="status s-D">D</span>
              <span class="path">{tn(stagedDeleted.length, '{n} file deleted', '{n} files deleted')}</span>
            </button>
          </li>
          {#if showDeleted}
            {#each stagedDeleted as c (c.path)}
              <li class="nested" class:active={isSel(c, true)}>
                <button class="file" onclick={() => (sel = { path: c.path, staged: true })} oncontextmenu={(e) => historyMenu(e, c)}>
                  <span class="status s-D">D</span>
                  <span class="path" title={c.path}>{c.path}</span>
                </button>
                <span class="actions">
                  <button class="small" disabled={busy} onclick={() => run(() => api.unstage([c.path]))}>{t('Unstage')}</button>
                </span>
              </li>
            {/each}
          {/if}
        {/if}
        {#each stagedShown as c (c.path)}
          <li class:active={isSel(c, true)}>
            <button class="file" onclick={() => (sel = { path: c.path, staged: true })} oncontextmenu={(e) => historyMenu(e, c)}>
              <span class="status s-{c.status}">{c.status}</span>
              <span class="path" title={c.oldPath ? `${c.oldPath} → ${c.path}` : c.path}>
                {#if c.oldPath}<span class="old">{c.oldPath} →</span>{/if}{c.path}
              </span>
            </button>
            <span class="actions">
              <button class="small" disabled={busy} onclick={() => run(() => api.unstage([c.path]))}>{t('Unstage')}</button>
            </span>
          </li>
        {:else}
          {#if !stagedDeleted.length}<li class="none">{t('Nothing staged')}</li>{/if}
        {/each}
      </ul>
    </section>
  </div>

  <div class="diff">
    {#if selected}
      <div class="diff-title">
        <span class="tag">{selected.staged ? t('stage') : t('working tree')}</span>{selected.change.path}
      </div>
      {#if diff === null}
        <p class="dim">{t('Loading…')}</p>
      {:else}
        <DiffView text={diff} {hunkActions} {onhunk} />
      {/if}
    {:else if total === 0}
      <p class="dim">{t('No uncommitted changes.')}</p>
    {/if}
  </div>

  <form class="commit" onsubmit={(e) => (e.preventDefault(), doCommit())}>
    <div class="summary-row">
      <input
        class="summary"
        placeholder={t('Commit summary')}
        bind:value={draft.summary}
        onkeydown={commitKeys}
        maxlength="200"
      />
      <span class="count" class:warn={draft.summary.length > 72}>{draft.summary.length}</span>
    </div>
    <textarea placeholder={t('Description (optional)')} rows="3" bind:value={draft.body} onkeydown={commitKeys}></textarea>
    <div class="commit-row">
      <label title={hasHead ? '' : t('No commits yet')}>
        <input type="checkbox" bind:checked={draft.amend} onchange={toggleAmend} disabled={!hasHead} />
        {t('Amend')}
      </label>
      <button
        type="button"
        class="secondary"
        disabled={busy || total === 0}
        onclick={() => stashChanges(status.unstaged.some((c) => c.status === '?'))}
        title={t('Save the changes in a stash and clean the working tree')}
      >
        <Icon name="stash" /> {t('Stash')}
      </button>
      <span class="hint">Ctrl+Enter</span>
      <button type="submit" class="primary" disabled={!canCommit}>{commitLabel}</button>
    </div>
  </form>
</div>

<style>
  .wt {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }
  .error {
    display: flex;
    gap: 8px;
    align-items: flex-start;
    padding: 8px 12px;
    background: color-mix(in srgb, var(--del) 18%, var(--bg-panel));
    border-bottom: 1px solid var(--del);
    color: var(--del-fg);
    font-size: 12px;
    white-space: pre-wrap;
    user-select: text;
  }
  .error span {
    flex: 1;
  }
  .error button {
    background: none;
    border: none;
    color: inherit;
    cursor: pointer;
  }
  .lists {
    max-height: 40%;
    overflow-y: auto;
    flex-shrink: 0;
    border-bottom: 1px solid var(--border);
  }
  section {
    padding: 8px 12px 6px;
  }
  section header {
    display: flex;
    align-items: center;
    gap: 4px;
    margin-bottom: 4px;
  }
  section header h3 {
    flex: 1;
  }
  h3 {
    margin: 0;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--fg-dim);
    font-weight: 500;
  }
  h3.conflict {
    color: var(--del-fg);
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }
  li {
    display: flex;
    align-items: center;
    border-radius: 4px;
  }
  li:hover {
    background: var(--bg-hover);
  }
  li.active {
    background: var(--bg-selected);
  }
  li.none {
    color: var(--fg-faint);
    font-size: 12px;
    padding: 2px 6px;
  }
  li.none:hover {
    background: none;
  }
  .file {
    flex: 1;
    min-width: 0;
    display: flex;
    gap: 8px;
    padding: 3px 6px;
    background: none;
    border: none;
    color: var(--fg);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }
  .status {
    width: 14px;
    font-family: var(--mono);
    font-weight: 700;
    flex-shrink: 0;
  }
  .s-A { color: var(--add); }
  .s-D { color: var(--del); }
  .s-M { color: var(--mod); }
  .s-R, .s-C, .s-T { color: var(--accent); }
  .s-U { color: var(--del); }
  .path {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .old {
    color: var(--fg-dim);
    margin-right: 4px;
  }
  .caret {
    width: 10px;
    color: var(--fg-faint);
    transition: transform 0.1s;
  }
  .caret.open {
    transform: rotate(90deg);
  }
  li.folded .path {
    color: var(--fg-dim);
  }
  li.nested .file {
    padding-left: 24px;
  }
  .why {
    flex-shrink: 0;
    color: var(--fg-dim);
    font-size: 11px;
  }
  .actions {
    display: flex;
    gap: 4px;
    padding-right: 4px;
    opacity: 0;
  }
  li:hover .actions,
  li.active .actions,
  .actions.always {
    opacity: 1;
  }
  button.small.accent {
    border-color: var(--del);
    color: var(--del-fg);
  }
  button.small {
    font-size: 11px;
    padding: 1px 8px;
    border-radius: 3px;
    border: 1px solid var(--border);
    background: var(--bg-raised);
    color: var(--fg);
    cursor: pointer;
  }
  button.small:hover:not(:disabled) {
    border-color: var(--accent);
  }
  button.icon {
    display: grid;
    place-items: center;
    width: 22px;
    height: 20px;
    background: none;
    border: none;
    border-radius: 3px;
    color: var(--fg-dim);
    cursor: pointer;
  }
  button.icon:hover:not(:disabled) {
    color: var(--del-fg);
    background: color-mix(in srgb, var(--del) 20%, transparent);
  }
  button:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .diff {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }
  .diff-title {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
    font-family: var(--mono);
    font-size: 12px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
  }
  .tag {
    font-family: var(--sans);
    font-size: 10px;
    text-transform: uppercase;
    padding: 0 5px;
    border-radius: 3px;
    background: var(--bg-selected);
    color: var(--fg-dim);
  }
  .dim {
    padding: 12px 14px;
    color: var(--fg-dim);
  }
  .commit {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 10px 12px;
    border-top: 1px solid var(--border);
    background: var(--bg-raised);
    flex-shrink: 0;
  }
  .summary-row {
    position: relative;
  }
  input.summary,
  textarea {
    width: 100%;
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--fg);
    font: 13px var(--sans);
    padding: 6px 8px;
    user-select: text;
  }
  input.summary {
    padding-right: 40px;
    font-weight: 600;
  }
  textarea {
    resize: vertical;
    min-height: 44px;
  }
  input.summary:focus,
  textarea:focus {
    outline: none;
    border-color: var(--accent);
  }
  .count {
    position: absolute;
    right: 8px;
    top: 50%;
    transform: translateY(-50%);
    font-size: 11px;
    color: var(--fg-faint);
  }
  .count.warn {
    color: var(--mod);
  }
  .commit-row {
    display: flex;
    align-items: center;
    gap: 10px;
    font-size: 12px;
  }
  .commit-row label {
    display: flex;
    align-items: center;
    gap: 5px;
    cursor: pointer;
  }
  .hint {
    color: var(--fg-faint);
    font-size: 11px;
    margin-left: auto;
  }
  .secondary {
    display: flex;
    align-items: center;
    gap: 5px;
    padding: 5px 10px;
    border-radius: 4px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  .secondary:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .primary {
    padding: 6px 14px;
    border-radius: 4px;
    border: none;
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
    cursor: pointer;
  }
</style>
