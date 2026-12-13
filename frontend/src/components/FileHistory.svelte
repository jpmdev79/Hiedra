<script lang="ts">
  // `git log -p --follow -- <file>` as three panes: the files of a branch,
  // the commits that touched the selected file, and what one of them did to it.
  import { tick, untrack } from 'svelte'
  import { fileAt, fileDiff, fileLog, fileTree, type FileCommit, type FileContent, type History } from '../lib/api'
  import { fileHistories } from '../lib/tabs.svelte'
  import { fullDate, relativeDate, shortHash } from '../lib/format'
  import { prefs, setFhTreeHidden, setSize } from '../lib/prefs.svelte'
  import { openMenu } from '../lib/menu.svelte'
  import { highlight, langFor, type Tok } from '../lib/highlight'
  import DiffView from './DiffView.svelte'
  import Tokens from './Tokens.svelte'
  import Icon from './Icon.svelte'
  import Splitter from './Splitter.svelte'
  import { t, tn } from '../lib/i18n.svelte'

  let {
    history,
    tab,
    ongraph,
  }: { history: History; tab: string; ongraph: (hash: string) => void } = $props()

  // This tab's view state lives in tabs.svelte.ts (RepoView creates it and
  // also changes it, e.g. to open a file from a menu).
  const fh = $derived(fileHistories[tab])

  const rev = $derived(fh.rev || 'HEAD')

  // --- revision picker -------------------------------------------------------

  const remotes = $derived(history.refs?.filter((r) => r.kind === 'remote').map((r) => r.name) ?? [])
  const tags = $derived(history.refs?.filter((r) => r.kind === 'tag').map((r) => r.name) ?? [])
  const branches = $derived(history.branches?.map((b) => b.name) ?? [])
  // A commit opened from elsewhere (a commit's file list) isn't a ref.
  const isCommit = $derived(!!fh.rev && ![...branches, ...remotes, ...tags].includes(fh.rev))
  const headLabel = $derived(`HEAD (${history.head.branch || shortHash(history.head.hash)})`)

  function pickRev(r: string) {
    fh.rev = r
    fh.commit = null
  }

  // --- tree ------------------------------------------------------------------

  interface Node {
    name: string
    path: string
    dir: boolean
    children: Node[]
  }

  let paths = $state<string[] | null>(null)
  let treeError = $state('')
  let treeSeq = 0

  // Reload when the revision changes and whenever the repository does
  // (history is replaced on every refresh).
  $effect(() => {
    const r = rev
    void history
    const id = ++treeSeq
    fileTree(r)
      .then((p) => {
        if (id !== treeSeq) return
        paths = p ?? []
        treeError = ''
      })
      .catch((e) => {
        if (id !== treeSeq) return
        paths = null
        treeError = String(e)
      })
  })

  const root = $derived.by(() => {
    const top: Node = { name: '', path: '', dir: true, children: [] }
    const dirs = new Map<string, Node>([['', top]])
    for (const p of paths ?? []) {
      let parent = top
      const parts = p.split('/')
      for (let i = 0; i < parts.length - 1; i++) {
        const dp = parts.slice(0, i + 1).join('/')
        let d = dirs.get(dp)
        if (!d) {
          d = { name: parts[i], path: dp, dir: true, children: [] }
          dirs.set(dp, d)
          parent.children.push(d)
        }
        parent = d
      }
      parent.children.push({ name: parts[parts.length - 1], path: p, dir: false, children: [] })
    }
    const sort = (n: Node) => {
      n.children.sort((a, b) => (a.dir !== b.dir ? (a.dir ? -1 : 1) : a.name.localeCompare(b.name)))
      n.children.forEach(sort)
    }
    sort(top)
    return top
  })

  const openSet = $derived(new Set(fh.open))

  // The rows currently visible: children of expanded folders only.
  const rows = $derived.by(() => {
    const out: { node: Node; depth: number }[] = []
    const walk = (n: Node, depth: number) => {
      for (const c of n.children) {
        out.push({ node: c, depth })
        if (c.dir && openSet.has(c.path)) walk(c, depth + 1)
      }
    }
    walk(root, 0)
    return out
  })

  const MAX_MATCHES = 500
  const matches = $derived.by(() => {
    const q = fh.filter.trim().toLowerCase()
    if (!q) return null
    return (paths ?? []).filter((p) => p.toLowerCase().includes(q))
  })

  function toggle(dir: string) {
    fh.open = openSet.has(dir) ? fh.open.filter((d) => d !== dir) : [...fh.open, dir]
  }

  function pickFile(p: string) {
    if (p === fh.path) return
    fh.path = p
    fh.commit = null
  }

  // --- commits of the selected file -------------------------------------------

  let commits = $state<FileCommit[] | null>(null)
  let logError = $state('')
  let logSeq = 0
  let loadedFor = '' // rev and path of the list shown; refreshes keep it on screen

  $effect(() => {
    const r = rev
    const p = fh.path
    void history
    const id = ++logSeq
    if (!p) {
      commits = null
      loadedFor = ''
      return
    }
    if (loadedFor !== r + '\0' + p) {
      commits = null
      loadedFor = r + '\0' + p
    }
    logError = ''
    fileLog(r, p)
      .then((cs) => {
        if (id !== logSeq) return
        commits = cs ?? []
        if (!commits.some((c) => c.hash === fh.commit)) fh.commit = commits[0]?.hash ?? null
      })
      .catch((e) => id === logSeq && (logError = String(e)))
  })

  const sel = $derived(commits?.find((c) => c.hash === fh.commit) ?? null)
  // Changes only when another commit (or path) is shown, not on a refresh.
  const selKey = $derived(sel ? [sel.hash, sel.path, sel.oldPath ?? '', sel.status].join('\0') : '')

  function step(d: number) {
    if (!commits?.length) return
    const i = commits.findIndex((c) => c.hash === fh.commit)
    fh.commit = commits[Math.min(commits.length - 1, Math.max(0, i + d))].hash
  }

  function logKey(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      e.preventDefault()
      step(e.key === 'ArrowDown' ? 1 : -1)
    }
  }

  // Keep the selected file and commit visible, e.g. when opened from a menu.
  let treeEl = $state<HTMLElement>()
  let logEl = $state<HTMLElement>()
  $effect(() => {
    void fh.commit
    void commits
    tick().then(() => logEl?.querySelector('.active')?.scrollIntoView({ block: 'nearest' }))
  })
  $effect(() => {
    void fh.path
    void rows
    tick().then(() => treeEl?.querySelector('.active')?.scrollIntoView({ block: 'nearest' }))
  })

  // --- what the selected commit did to the file ---------------------------------

  let diff = $state<string | null>(null)
  let content = $state<FileContent | null>(null)
  let viewError = $state('')
  let viewSeq = 0

  $effect(() => {
    void selKey
    const c = untrack(() => sel)
    const mode = fh.mode
    const id = ++viewSeq
    diff = null
    content = null
    viewError = ''
    if (!c) return
    const fail = (e: unknown) => id === viewSeq && (viewError = String(e))
    if (mode === 'diff') {
      fileDiff(c.hash, c.path, c.oldPath).then((d) => id === viewSeq && (diff = d), fail)
    } else if (c.status !== 'D') {
      fileAt(c.hash, c.path).then((f) => id === viewSeq && (content = f), fail)
    }
  })

  // Syntax colours for the whole-file view.
  let fileToks = $state<Tok[][] | null>(null)
  let fileSeq = 0
  $effect(() => {
    const c = content
    const id = ++fileSeq
    fileToks = null
    if (!c || c.binary || !sel) return
    const path = untrack(() => sel!.path)
    highlight(langFor(path, c.text.slice(0, c.text.indexOf('\n'))), [c.text]).then((r) => id === fileSeq && (fileToks = r?.[0] ?? null))
  })

  const lineCount = $derived(content ? content.text.replace(/\n$/, '').split('\n').length : 0)
  const lineNumbers = $derived(Array.from({ length: lineCount }, (_, i) => i + 1).join('\n'))

  // English labels; translated with t() where shown.
  const statusLabel: Record<string, string> = {
    A: 'Added', M: 'Modified', D: 'Deleted', R: 'Renamed', C: 'Copied', T: 'Type changed',
  }

  const kb = (n: number) => (n < 1024 * 1024 ? `${Math.ceil(n / 1024)} KB` : `${(n / 1024 / 1024).toFixed(1)} MB`)

  // --- pane sizes ----------------------------------------------------------------

  let startSize = 0
  const clamp = (v: number, lo: number, hi: number) => Math.min(Math.max(v, lo), Math.max(lo, hi))
  const resizeTree = (d: number) => setSize('fhTree', clamp(startSize + d, 160, 520))
  const resizeLog = (d: number) =>
    setSize('fhLog', clamp(startSize + d, 220, window.innerWidth - (prefs.fhTreeHidden ? 0 : prefs.fhTree) - 400))
</script>

<div class="file-history" class:tree-hidden={prefs.fhTreeHidden} style="--tree-w: {prefs.fhTree}px; --log-w: {prefs.fhLog}px">
  {#if prefs.fhTreeHidden}
    <section class="rail">
      <button class="toggle" onclick={() => setFhTreeHidden(false)} title={t('Show file tree')}><Icon name="panel" /></button>
    </section>
  {:else}
    <section class="tree">
      <div class="tools">
        <div class="row">
          <select value={fh.rev} onchange={(e) => pickRev(e.currentTarget.value)} title={t('Branch, tag or commit whose files are shown')}>
            <option value="">{headLabel}</option>
            {#if isCommit}<option value={fh.rev}>{t('Commit {hash}', { hash: shortHash(fh.rev) })}</option>{/if}
            {#if branches.length}
              <optgroup label={t('Local branches')}>
                {#each branches as b}<option value={b}>{b}</option>{/each}
              </optgroup>
            {/if}
            {#if remotes.length}
              <optgroup label={t('Remote branches')}>
                {#each remotes as r}<option value={r}>{r}</option>{/each}
              </optgroup>
            {/if}
            {#if tags.length}
              <optgroup label={t('Tags')}>
                {#each tags as tag}<option value={tag}>{tag}</option>{/each}
              </optgroup>
            {/if}
          </select>
          <button class="toggle" onclick={() => setFhTreeHidden(true)} title={t('Hide file tree')}><Icon name="panel" /></button>
        </div>
        <label class="filter">
          <Icon name="search" />
          <input bind:value={fh.filter} placeholder={t('Filter files')} spellcheck="false" />
          {#if fh.filter}
            <button onclick={() => (fh.filter = '')} title={t('Clear')}><Icon name="x" /></button>
          {/if}
        </label>
      </div>
      <div class="scroll" bind:this={treeEl}>
        {#if !history.head.hash && !fh.rev}
          <p class="none">{t('The repository has no commits yet.')}</p>
        {:else if treeError}
          <p class="error">{treeError}</p>
        {:else if paths === null}
          <p class="none">{t('Loading…')}</p>
        {:else if matches}
          <ul>
            {#each matches.slice(0, MAX_MATCHES) as p (p)}
              <li>
                <button class="item" class:active={p === fh.path} onclick={() => pickFile(p)} title={p}>
                  <span class="icon"><Icon name="file" /></span>
                  <span class="name">{p}</span>
                </button>
              </li>
            {:else}
              <li class="none">{t('No files match')}</li>
            {/each}
            {#if matches.length > MAX_MATCHES}
              <li class="none">{t('… and {n} more; refine the filter', { n: matches.length - MAX_MATCHES })}</li>
            {/if}
          </ul>
        {:else}
          <ul>
            {#each rows as { node, depth } (node.path)}
              <li>
                {#if node.dir}
                  <button class="item folder" style="--depth: {depth}" onclick={() => toggle(node.path)}>
                    <span class="chev" class:open={openSet.has(node.path)}><Icon name="chevron" /></span>
                    <span class="icon"><Icon name="folder" /></span>
                    <span class="name">{node.name}</span>
                  </button>
                {:else}
                  <button class="item" class:active={node.path === fh.path} style="--depth: {depth}" onclick={() => pickFile(node.path)} title={node.path}>
                    <span class="chev"></span>
                    <span class="icon"><Icon name="file" /></span>
                    <span class="name">{node.name}</span>
                  </button>
                {/if}
              </li>
            {:else}
              <li class="none">{t('No files')}</li>
            {/each}
          </ul>
        {/if}
      </div>
    </section>

    <Splitter direction="col" onstart={() => (startSize = prefs.fhTree)} ondrag={resizeTree} />
  {/if}

  <section class="log">
    {#if fh.path}
      <div class="log-head" title={fh.path}>
        <span class="path">{fh.path}</span>
        {#if commits}<span class="n">{tn(commits.length, '{n} commit', '{n} commits')}</span>{/if}
      </div>
      <!-- svelte-ignore a11y_no_noninteractive_tabindex -->
      <div class="scroll" bind:this={logEl} tabindex="0" onkeydown={logKey} role="listbox" aria-label={t('File commits')}>
        {#if logError}
          <p class="error">{logError}</p>
        {:else if commits === null}
          <p class="none">{t('Loading…')}</p>
        {:else}
          {#each commits as c (c.hash)}
            <button
              class="commit"
              class:active={c.hash === fh.commit}
              role="option"
              aria-selected={c.hash === fh.commit}
              onclick={() => (fh.commit = c.hash)}
              ondblclick={() => ongraph(c.hash)}
              oncontextmenu={(e) => (
                (fh.commit = c.hash),
                openMenu(e, [
                  { label: t('Show in graph'), action: () => ongraph(c.hash) },
                  { label: t('Copy hash'), action: () => navigator.clipboard.writeText(c.hash) },
                ])
              )}
              title={t('{date} · double-click: show in graph', { date: fullDate(c.authorTime) })}
            >
              <span class="subject">
                <span class="status s-{c.status}" title={statusLabel[c.status] ? t(statusLabel[c.status]) : c.status}>{c.status}</span>
                <span class="subj">{c.subject}</span>
              </span>
              <span class="meta">
                <span class="hash">{shortHash(c.hash)}</span>
                <span class="author">{c.authorName}</span>
                <span class="date">{relativeDate(c.authorTime)}</span>
              </span>
              {#if c.oldPath}<span class="renamed">{c.oldPath} → {c.path}</span>{/if}
            </button>
          {:else}
            <p class="none">{t('No commit in {rev} touches this file.', { rev: fh.rev || 'HEAD' })}</p>
          {/each}
        {/if}
      </div>
    {:else}
      <p class="hint">{t('Pick a file in the tree to see its commits.')}</p>
    {/if}
  </section>

  <Splitter direction="col" onstart={() => (startSize = prefs.fhLog)} ondrag={resizeLog} />

  <section class="change">
    {#if sel}
      <div class="info">
        <h2>{sel.subject}</h2>
        {#if sel.body}<pre class="body">{sel.body}</pre>{/if}
        <div class="who">
          <span>{sel.authorName} &lt;{sel.authorEmail}&gt; · {fullDate(sel.authorTime)}</span>
          <span class="sha">
            <code>{sel.hash}</code>
            <button class="link" onclick={() => navigator.clipboard.writeText(sel!.hash)} title={t('Copy')}><Icon name="copy" /></button>
          </span>
          <button class="small" onclick={() => ongraph(sel!.hash)}>{t('Show in graph')}</button>
        </div>
      </div>
      <div class="bar">
        <span class="status s-{sel.status}">{statusLabel[sel.status] ? t(statusLabel[sel.status]) : sel.status}</span>
        <span class="file">
          {#if sel.oldPath}<span class="old">{sel.oldPath} →</span>{/if}
          {sel.path}
        </span>
        <div class="modes" role="group" aria-label={t('What to show')}>
          <button class:on={fh.mode === 'diff'} onclick={() => (fh.mode = 'diff')}>{t('Changes')}</button>
          <button class:on={fh.mode === 'file'} onclick={() => (fh.mode = 'file')}>{t('File')}</button>
        </div>
      </div>
      <div class="view">
        {#if viewError}
          <p class="error">{viewError}</p>
        {:else if fh.mode === 'diff'}
          {#if diff === null}<p class="none">{t('Loading…')}</p>{:else}<DiffView text={diff} />{/if}
        {:else if sel.status === 'D'}
          <p class="none">{t('The file was deleted in this commit.')}</p>
        {:else if content === null}
          <p class="none">{t('Loading…')}</p>
        {:else if content.binary}
          <p class="none">{t('Binary file ({size}).', { size: kb(content.size) })}</p>
        {:else}
          {#if content.truncated}
            <p class="note">{t('Large file ({size}): showing only the first {n} lines.', { size: kb(content.size), n: lineCount })}</p>
          {/if}
          <div class="code"><pre class="nums">{lineNumbers}</pre><pre class="text">{#if fileToks}{#each fileToks as line}<Tokens toks={line} />{'\n'}{/each}{:else}{content.text}{/if}</pre></div>
        {/if}
      </div>
    {:else if fh.path && commits?.length === 0}
      <p class="hint">{t('No changes to show.')}</p>
    {:else}
      <p class="hint">{t('Pick a commit to see how the file changed.')}</p>
    {/if}
  </section>
</div>

<style>
  .file-history {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: var(--tree-w) 1px var(--log-w) 1px minmax(0, 1fr);
    grid-template-rows: minmax(0, 1fr);
    overflow: hidden;
  }
  .file-history.tree-hidden {
    grid-template-columns: 30px var(--log-w) 1px minmax(0, 1fr);
  }
  section {
    min-height: 0;
    min-width: 0;
    display: flex;
    flex-direction: column;
  }
  .tree,
  .rail,
  .log {
    background: var(--bg-panel);
    font-size: 12.5px;
  }
  .scroll {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    outline: none;
  }
  ul {
    list-style: none;
    margin: 0;
    padding: 4px 0;
  }

  /* tree */
  .tools {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 8px;
    border-bottom: 1px solid var(--border);
  }
  .row {
    display: flex;
    gap: 6px;
  }
  .row select {
    flex: 1;
  }
  .rail {
    align-items: center;
    padding-top: 8px;
    border-right: 1px solid var(--border);
  }
  .toggle {
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    padding: 4px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg-dim);
    cursor: pointer;
  }
  .toggle:hover {
    border-color: var(--accent);
    color: var(--fg);
  }
  select {
    padding: 4px 6px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    min-width: 0;
  }
  .filter {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 0 6px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg-dim);
  }
  .filter:focus-within {
    border-color: var(--accent);
  }
  .filter input {
    flex: 1;
    min-width: 0;
    padding: 4px 0;
    border: none;
    background: none;
    color: var(--fg);
    font-size: 12px;
    outline: none;
  }
  .filter button {
    display: flex;
    padding: 2px;
    border: none;
    background: none;
    color: var(--fg-dim);
    cursor: pointer;
  }
  .item {
    display: flex;
    align-items: center;
    gap: 5px;
    width: 100%;
    padding: 3px 10px 3px calc(8px + var(--depth, 0) * 14px);
    background: none;
    border: none;
    color: var(--fg);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }
  .item:hover {
    background: var(--bg-hover);
  }
  .item.active {
    background: var(--bg-selected);
  }
  .chev {
    display: flex;
    width: 12px;
    flex-shrink: 0;
    color: var(--fg-dim);
    transition: transform 0.1s;
  }
  .chev.open {
    transform: rotate(90deg);
  }
  .icon {
    display: flex;
    color: var(--fg-dim);
    flex-shrink: 0;
  }
  .folder .icon {
    color: var(--mod);
  }
  .name {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  /* commit list */
  .log-head {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 8px 10px;
    border-bottom: 1px solid var(--border);
    font-family: var(--mono);
    font-size: 12px;
  }
  .log-head .path {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    direction: rtl; /* keep the file name visible, cut the folders */
    text-align: left;
  }
  .n {
    color: var(--fg-faint);
    font-family: var(--sans);
    font-size: 11px;
    white-space: nowrap;
  }
  .commit {
    display: flex;
    flex-direction: column;
    gap: 2px;
    width: 100%;
    padding: 6px 10px;
    background: none;
    border: none;
    border-bottom: 1px solid var(--border);
    color: var(--fg);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }
  .commit:hover {
    background: var(--bg-hover);
  }
  .commit.active {
    background: var(--bg-selected);
  }
  .subject {
    display: flex;
    gap: 6px;
    width: 100%;
  }
  .subj {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .meta {
    display: flex;
    gap: 8px;
    font-size: 11px;
    color: var(--fg-dim);
    white-space: nowrap;
    overflow: hidden;
  }
  .hash {
    font-family: var(--mono);
  }
  .author {
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .date {
    margin-left: auto;
    color: var(--fg-faint);
  }
  .renamed {
    font-family: var(--mono);
    font-size: 10.5px;
    color: var(--accent);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .status {
    font-family: var(--mono);
    font-weight: 700;
    flex-shrink: 0;
  }
  .s-A { color: var(--add); }
  .s-D { color: var(--del); }
  .s-M { color: var(--mod); }
  .s-R, .s-C, .s-T { color: var(--accent); }

  /* the change */
  .change {
    background: var(--bg-panel);
  }
  .info {
    padding: 12px 14px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }
  h2 {
    margin: 0 0 6px;
    font-size: 15px;
    font-weight: 600;
  }
  .body {
    margin: 0 0 8px;
    white-space: pre-wrap;
    font-family: inherit;
    color: var(--fg-dim);
    max-height: 110px;
    overflow: auto;
  }
  .who {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 4px 14px;
    font-size: 12px;
    color: var(--fg-dim);
  }
  .sha {
    display: inline-flex;
    align-items: center;
    gap: 4px;
  }
  code {
    font-family: var(--mono);
    font-size: 11.5px;
    color: var(--fg);
  }
  .link {
    background: none;
    border: none;
    color: var(--accent);
    cursor: pointer;
    padding: 0;
    display: flex;
  }
  .small {
    margin-left: auto;
    padding: 3px 10px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  .small:hover {
    border-color: var(--accent);
  }
  .bar {
    display: flex;
    align-items: center;
    gap: 10px;
    padding: 5px 14px;
    background: var(--bg-raised);
    border-bottom: 1px solid var(--border);
    font-size: 12px;
    flex-shrink: 0;
  }
  .bar .file {
    flex: 1;
    min-width: 0;
    font-family: var(--mono);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .old {
    color: var(--fg-dim);
  }
  .modes {
    display: flex;
    border: 1px solid var(--border);
    border-radius: 4px;
    overflow: hidden;
    flex-shrink: 0;
  }
  .modes button {
    padding: 2px 10px;
    border: none;
    background: var(--bg);
    color: var(--fg-dim);
    font-size: 11.5px;
    cursor: pointer;
  }
  .modes button.on {
    background: var(--bg-selected);
    color: var(--fg);
  }
  .view {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }
  .code {
    flex: 1;
    min-height: 0;
    display: flex;
    align-items: flex-start;
    overflow: auto;
    background: var(--bg);
    font-family: var(--mono);
    font-size: 12px;
    line-height: 1.5;
  }
  .code pre {
    margin: 0;
    padding: 6px 0;
    font: inherit;
  }
  .nums {
    position: sticky;
    left: 0;
    padding: 6px 10px 6px 14px !important;
    text-align: right;
    color: var(--fg-faint);
    background: var(--bg-panel);
    border-right: 1px solid var(--border);
    user-select: none;
    min-height: 100%;
  }
  .text {
    padding-left: 12px !important;
    padding-right: 14px !important;
    tab-size: 4;
  }
  .note {
    margin: 0;
    padding: 6px 14px;
    font-size: 11.5px;
    color: var(--mod);
    border-bottom: 1px solid var(--border);
  }
  .none,
  .hint {
    padding: 10px 14px;
    margin: 0;
    color: var(--fg-faint);
    font-size: 12px;
  }
  .hint {
    padding: 24px;
  }
  .error {
    padding: 10px 14px;
    margin: 0;
    color: var(--del);
    white-space: pre-wrap;
    font-size: 12px;
  }
</style>
