<script lang="ts">
  import { EventsOn } from '../../wailsjs/runtime/runtime'
  import { loadHistory, status as loadStatus, WIP, type History, type Status } from '../lib/api'
  import GraphView from './GraphView.svelte'
  import CommitDetail from './CommitDetail.svelte'
  import WorkingTree from './WorkingTree.svelte'
  import Icon from './Icon.svelte'
  import Console from './Console.svelte'
  import Sidebar from './Sidebar.svelte'
  import MergeEditor from './MergeEditor.svelte'
  import * as act from '../lib/actions'
  import { remote, fetchAll, refreshFetch, pull, push } from '../lib/remote.svelte'
  import { relativeDate } from '../lib/format'

  import FileHistory from './FileHistory.svelte'
  import { selections, views, fileHistories } from '../lib/tabs.svelte'
  import { notify } from '../lib/notify.svelte'
  import { untrack } from 'svelte'
  import { prefs, setSize } from '../lib/prefs.svelte'
  import Splitter from './Splitter.svelte'
  import Settings from './Settings.svelte'
  import { t, tn, parts } from '../lib/i18n.svelte'

  // Mounted once per active tab; id is the tab (repository root).
  let { id }: { id: string } = $props()

  let history = $state<History | null>(null)
  let status = $state<Status | null>(null)
  let error = $state('')
  // Restore this tab's last selection (the view is remounted per tab).
  let selected = $state<string | null>(untrack(() => selections[id] ?? null))
  $effect(() => {
    selections[id] = selected
  })
  let view = $state(untrack(() => views[id] ?? 'graph'))
  $effect(() => {
    views[id] = view
  })
  const fh = untrack(() => {
    fileHistories[id] ??= { rev: '', path: null, commit: null, mode: 'diff', open: [], filter: '' }
    return fileHistories[id] // the reactive proxy, not the literal
  })
  let resolving = $state<string | null>(null) // file open in the merge editor
  let settingsOpen = $state(false)

  const changed = (s: Status | null) => !!s && s.staged.length + s.unstaged.length + s.conflicted.length > 0

  // Fall back to a sensible selection when the current one disappears:
  // after a commit the WIP row goes away, after a reset a commit may vanish.
  function fixSelection() {
    if (!history) return
    const hasWip = changed(status)
    if (selected === WIP && hasWip) return
    const known = (h: string) =>
      history!.commits?.some((c) => c.hash === h) || history!.stashes?.some((s) => s.hash === h)
    if (selected && selected !== WIP && known(selected)) return
    selected = hasWip && !selected ? WIP : history.head.hash || history.commits?.[0]?.hash || (hasWip ? WIP : null)
  }

  // Responses can arrive out of order when events come in bursts.
  let seq = 0
  async function refresh() {
    const id = ++seq
    try {
      const [h, s] = await Promise.all([loadHistory(prefs.hideRemotes), loadStatus()])
      if (id !== seq) return
      // A merge/rebase that just stopped on conflicts: show the WIP panel.
      const opStarted = h.op.kind !== '' && history?.op.kind !== h.op.kind
      history = h
      status = s
      error = ''
      if (opStarted && changed(s)) selected = WIP
      if (!h.op.kind) resolving = null
      fixSelection()
    } catch (e) {
      if (id === seq) error = String(e)
    }
  }

  // F5 and the refresh button also fetch, so Pull and Push show what is
  // pending on the remote; automatic refreshes never touch the network.
  async function reload() {
    if (history?.remotes?.length) await refreshFetch()
    await refresh()
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.key !== 'F5') return
    e.preventDefault() // the webview would reload the whole app
    if (!remote.busy) reload()
  }

  let statusSeq = 0
  async function refreshStatus() {
    const id = ++statusSeq
    try {
      const s = await loadStatus()
      if (id !== statusSeq) return
      status = s
      fixSelection()
    } catch (e) {
      error = String(e)
    }
  }

  // Events from every tab arrive here; react only to this one's.
  $effect(() => {
    refresh()
    const offs = [
      EventsOn('repo:changed', (tab: string) => tab === id && refresh()),
      EventsOn('worktree:changed', (tab: string) => tab === id && refreshStatus()),
    ]
    return () => offs.forEach((off) => off())
  })

  // Open the file history at path, browsing rev ('' = HEAD) with commit
  // (when given) selected; folders down to the file are expanded.
  function openHistory(path: string, rev = '', commit: string | null = null) {
    const dirs = path.split('/').slice(0, -1).map((_, i, parts) => parts.slice(0, i + 1).join('/'))
    fh.rev = rev
    fh.path = path
    fh.commit = commit
    fh.filter = ''
    fh.open = [...new Set([...fh.open, ...dirs])]
    view = 'files'
  }

  function showInGraph(hash: string) {
    if (!history?.commits?.some((c) => c.hash === hash)) {
      notify('info', t('That commit is not in the graph (are remote branches hidden?).'))
      return
    }
    selected = hash
    view = 'graph'
  }

  const wip = $derived(
    status && changed(status)
      ? {
          files: new Set([...status.staged, ...status.unstaged, ...status.conflicted].map((c) => c.path)).size,
          staged: status.staged.length,
        }
      : null,
  )

  // Pane resizing: sizes are clamped so the graph keeps a usable width.
  let startSize = 0
  const clamp = (v: number, lo: number, hi: number) => Math.min(Math.max(v, lo), Math.max(lo, hi))
  const resizeSidebar = (d: number) => setSize('sidebar', clamp(startSize + d, 140, 420))
  const resizeDetail = (d: number) => setSize('detail', clamp(startSize - d, 320, window.innerWidth - prefs.sidebar - 360))

  const opNames: Record<string, string> = {
    merge: 'Merge',
    rebase: 'Rebase',
    'cherry-pick': 'Cherry-pick',
    revert: 'Revert',
  }
  const conflictCount = $derived(status?.conflicted.length ?? 0)
  const cur = $derived(history?.branches?.find((b) => b.current))
  const hasRemotes = $derived(!!history?.remotes?.length)

  const branchLabel = $derived(
    history ? history.head.branch || (history.head.hash ? t('detached HEAD at {hash}', { hash: history.head.hash.slice(0, 7) }) : '') : '',
  )
</script>

<svelte:window {onkeydown} />

<div class="repo-view">
  <header>
    {#if history}
      <span class="repo" title={history.root}>{history.name}</span>
      {#if branchLabel}<span class="branch"><Icon name="branch" />{branchLabel}</span>{/if}
      <div class="views" role="tablist" aria-label={t('View')}>
        <button role="tab" aria-selected={view === 'graph'} class:on={view === 'graph'} onclick={() => (view = 'graph')}>
          <Icon name="branch" /> {t('Graph')}
        </button>
        <button role="tab" aria-selected={view === 'files'} class:on={view === 'files'} onclick={() => (view = 'files')}>
          <Icon name="history" /> {t('File history')}
        </button>
      </div>
      {#if view === 'graph'}<span class="count">{tn(history.commits?.length ?? 0, '{n} commit', '{n} commits')}</span>{/if}
    {/if}
    {#if history}
      <div class="remote-tools">
        <span class="fetched" title={t('The ↑↓ counters reflect the remote as of the last fetch')}>
          {history.lastFetch
            ? t('fetched {when}', { when: relativeDate(history.lastFetch) })
            : hasRemotes
              ? t('not fetched yet')
              : t('no remotes')}
        </span>
        <button disabled={!!remote.busy || !hasRemotes} onclick={fetchAll} title={t('Download updates from the remotes')}>
          {#if remote.busy === 'fetch'}<span class="spin"></span>{:else}<Icon name="fetch" />{/if} Fetch
        </button>
        <button
          disabled={!!remote.busy || !cur?.upstream}
          onclick={() => pull(history!)}
          title={cur?.upstream
            ? t('Fetch and integrate {upstream}', { upstream: cur.upstream })
            : t('The current branch has no remote branch')}
        >
          {#if remote.busy === 'pull'}<span class="spin"></span>{:else}<Icon name="down" />{/if} Pull
          {#if cur?.behind}<span class="count-badge">{cur.behind}</span>{/if}
        </button>
        <button
          disabled={!!remote.busy || !cur || !hasRemotes}
          onclick={() => push(history!)}
          title={cur?.upstream ? t('Push to {upstream}', { upstream: cur.upstream }) : t('Publish the branch to a remote')}
        >
          {#if remote.busy === 'push'}<span class="spin"></span>{:else}<Icon name="up" />{/if}
          {cur && !cur.upstream ? t('Publish') : 'Push'}
          {#if cur?.ahead}<span class="count-badge">{cur.ahead}</span>{/if}
        </button>
      </div>
    {/if}
    <button class="refresh" onclick={() => (settingsOpen = true)} title={t('Git settings')}><Icon name="gear" /></button>
    <button class="refresh" disabled={!!remote.busy} onclick={reload} title={t('Refresh and fetch (F5)')}>
      {#if remote.busy === 'fetch'}<span class="spin"></span>{:else}<Icon name="refresh" />{/if}
    </button>
  </header>

  {#if history?.op.kind}
    {@const op = history.op}
    <div class="op-banner" class:clean={conflictCount === 0}>
      <Icon name="alert" size={14} />
      <span>
        <b>{t('{op} in progress:', { op: opNames[op.kind] })}</b>
        {#each parts(op.kind === 'rebase' ? t('{theirs} onto {ours}') : t('{theirs} into {ours}'), { theirs: op.theirs, ours: op.ours }) as p}{#if p.key}<code
              >{p.text}</code
            >{:else}{p.text}{/if}{/each}{#if op.kind === 'rebase' && op.total}
          · {t('step {step} of {total}', { step: op.step, total: op.total })}{/if}
        ·
        {conflictCount
          ? tn(conflictCount, '{n} file with conflicts', '{n} files with conflicts')
          : t('conflicts resolved, you can continue')}
      </span>
      <span class="spacer"></span>
      <button onclick={() => ((selected = WIP), (view = 'graph'))}>{t('View changes')}</button>
      <button onclick={() => act.abortOp(op.kind)}>{t('Abort')}</button>
      <button class="primary" disabled={conflictCount > 0} onclick={act.continueOp}>{t('Continue')}</button>
    </div>
  {/if}

  {#if error}
    <p class="error">{error}</p>
  {:else if history}
    <div class="stage">
      {#if view === 'files'}
        <FileHistory {history} tab={id} ongraph={showInGraph} />
      {:else}
        <div class="panes" class:detail-hidden={prefs.detailHidden} style="--sidebar-w: {prefs.sidebar}px; --detail-w: {prefs.detail}px">
          <Sidebar {history} {selected} onselect={(h) => (selected = h)} />
          <Splitter direction="col" onstart={() => (startSize = prefs.sidebar)} ondrag={resizeSidebar} />
          <GraphView {history} {selected} {wip} onselect={(h) => (selected = h)} />
          {#if !prefs.detailHidden}
            <Splitter direction="col" onstart={() => (startSize = prefs.detail)} ondrag={resizeDetail} />
            <aside>
              {#if selected === WIP && status}
                <WorkingTree
                  {status}
                  op={history.op}
                  hasHead={!!history.head.hash}
                  onresolve={(p) => (resolving = p)}
                  onhistory={(p) => openHistory(p)}
                />
              {:else if selected}
                <CommitDetail hash={selected} onselect={(h) => (selected = h)} onhistory={(p, h) => openHistory(p, h, h)} />
              {/if}
            </aside>
          {/if}
        </div>
      {/if}
      {#if settingsOpen}
        <Settings onclose={() => ((settingsOpen = false), refresh())} />
      {/if}
      {#if resolving}
        <MergeEditor path={resolving} op={history.op} onclose={() => (resolving = null)} />
      {/if}
    </div>
  {:else}
    <p class="loading">{t('Loading history…')}</p>
  {/if}
  <Console />
</div>

<style>
  .repo-view {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
  }
  header {
    display: flex;
    align-items: center;
    gap: 14px;
    height: 42px;
    padding: 0 14px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }
  .repo {
    font-weight: 700;
    font-size: 14px;
  }
  .branch {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    padding: 2px 8px;
    border-radius: 4px;
    background: var(--bg-selected);
  }
  .count {
    font-size: 12px;
    color: var(--fg-dim);
  }
  .remote-tools {
    margin-left: auto;
    display: flex;
    align-items: center;
    gap: 6px;
  }
  .remote-tools button {
    display: flex;
    align-items: center;
    gap: 5px;
    height: 26px;
    padding: 0 10px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  .remote-tools button:hover:not(:disabled) {
    border-color: var(--accent);
  }
  .remote-tools button:disabled {
    opacity: 0.45;
    cursor: default;
  }
  .fetched {
    font-size: 11px;
    color: var(--fg-faint);
    margin-right: 4px;
  }
  .count-badge {
    font-size: 10.5px;
    padding: 0 5px;
    border-radius: 8px;
    background: var(--accent);
    color: var(--on-accent);
    font-weight: 700;
  }
  .spin {
    width: 11px;
    height: 11px;
    border: 2px solid var(--fg-faint);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
  .refresh {
    background: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--fg);
    font-size: 15px;
    width: 30px;
    height: 26px;
    cursor: pointer;
    display: grid;
    place-items: center;
  }
  .refresh:hover:not(:disabled) {
    background: var(--bg-hover);
  }
  .refresh:disabled {
    cursor: default;
  }
  .stage {
    flex: 1;
    min-height: 0;
    display: flex;
    overflow: hidden;
    position: relative; /* anchors the merge editor and settings overlays */
  }
  .panes {
    flex: 1;
    min-width: 0;
    display: grid;
    grid-template-columns: var(--sidebar-w) 1px minmax(0, 1fr) 1px var(--detail-w);
    grid-template-rows: minmax(0, 1fr);
    overflow: hidden;
  }
  .panes.detail-hidden {
    grid-template-columns: var(--sidebar-w) 1px minmax(0, 1fr);
  }
  .views {
    display: flex;
    border: 1px solid var(--border);
    border-radius: 4px;
    overflow: hidden;
  }
  .views button {
    display: flex;
    align-items: center;
    gap: 5px;
    height: 24px;
    padding: 0 10px;
    border: none;
    background: var(--bg);
    color: var(--fg-dim);
    font-size: 12px;
    cursor: pointer;
  }
  .views button + button {
    border-left: 1px solid var(--border);
  }
  .views button:hover:not(.on) {
    color: var(--fg);
  }
  .views button.on {
    background: var(--bg-selected);
    color: var(--fg);
  }
  .op-banner {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 6px 14px;
    background: color-mix(in srgb, var(--del) 18%, var(--bg-raised));
    border-bottom: 1px solid var(--del);
    font-size: 12.5px;
    flex-shrink: 0;
  }
  .op-banner.clean {
    background: color-mix(in srgb, var(--add) 14%, var(--bg-raised));
    border-bottom-color: var(--add);
  }
  .op-banner code {
    font-family: var(--mono);
    font-size: 12px;
  }
  .op-banner .spacer {
    flex: 1;
  }
  .op-banner button {
    padding: 3px 12px;
    border-radius: 4px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  .op-banner button.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
  .op-banner button:disabled {
    opacity: 0.45;
    cursor: default;
  }
  aside {
    min-height: 0;
    background: var(--bg-panel);
  }
  .loading,
  .error {
    flex: 1;
    margin: 0;
    padding: 24px;
    color: var(--fg-dim);
  }
  .error {
    color: var(--del);
    white-space: pre-wrap;
  }
</style>
