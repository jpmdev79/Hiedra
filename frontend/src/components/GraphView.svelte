<script lang="ts">
  import { WIP, type History, type Ref, type Row } from '../lib/api'
  import { laneColor, relativeDate, fullDate, shortHash } from '../lib/format'
  import GraphCell from './GraphCell.svelte'
  import Icon from './Icon.svelte'
  import { openMenu } from '../lib/menu.svelte'
  import { rowItems } from '../lib/menus'
  import { prefs, setDetailHidden, setHideRemotes } from '../lib/prefs.svelte'
  import { t, tn } from '../lib/i18n.svelte'

  let { history, selected, onselect, wip }: {
    history: History
    selected: string | null
    onselect: (hash: string) => void
    wip: { files: number; staged: number } | null // uncommitted changes, if any
  } = $props()

  const ROW = 28
  const LANE = 16
  const OVERSCAN = 10

  const commits = $derived(history.commits ?? [])
  const rows = $derived(history.rows ?? [])
  // The WIP row sits right above HEAD, linked to it with a dashed line. Lanes
  // that enter HEAD's row from above pass straight through it.
  const headIndex = $derived(commits.findIndex((c) => c.hash === history.head.hash))
  const wipAt = $derived(wip ? Math.max(headIndex, 0) : -1) // display index
  const wipRow = $derived.by((): Row | null => {
    if (!wip) return null
    const head = headIndex >= 0 ? rows[headIndex] : null
    const through = (head?.up ?? []).filter((s, k, all) => all.findIndex((o) => o.from === s.from) === k)
    const used = new Set(through.map((s) => s.from))
    let col = head?.col ?? 0
    if (used.has(col)) for (col = 0; used.has(col); col++);
    const pass = through.map((s) => ({ from: s.from, to: s.from, color: s.color }))
    return { col, color: head?.color ?? 0, up: pass, down: pass, width: Math.max(col + 1, ...pass.map((s) => s.from + 1)) }
  })
  const count = $derived(commits.length + (wip ? 1 : 0))
  const commitAt = (d: number) => (wipAt >= 0 && d > wipAt ? d - 1 : d)
  const displayOf = (i: number) => (wipAt >= 0 && i >= wipAt ? i + 1 : i)

  const graphWidth = $derived(
    // At least wide enough for the "Graph" column header.
    Math.max(56, Math.min(Math.max(...rows.map((r) => r.width), wipRow?.width ?? 1, 1) * LANE + 8, 360)),
  )

  interface Badge {
    label: string
    kind: Ref['kind'] | 'head'
    current: boolean
    remote: boolean // local branch whose remote twin points at the same commit
  }

  // Group refs by commit; a local branch and its remote twin on the same
  // commit collapse into one badge.
  const badges = $derived.by(() => {
    const byHash = new Map<string, Badge[]>()
    const refs = history.refs ?? []
    const add = (hash: string, b: Badge) => {
      const list = byHash.get(hash) ?? []
      list.push(b)
      byHash.set(hash, list)
    }
    const localAt = new Set(refs.filter((r) => r.kind === 'branch').map((r) => `${r.target} ${r.name}`))
    const remoteAt = new Set(
      refs.filter((r) => r.kind === 'remote').map((r) => `${r.target} ${r.name.replace(/^[^/]+\//, '')}`),
    )
    if (history.head.hash && !history.head.branch) {
      add(history.head.hash, { label: 'HEAD', kind: 'head', current: true, remote: false })
    }
    for (const r of refs) {
      if (r.kind === 'remote' && prefs.hideRemotes) continue
      if (r.kind === 'remote' && localAt.has(`${r.target} ${r.name.replace(/^[^/]+\//, '')}`)) continue
      add(r.target, {
        label: r.name,
        kind: r.kind,
        current: r.kind === 'branch' && r.name === history.head.branch,
        remote: r.kind === 'branch' && remoteAt.has(`${r.target} ${r.name}`),
      })
    }
    for (const list of byHash.values()) list.sort((a, b) => Number(b.current) - Number(a.current))
    return byHash
  })

  let scroller: HTMLDivElement
  let scrollTop = $state(0)
  let viewport = $state(600)
  const start = $derived(Math.max(0, Math.floor(scrollTop / ROW) - OVERSCAN))
  const end = $derived(Math.min(count, Math.ceil((scrollTop + viewport) / ROW) + OVERSCAN))
  const selectedIndex = $derived(
    selected === WIP ? wipAt : displayOf(commits.findIndex((c) => c.hash === selected)),
  )
  const visible = $derived(
    Array.from({ length: Math.max(0, end - start) }, (_, k) => start + k).map((d) =>
      d === wipAt ? { d, wip: true as const } : { d, wip: false as const, i: commitAt(d) },
    ),
  )

  function scrollIntoView(i: number, center = false) {
    const top = i * ROW
    const outside = top < scroller.scrollTop || top + ROW > scroller.scrollTop + viewport
    if (center && outside) scroller.scrollTop = top - viewport / 2
    else if (top < scroller.scrollTop) scroller.scrollTop = top
    else if (top + ROW > scroller.scrollTop + viewport) scroller.scrollTop = top + ROW - viewport
  }

  // Selection can change from outside (sidebar, parent links): bring it into
  // view, centred, when it isn't visible.
  $effect(() => {
    const i = selectedIndex
    if (scroller && i >= 0) scrollIntoView(i, true)
  })

  // --- search: highlight matches and jump between them ----------------------

  let searchOpen = $state(false)
  let query = $state('')
  let searchInput = $state<HTMLInputElement>()
  const q = $derived(query.trim().toLowerCase())

  const refNames = $derived.by(() => {
    const m = new Map<string, string[]>()
    for (const r of history.refs ?? []) m.set(r.target, [...(m.get(r.target) ?? []), r.name.toLowerCase()])
    return m
  })

  // Commit indices matching the query: subject, author, hash prefix or ref.
  const matches = $derived.by(() => {
    if (!q) return [] as number[]
    const out: number[] = []
    commits.forEach((c, i) => {
      if (
        c.subject.toLowerCase().includes(q) ||
        c.authorName.toLowerCase().includes(q) ||
        c.authorEmail.toLowerCase().includes(q) ||
        c.hash.startsWith(q) ||
        refNames.get(c.hash)?.some((n) => n.includes(q))
      )
        out.push(i)
    })
    return out
  })
  const matchSet = $derived(new Set(matches))
  const matchPos = $derived(matches.indexOf(commits.findIndex((c) => c.hash === selected)))

  function jump(dir: 1 | -1) {
    if (!matches.length) return
    const cur = commits.findIndex((c) => c.hash === selected)
    let next: number
    if (dir === 1) next = matches.find((i) => i > cur) ?? matches[0]
    else next = [...matches].reverse().find((i) => i < cur) ?? matches[matches.length - 1]
    onselect(commits[next].hash)
  }

  function openSearch() {
    searchOpen = true
    queueMicrotask(() => searchInput?.select())
  }

  function closeSearch() {
    searchOpen = false
    query = ''
    scroller?.focus()
  }

  function searchKeys(e: KeyboardEvent) {
    if (e.key === 'Enter') {
      e.preventDefault()
      jump(e.shiftKey ? -1 : 1)
    } else if (e.key === 'Escape') {
      e.preventDefault()
      closeSearch()
    }
  }

  function globalKeys(e: KeyboardEvent) {
    if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'f') {
      e.preventDefault()
      openSearch()
    } else if ((e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'b') {
      e.preventDefault()
      setDetailHidden(!prefs.detailHidden)
    }
  }

  // Splits text around case-insensitive occurrences of the query.
  function parts(text: string): { t: string; hit: boolean }[] {
    if (!q) return [{ t: text, hit: false }]
    const out: { t: string; hit: boolean }[] = []
    const lower = text.toLowerCase()
    let i = 0
    for (let j = lower.indexOf(q); j >= 0; j = lower.indexOf(q, j + q.length)) {
      if (j > i) out.push({ t: text.slice(i, j), hit: false })
      out.push({ t: text.slice(j, j + q.length), hit: true })
      i = j + q.length
    }
    if (i < text.length) out.push({ t: text.slice(i), hit: false })
    return out
  }

  function onkeydown(e: KeyboardEvent) {
    const step = { ArrowDown: 1, ArrowUp: -1, PageDown: 20, PageUp: -20 }[e.key]
    if (step === undefined || count === 0) return
    e.preventDefault()
    const d = Math.min(count - 1, Math.max(0, selectedIndex + step))
    onselect(d === wipAt ? WIP : commits[commitAt(d)].hash)
    scrollIntoView(d)
  }
</script>

<svelte:window onkeydown={globalKeys} />

<div class="graph" style="--graph-w: {graphWidth}px">
  <div class="toolbar">
    {#if searchOpen}
      <div class="search">
        <Icon name="search" />
        <input
          bind:this={searchInput}
          bind:value={query}
          onkeydown={searchKeys}
          placeholder={t('Search message, author, hash or branch')}
          spellcheck="false"
        />
        <span class="hits">
          {#if q}{matches.length ? t('{pos} of {total}', { pos: matchPos >= 0 ? matchPos + 1 : '–', total: matches.length }) : t('No results')}{/if}
        </span>
        <button title={t('Previous (Shift+Enter)')} disabled={!matches.length} onclick={() => jump(-1)}><Icon name="up" /></button>
        <button title={t('Next (Enter)')} disabled={!matches.length} onclick={() => jump(1)}><Icon name="down" /></button>
        <button title={t('Close (Esc)')} onclick={closeSearch}><Icon name="x" /></button>
      </div>
    {:else}
      <button class="open-search" onclick={openSearch} title={t('Search (Ctrl+F)')}><Icon name="search" /> {t('Search')}</button>
    {/if}
    <label class="toggle" title={t('Remove origin/* branches and the commits only on them from the graph')}>
      <input type="checkbox" checked={prefs.hideRemotes} onchange={(e) => setHideRemotes(e.currentTarget.checked)} />
      {t('Hide remotes')}
    </label>
    <button
      class="panel-toggle"
      class:on={!prefs.detailHidden}
      onclick={() => setDetailHidden(!prefs.detailHidden)}
      title={prefs.detailHidden ? t('Show commit details (Ctrl+B)') : t('Hide commit details (Ctrl+B)')}
    ><Icon name="panel" /></button>
  </div>
  <div class="header">
    <span>{t('Graph')}</span><span>{t('Description')}</span><span class="author">{t('Author')}</span><span class="date">{t('Date')}</span><span>{t('Commit')}</span>
  </div>
  <div
    class="scroller"
    bind:this={scroller}
    bind:clientHeight={viewport}
    onscroll={() => (scrollTop = scroller.scrollTop)}
    {onkeydown}
    tabindex="0"
    role="listbox"
    aria-label={t('Commit history')}
  >
    {#if count === 0}
      <p class="empty">{t('This repository has no commits yet.')}</p>
    {/if}
    <div class="spacer" style="height: {count * ROW}px">
      {#each visible as item (item.wip ? WIP : commits[item.i].hash)}
        {#if item.wip && wip && wipRow}
          <!-- svelte-ignore a11y_click_events_have_key_events (keyboard handled by the listbox) -->
          <div
            class="row wip"
            class:selected={selected === WIP}
            style="top: {item.d * ROW}px"
            onclick={() => onselect(WIP)}
            role="option"
            aria-selected={selected === WIP}
            tabindex="-1"
          >
            <GraphCell
              row={wipRow}
              width={graphWidth}
              height={ROW}
              lane={LANE}
              isHead={false}
              isMerge={false}
              wipTo={headIndex >= 0 ? rows[headIndex].col : null}
            />
            <span class="desc">
              <span class="wip-label">// WIP</span>
              <span class="subject">
                {wip.staged
                  ? tn(wip.files, '{n} changed file · {staged} staged', '{n} changed files · {staged} staged', { staged: wip.staged })
                  : tn(wip.files, '{n} changed file', '{n} changed files')}
              </span>
            </span>
            <span class="author"></span><span class="date"></span><span></span>
          </div>
        {:else if !item.wip}
        {@const i = item.i}
        {@const c = commits[i]}
        {@const row = rows[i]}
        <!-- svelte-ignore a11y_click_events_have_key_events (keyboard handled by the listbox) -->
        <div
          class="row"
          class:selected={c.hash === selected}
          class:head={c.hash === history.head.hash}
          class:match={matchSet.has(i)}
          class:dim={q !== '' && !matchSet.has(i)}
          style="top: {item.d * ROW}px"
          onclick={() => onselect(c.hash)}
          oncontextmenu={(e) => (onselect(c.hash), openMenu(e, rowItems(history, c.hash)))}
          role="option"
          aria-selected={c.hash === selected}
          tabindex="-1"
        >
          <GraphCell
            {row}
            width={graphWidth}
            height={ROW}
            lane={LANE}
            isHead={c.hash === history.head.hash}
            isMerge={c.parents.length > 1}
            wipAbove={!!wip && i === headIndex}
          />
          <span class="desc">
            {#each badges.get(c.hash) ?? [] as b}
              <span
                class="badge {b.kind}"
                class:current={b.current}
                style="--c: {laneColor(row.color)}"
                title={b.kind === 'remote' ? t('Remote branch') : b.kind === 'tag' ? t('Tag') : t('Local branch')}
              >
                {#if b.current}<Icon name="check" />{/if}
                {#if b.kind === 'tag'}<Icon name="tag" />{/if}{b.label}{#if b.remote}<span class="cloud" title={t('In sync with remote')}><Icon name="cloud" /></span>{/if}
              </span>
            {/each}
            <span class="subject">{#each parts(c.subject) as p}{#if p.hit}<mark>{p.t}</mark>{:else}{p.t}{/if}{/each}</span>
          </span>
          <span class="author" title={c.authorEmail}>{c.authorName}</span>
          <span class="date" title={fullDate(c.authorTime)}>{relativeDate(c.authorTime)}</span>
          <span class="hash">{shortHash(c.hash)}</span>
        </div>
        {/if}
      {/each}
    </div>
  </div>
</div>

<style>
  .graph {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-width: 0;
    --cols: var(--graph-w) minmax(0, 1fr) 150px 120px 70px;
    container-type: inline-size;
  }
  /* Narrow graph pane: drop author, then date, so the description keeps room. */
  @container (max-width: 720px) {
    .header,
    .row {
      --cols: var(--graph-w) minmax(120px, 1fr) 110px 64px;
    }
    .author {
      display: none;
    }
  }
  @container (max-width: 520px) {
    .header,
    .row {
      --cols: var(--graph-w) minmax(120px, 1fr) 64px;
    }
    .date {
      display: none;
    }
  }
  .toolbar {
    display: flex;
    align-items: center;
    gap: 10px;
    height: 32px;
    padding: 0 8px;
    border-bottom: 1px solid var(--border);
    background: var(--bg-panel);
    flex-shrink: 0;
  }
  .open-search {
    display: flex;
    align-items: center;
    gap: 6px;
    height: 22px;
    padding: 0 8px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg-dim);
    font-size: 12px;
    cursor: pointer;
  }
  .search {
    flex: 1;
    max-width: 520px;
    display: flex;
    align-items: center;
    gap: 6px;
    height: 24px;
    padding: 0 4px 0 8px;
    border: 1px solid var(--accent);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg-dim);
  }
  .search input {
    flex: 1;
    min-width: 0;
    border: none;
    background: none;
    color: var(--fg);
    font-size: 12.5px;
    outline: none;
    user-select: text;
  }
  .hits {
    font-size: 11px;
    color: var(--fg-dim);
    white-space: nowrap;
  }
  .search button {
    display: grid;
    place-items: center;
    width: 20px;
    height: 20px;
    border: none;
    border-radius: 3px;
    background: none;
    color: var(--fg-dim);
    cursor: pointer;
  }
  .search button:hover:not(:disabled) {
    background: var(--bg-hover);
    color: var(--fg);
  }
  .search button:disabled {
    opacity: 0.4;
  }
  .toggle {
    margin-left: auto;
    display: flex;
    align-items: center;
    gap: 5px;
    font-size: 12px;
    color: var(--fg-dim);
    cursor: pointer;
  }
  .panel-toggle {
    display: grid;
    place-items: center;
    width: 24px;
    height: 22px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg-dim);
    cursor: pointer;
  }
  .panel-toggle:hover {
    border-color: var(--accent);
    color: var(--fg);
  }
  .panel-toggle.on {
    color: var(--fg);
  }
  .row.dim {
    opacity: 0.45;
  }
  .row.match {
    box-shadow: inset 3px 0 0 var(--mod);
  }
  mark {
    background: color-mix(in srgb, var(--mod) 45%, transparent);
    color: var(--fg);
    border-radius: 2px;
  }
  .header,
  .row {
    display: grid;
    grid-template-columns: var(--cols);
    align-items: center;
    column-gap: 10px;
    padding-right: 12px;
  }
  .header {
    height: 30px;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--fg-dim);
    border-bottom: 1px solid var(--border);
    background: var(--bg-raised);
  }
  .header span:first-child {
    padding-left: 10px;
  }
  .scroller {
    flex: 1;
    overflow-y: auto;
    position: relative;
    outline: none;
  }
  .spacer {
    position: relative;
  }
  .row {
    position: absolute;
    left: 0;
    right: 0;
    height: 28px;
    cursor: default;
    font-size: 13px;
    white-space: nowrap;
  }
  .row:hover {
    background: var(--bg-hover);
  }
  .row.selected {
    background: var(--bg-selected);
  }
  .row.head .subject {
    font-weight: 600;
  }
  .desc {
    display: flex;
    align-items: center;
    gap: 5px;
    overflow: hidden;
  }
  .subject {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .author,
  .date,
  .hash {
    overflow: hidden;
    text-overflow: ellipsis;
    color: var(--fg-dim);
  }
  .hash {
    font-family: var(--mono);
    font-size: 12px;
  }
  .badge {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
    font-size: 11px;
    padding: 1px 7px;
    border-radius: 4px;
    border: 1px solid var(--c);
    background: color-mix(in srgb, var(--c) 18%, transparent);
    color: var(--fg);
    max-width: 220px;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .badge.remote {
    border-style: dashed;
    color: var(--fg-dim);
  }
  .badge.tag {
    border-radius: 10px;
  }
  .badge.head {
    border-color: var(--fg);
    background: var(--bg-raised);
  }
  .badge.current {
    font-weight: 700;
    background: color-mix(in srgb, var(--c) 40%, transparent);
  }
  .cloud {
    display: inline-flex;
    opacity: 0.7;
  }
  .row.wip .subject {
    font-style: italic;
    color: var(--fg-dim);
  }
  .wip-label {
    font-family: var(--mono);
    font-weight: 700;
    color: var(--mod);
  }
  .empty {
    padding: 24px;
    color: var(--fg-dim);
  }
</style>
