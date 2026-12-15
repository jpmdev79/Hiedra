<script lang="ts">
  import * as api from '../lib/api'
  import type { Operation } from '../lib/api'
  import { confirm } from '../lib/confirm.svelte'
  import { run } from '../lib/notify.svelte'
  import { untrack } from 'svelte'
  import Icon from './Icon.svelte'
  import Tokens from './Tokens.svelte'
  import DiffView from './DiffView.svelte'
  import { highlight, langFor, type Tok } from '../lib/highlight'
  import { t, tn, parts } from '../lib/i18n.svelte'

  let { path, op, onclose }: { path: string; op: Operation; onclose: () => void } = $props()

  type Side = 'ours' | 'theirs'
  type Block =
    | { kind: 'common'; text: string }
    | {
        kind: 'conflict'
        ours: string
        base: string
        theirs: string
        result: string
        resolved: boolean
        applied: Side[] // order in which sides were accepted
        ignored: Side[]
      }

  let blocks = $state<Block[]>([])
  let loading = $state(true)
  let error = $state('')
  let wholeFileOnly = $state(false)
  // A side without a version deleted the file; taking it deletes it.
  let hasOurs = $state(true)
  let hasTheirs = $state(true)
  let keptDiff = $state('') // wholeFileOnly: what the side that kept the file changed

  $effect(() => {
    const p = path
    loading = true
    api
      .conflictFor(p)
      .then((c) => {
        wholeFileOnly = !c.hasOurs || !c.hasTheirs
        hasOurs = c.hasOurs
        hasTheirs = c.hasTheirs
        keptDiff = c.diff ?? ''
        blocks = (c.segments ?? []).map((s) =>
          s.conflict
            ? {
                kind: 'conflict',
                ours: s.ours ?? '',
                base: s.base ?? '',
                theirs: s.theirs ?? '',
                result: s.base ?? '',
                resolved: false,
                applied: [],
                ignored: [],
              }
            : { kind: 'common', text: s.text ?? '' },
        )
      })
      .catch((e) => (error = String(e)))
      .finally(() => (loading = false))
  })

  const conflicts = $derived(blocks.filter((b) => b.kind === 'conflict'))
  const pending = $derived(conflicts.filter((b) => b.kind === 'conflict' && !b.resolved).length)

  // Labels: during a rebase "ours" is the branch being rebased onto.
  const oursLabel = $derived(op.kind === 'rebase' ? t('{name} (target)', { name: op.ours }) : op.ours || 'HEAD')
  const theirsLabel = $derived(op.kind === 'rebase' ? t('{name} (your commit)', { name: op.theirs }) : op.theirs || t('incoming'))

  // Accepting one side replaces the chunk; accepting the other too appends
  // it, so both versions end up in the order they were clicked.
  function accept(b: Block, side: Side) {
    if (b.kind !== 'conflict' || b.applied.includes(side)) return
    b.result = b.applied.length ? b.result + b[side] : b[side]
    b.applied.push(side)
    b.ignored = b.ignored.filter((s) => s !== side)
    b.resolved = true
  }

  function ignore(b: Block, side: Side) {
    if (b.kind !== 'conflict') return
    if (!b.ignored.includes(side)) b.ignored.push(side)
    const other: Side = side === 'ours' ? 'theirs' : 'ours'
    if (b.applied.includes(other) || b.ignored.includes(other)) b.resolved = true
  }

  function reset(b: Block) {
    if (b.kind !== 'conflict') return
    Object.assign(b, { result: b.base, resolved: false, applied: [], ignored: [] })
  }

  function acceptAll(side: Side) {
    for (const b of blocks) if (b.kind === 'conflict') reset(b), accept(b, side)
  }

  // Mark code that scrolls sideways so CSS can keep its last line clear of
  // the horizontal scrollbar (a textarea's height is fixed by `rows`, so
  // the bar would cover the line). The argument is the text, to recheck
  // when it changes from code (accepting a side).
  function hscroll(el: HTMLElement, _text: string) {
    const check = () => el.classList.toggle('hscroll', el.scrollWidth > el.clientWidth)
    const ro = new ResizeObserver(check)
    ro.observe(el)
    el.addEventListener('input', check)
    check()
    return {
      update: () => requestAnimationFrame(check),
      destroy() {
        ro.disconnect()
        el.removeEventListener('input', check)
      },
    }
  }

  // --- syntax colours ----------------------------------------------------------
  // Each column is highlighted as a whole file (common blocks plus that
  // column's version of every conflict) and then cut back into blocks. The
  // result column is redone shortly after typing stops; until then a block
  // whose text no longer matches its tokens is shown plain, never with
  // stale colours.

  interface Piece {
    src: string // the text these tokens were made from
    toks: Tok[][]
  }
  let pieces = $state<{ ours: Piece[]; theirs: Piece[]; result: Piece[] } | null>(null)
  let hlSeq = 0

  function asFile(texts: string[]) {
    // Every block must end its last line, or it would merge with the next.
    const norm = texts.map((x) => (x && !x.endsWith('\n') ? x + '\n' : x))
    const counts = norm.map((x) => (x ? x.split('\n').length - 1 : 0))
    return {
      code: norm.join(''),
      split(lines: Tok[][]): Piece[] {
        let at = 0
        return counts.map((n, i) => ({ src: texts[i], toks: lines.slice(at, (at += n)) }))
      },
    }
  }

  $effect(() => {
    const cols = blocks.map((b) => (b.kind === 'common' ? [b.text, b.text, b.text] : [b.ours, b.theirs, b.result]))
    const lang = langFor(path)
    if (!lang || !cols.length) return
    const run = () => {
      const id = ++hlSeq
      const docs = [0, 1, 2].map((k) => asFile(cols.map((c) => c[k])))
      highlight(lang, docs.map((d) => d.code)).then((r) => {
        if (id !== hlSeq || !r) return
        pieces = { ours: docs[0].split(r[0]), theirs: docs[1].split(r[1]), result: docs[2].split(r[2]) }
      })
    }
    const timer = setTimeout(run, untrack(() => pieces) ? 150 : 0)
    return () => clearTimeout(timer)
  })

  // Keeps the coloured copy under a result textarea scrolled with it.
  function follow(el: HTMLTextAreaElement) {
    const sync = () => {
      const under = el.previousElementSibling
      if (under) under.scrollLeft = el.scrollLeft
    }
    el.addEventListener('scroll', sync)
    return { destroy: () => el.removeEventListener('scroll', sync) }
  }

  const rows = (s: string) => Math.max(1, s.split('\n').length - (s.endsWith('\n') ? 1 : 0))

  async function save() {
    if (pending > 0) {
      const ok = await confirm({
        title: t('Unresolved conflicts remain'),
        message: tn(
          pending,
          '{n} block will be saved with the base text (from before both changes). Save anyway?',
          '{n} blocks will be saved with the base text (from before both changes). Save anyway?',
        ),
        action: t('Save'),
        commands: [`git add -- ${path}`],
      })
      if (!ok) return
    }
    const content = blocks.map((b) => (b.kind === 'common' ? b.text : b.result)).join('')
    if (await run(() => api.saveResolution(path, content))) onclose()
  }

  async function wholeFile(side: Side) {
    if (await run(() => api.resolveWith(side, [path]))) onclose()
  }

  // wholeFileOnly: the side that still has the file, and the one that deleted it.
  const keepSide = $derived<Side | null>(hasOurs ? 'ours' : hasTheirs ? 'theirs' : null)
  const deleteSide = $derived<Side>(hasOurs ? 'theirs' : 'ours')
  const keptLabel = $derived(keepSide === 'ours' ? oursLabel : theirsLabel)
  const deletedLabel = $derived(keepSide === 'ours' ? theirsLabel : oursLabel)
</script>

<div class="editor" role="dialog" aria-label={t('Resolve conflicts in {path}', { path })}>
  <header>
    <Icon name="alert" size={14} />
    <span class="path">{path}</span>
    {#if !loading && !wholeFileOnly}
      <span class="pending" class:done={pending === 0}>
        {pending === 0 ? t('All conflicts resolved') : t('{pending} of {total} conflicts unresolved', { pending, total: conflicts.length })}
      </span>
    {/if}
    <span class="spacer"></span>
    {#if wholeFileOnly}
      {#if !loading && keepSide}
        <button onclick={() => wholeFile(keepSide)} title="git checkout --{keepSide}">{t('Keep the version from {name}', { name: keptLabel })}</button>
      {/if}
      <button class="danger" disabled={loading} onclick={() => wholeFile(deleteSide)} title="git rm">{t('Delete the file')}</button>
      <button onclick={onclose}>{t('Cancel')}</button>
    {:else}
      <button onclick={() => acceptAll('ours')}>{t('All ours')}</button>
      <button onclick={() => acceptAll('theirs')}>{t('All theirs')}</button>
      <button onclick={onclose}>{t('Cancel')}</button>
      <button class="primary" onclick={save} disabled={loading}>{t('Save and mark resolved')}</button>
    {/if}
  </header>

  {#if error}
    <p class="msg error">{error}</p>
  {:else if loading}
    <p class="msg">{t('Loading…')}</p>
  {:else if wholeFileOnly}
    <div class="whole">
      <p class="msg">
        {#each parts(
          keepSide
            ? t('{deleted} deleted this file and {kept} changed it. Git can’t merge a deletion with changes, so you choose: keep the file with the changes from {kept}, or delete it and lose them. Below are the changes {kept} made since the two branches split.')
            : t('Both branches deleted this file. Deleting it ({cmd}) resolves the conflict.'),
          { deleted: deletedLabel, kept: keptLabel, cmd: 'git rm' },
        ) as part}{#if part.key === 'cmd'}<code>{part.text}</code>{:else if part.key}<b>{part.text}</b>{:else}{part.text}{/if}{/each}
      </p>
      {#if keptDiff}
        <div class="kept-diff"><DiffView text={keptDiff} {path} /></div>
      {/if}
    </div>
  {:else}
    <div class="cols head">
      <div class="col-title ours">{t('Ours · {label}', { label: oursLabel })}</div>
      <div class="col-title">{t('Result')}</div>
      <div class="col-title theirs">{t('Theirs · {label}', { label: theirsLabel })}</div>
    </div>
    {#snippet code(p: Piece | undefined, text: string)}{#if p && p.src === text && text}{#each p.toks as line, j}{#if j}{'\n'}{/if}<Tokens
            toks={line}
          />{/each}{:else}{text || ' '}{/if}{/snippet}
    <div class="body">
      {#each blocks as b, i (i)}
        {#if b.kind === 'common'}
          <div class="cols common">
            <pre class="side" use:hscroll={b.text}>{@render code(pieces?.ours[i], b.text)}</pre>
            <div class="ta" class:colored={!!pieces}>
              {#if pieces}<pre class="under" aria-hidden="true">{@render code(pieces.result[i], b.text)}</pre>{/if}
              <textarea class="result" rows={rows(b.text)} bind:value={b.text} spellcheck="false" use:hscroll={b.text} use:follow
              ></textarea>
            </div>
            <pre class="side" use:hscroll={b.text}>{@render code(pieces?.theirs[i], b.text)}</pre>
          </div>
        {:else}
          <div class="cols conflict" class:resolved={b.resolved}>
            <div class="side-wrap ours" class:used={b.applied.includes('ours')} class:ignored={b.ignored.includes('ours')}>
              <div class="tools">
                <button title={t('Discard this side')} onclick={() => ignore(b, 'ours')}><Icon name="x" /></button>
                <button class="take" title={t('Accept our block')} onclick={() => accept(b, 'ours')}>»</button>
              </div>
              <pre class="side" use:hscroll={b.ours}>{@render code(pieces?.ours[i], b.ours)}</pre>
            </div>
            <div class="result-wrap">
              <div class="tools center">
                <span>{b.resolved ? t('resolved') : t('conflict')}</span>
                <button title={t('Revert to the base text')} onclick={() => reset(b)}><Icon name="refresh" /></button>
              </div>
              <div class="ta" class:colored={!!pieces}>
                {#if pieces}<pre class="under" aria-hidden="true">{@render code(pieces.result[i], b.result)}</pre>{/if}
                <textarea
                  class="result"
                  rows={rows(b.result)}
                  bind:value={b.result}
                  oninput={() => (b.resolved = true)}
                  spellcheck="false"
                  use:hscroll={b.result}
                  use:follow
                ></textarea>
              </div>
            </div>
            <div class="side-wrap theirs" class:used={b.applied.includes('theirs')} class:ignored={b.ignored.includes('theirs')}>
              <div class="tools">
                <button class="take" title={t('Accept their block')} onclick={() => accept(b, 'theirs')}>«</button>
                <button title={t('Discard this side')} onclick={() => ignore(b, 'theirs')}><Icon name="x" /></button>
              </div>
              <pre class="side" use:hscroll={b.theirs}>{@render code(pieces?.theirs[i], b.theirs)}</pre>
            </div>
          </div>
        {/if}
      {/each}
    </div>
  {/if}
</div>

<style>
  .editor {
    position: absolute;
    inset: 0;
    z-index: 40;
    display: flex;
    flex-direction: column;
    background: var(--bg);
  }
  header {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 8px 12px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
    color: var(--del-fg);
  }
  .path {
    font-family: var(--mono);
    color: var(--fg);
    font-weight: 600;
  }
  .pending {
    font-size: 12px;
    color: var(--mod);
  }
  .pending.done {
    color: var(--add-fg);
  }
  .spacer {
    flex: 1;
  }
  header button {
    padding: 4px 12px;
    border-radius: 4px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  header button.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
  header button.danger {
    border-color: var(--del);
    color: var(--del-fg);
  }
  header button:disabled {
    opacity: 0.5;
    cursor: default;
  }
  .msg {
    padding: 20px;
    color: var(--fg-dim);
  }
  .whole {
    display: flex;
    flex-direction: column;
    min-height: 0;
    flex: 1;
  }
  .whole .msg {
    max-width: 90ch;
    margin: 0;
    line-height: 1.5;
  }
  .kept-diff {
    flex: 1;
    min-height: 0;
    overflow: auto;
    border-top: 1px solid var(--border);
  }
  .msg.error {
    color: var(--del-fg);
  }
  .cols {
    display: grid;
    grid-template-columns: 1fr 1fr 1fr;
  }
  .cols > * {
    min-width: 0;
  }
  .cols.head {
    border-bottom: 1px solid var(--border);
    background: var(--bg-panel);
    padding-right: 10px; /* scrollbar of .body */
  }
  .col-title {
    padding: 5px 12px;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--fg-dim);
    text-align: center;
  }
  .col-title.ours {
    color: var(--accent);
  }
  .col-title.theirs {
    color: var(--add-fg);
  }
  .body {
    flex: 1;
    overflow: auto;
    font-family: var(--mono);
    font-size: 12px;
    line-height: 18px;
  }
  pre,
  textarea {
    margin: 0;
    padding: 0 10px;
    font: inherit;
    line-height: 18px;
    white-space: pre;
    overflow-x: auto;
  }
  .side {
    color: var(--fg-dim);
  }
  /* Room between the code and a horizontal scrollbar (10px, style.css). A
     pre grows to fit the bar; a textarea doesn't, so it needs the bar's
     height too. */
  pre:global(.hscroll) {
    padding-bottom: 4px;
  }
  textarea:global(.hscroll) {
    padding-bottom: 14px;
  }
  .common > * {
    border-right: 1px solid var(--border);
  }
  textarea.result {
    width: 100%;
    display: block;
    resize: none;
    border: none;
    background: transparent;
    color: var(--fg);
    user-select: text;
    overflow-y: hidden;
  }
  /* Coloured result: the highlighted text sits under a transparent
     textarea with identical metrics, so editing works as before. */
  .ta {
    position: relative;
    min-width: 0;
  }
  .under {
    position: absolute;
    inset: 0;
    overflow: hidden;
    pointer-events: none;
    color: var(--fg);
  }
  .colored textarea.result {
    position: relative;
    color: transparent;
    caret-color: var(--fg);
  }
  textarea.result:focus {
    outline: 1px solid var(--accent);
    outline-offset: -1px;
  }
  .conflict {
    margin: 6px 0;
    border-top: 1px solid var(--border);
    border-bottom: 1px solid var(--border);
  }
  .side-wrap,
  .result-wrap {
    display: flex;
    flex-direction: column;
    padding-bottom: 4px;
  }
  .side-wrap.ours {
    background: color-mix(in srgb, var(--accent) 12%, transparent);
  }
  .side-wrap.theirs {
    background: color-mix(in srgb, var(--add) 12%, transparent);
  }
  .side-wrap .side {
    color: var(--fg);
  }
  .side-wrap.used {
    opacity: 0.55;
  }
  .side-wrap.ignored {
    opacity: 0.3;
    text-decoration: line-through;
  }
  .result-wrap {
    background: color-mix(in srgb, var(--del) 14%, transparent);
    border-left: 1px solid var(--border);
    border-right: 1px solid var(--border);
  }
  .resolved .result-wrap {
    background: var(--bg-panel);
  }
  .tools {
    display: flex;
    justify-content: flex-end;
    gap: 2px;
    padding: 2px 6px;
    font-family: var(--sans);
  }
  .theirs .tools {
    justify-content: flex-start;
  }
  .tools.center {
    justify-content: space-between;
    align-items: center;
    font-size: 10.5px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
    color: var(--del-fg);
  }
  .resolved .tools.center {
    color: var(--add-fg);
  }
  .tools button {
    display: grid;
    place-items: center;
    min-width: 22px;
    height: 20px;
    padding: 0 4px;
    border: 1px solid transparent;
    border-radius: 3px;
    background: none;
    color: var(--fg-dim);
    cursor: pointer;
    font-size: 14px;
    line-height: 1;
  }
  .tools button:hover {
    border-color: var(--border);
    color: var(--fg);
  }
  .tools button.take {
    color: var(--fg);
    font-weight: 700;
    border-color: var(--border);
    background: var(--bg-raised);
  }
</style>
