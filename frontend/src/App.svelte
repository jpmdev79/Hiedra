<script lang="ts">
  import { WindowSetTitle } from '../wailsjs/runtime/runtime'
  import { StartupError } from '../wailsjs/go/main/App'
  import { notify } from './lib/notify.svelte'
  import { tabs, loadTabs, activate, closeTab, pickAndOpen, openRepo, recents, moveTab, renameTab, folderName, type Tab } from './lib/tabs.svelte'
  import { openMenu, type MenuItem } from './lib/menu.svelte'
  import { prefs, setTheme, isLight, lightThemes, darkThemes, type Theme } from './lib/prefs.svelte'
  import { t, i18n, languages, setLang, langReady } from './lib/i18n.svelte'
  import RepoView from './components/RepoView.svelte'
  import Welcome from './components/Welcome.svelte'
  import ConfirmDialog from './components/ConfirmDialog.svelte'
  import ContextMenu from './components/ContextMenu.svelte'
  import Toasts from './components/Toasts.svelte'
  import Icon from './components/Icon.svelte'
  import Logo from './components/Logo.svelte'
  import About from './components/About.svelte'
  import UpdateDialog from './components/UpdateDialog.svelte'
  import { updates, startUpdateChecks } from './lib/update.svelte'

  $effect(() => {
    loadTabs()
    langReady.then(StartupError).then((e) => e && notify('error', e))
    startUpdateChecks()
  })

  $effect(() => {
    const t = tabs.list.find((t) => t.id === tabs.active)
    WindowSetTitle(t ? `Hiedra — ${t.name}` : 'Hiedra')
  })

  async function addMenu(e: MouseEvent) {
    const open = new Set(tabs.list.map((t) => t.id))
    const list = (await recents()).filter((r) => !open.has(r.path))
    const items: MenuItem[] = [{ label: t('Open folder…'), action: pickAndOpen }]
    if (list.length) items.push({ separator: true })
    for (const r of list) items.push({ label: r.name, hint: r.path, action: () => openRepo(r.path) })
    openMenu(e, items)
  }

  function onkeydown(e: KeyboardEvent) {
    if (e.ctrlKey && e.key === 'Tab' && tabs.list.length > 1) {
      e.preventDefault()
      const i = tabs.list.findIndex((t) => t.id === tabs.active)
      const n = tabs.list.length
      activate(tabs.list[(i + (e.shiftKey ? n - 1 : 1)) % n].id)
    }
  }

  // English labels; translated with t() where shown.
  const themeLabel: Record<Theme, string> = {
    parchment: 'Parchment',
    linen: 'Linen',
    sage: 'Sage',
    slate: 'Slate',
    moss: 'Moss',
    mocha: 'Mocha',
    system: 'Match system',
  }

  function themeMenu(e: MouseEvent) {
    const item = (th: Theme): MenuItem => ({
      label: t(themeLabel[th]),
      hint: prefs.theme === th ? '✓' : undefined,
      action: () => setTheme(th),
    })
    openMenu(e, [
      { heading: true, label: t('Light') },
      ...lightThemes.map(item),
      { heading: true, label: t('Dark') },
      ...darkThemes.map(item),
      { separator: true },
      item('system'),
    ])
  }

  function langMenu(e: MouseEvent) {
    openMenu(e, languages.map(([l, label]) => ({
      label,
      hint: i18n.lang === l ? '✓' : undefined,
      action: () => setLang(l),
    })))
  }

  let aboutOpen = $state(false)

  let dragging = $state<string | null>(null)

  // Tab whose name is being edited in place.
  let renaming = $state<string | null>(null)

  function selectAll(el: HTMLInputElement) {
    el.focus()
    el.select()
  }

  function finishRename(id: string, name: string) {
    if (renaming !== id) return // cancelled with Escape
    renaming = null
    renameTab(id, name)
  }

  function tabMenu(e: MouseEvent, tab: Tab) {
    const items: MenuItem[] = [{ label: t('Rename tab…'), action: () => (renaming = tab.id) }]
    if (tab.name !== folderName(tab.path)) {
      items.push({ label: t('Use folder name'), hint: folderName(tab.path), action: () => renameTab(tab.id, '') })
    }
    items.push({ separator: true }, { label: t('Close tab'), action: () => closeTab(tab.id) })
    openMenu(e, items)
  }
</script>

<svelte:window {onkeydown} />

<main>
  <nav class="tabbar" aria-label={t('Open repositories')}>
    <span class="logo"><Logo variant="mono" size={18} /></span>
    {#each tabs.list as tab, i (tab.id)}
      <div
        class="tab"
        class:active={tab.id === tabs.active}
        class:dragging={dragging === tab.id}
        role="tab"
        tabindex="0"
        aria-selected={tab.id === tabs.active}
        title={tab.path}
        draggable={renaming !== tab.id}
        ondragstart={() => (dragging = tab.id)}
        ondragend={() => (dragging = null)}
        ondragover={(e) => e.preventDefault()}
        ondrop={() => dragging && moveTab(dragging, i)}
        onclick={() => activate(tab.id)}
        onkeydown={(e) => e.key === 'Enter' && activate(tab.id)}
        onauxclick={(e) => e.button === 1 && closeTab(tab.id)}
        ondblclick={() => (renaming = tab.id)}
        oncontextmenu={(e) => tabMenu(e, tab)}
      >
        <Icon name="branch" />
        {#if renaming === tab.id}
          <input
            class="rename"
            value={tab.name}
            placeholder={folderName(tab.path)}
            aria-label={t('Tab name')}
            use:selectAll
            onclick={(e) => e.stopPropagation()}
            ondblclick={(e) => e.stopPropagation()}
            onkeydown={(e) => {
              e.stopPropagation()
              if (e.key === 'Enter') finishRename(tab.id, e.currentTarget.value)
              else if (e.key === 'Escape') renaming = null
            }}
            onblur={(e) => finishRename(tab.id, e.currentTarget.value)}
          />
        {:else}
          <span class="name">{tab.name}</span>
        {/if}
        <button
          class="close"
          title={t('Close tab')}
          onclick={(e) => (e.stopPropagation(), closeTab(tab.id))}
        ><Icon name="x" /></button>
      </div>
    {/each}
    <button class="add" title={t('Open another repository')} onclick={addMenu}>+</button>
    {#if updates.info?.available}
      <button class="update" title={t('See what is new and update')} onclick={() => (updates.open = true)}>
        <Icon name="up" /> {t('New version {v}', { v: updates.info.latest })}
      </button>
    {/if}
    <button class="lang" title={t('Language')} onclick={langMenu}><Icon name="globe" /></button>
    <button class="theme" title={t('Theme')} onclick={themeMenu}><Icon name={isLight() ? 'sun' : 'moon'} /></button>
    <button class="about" title={t('About Hiedra')} onclick={() => (aboutOpen = true)}><Icon name="info" /></button>
  </nav>

  {#if !tabs.ready}
    <p class="loading">{t('Loading…')}</p>
  {:else if tabs.active}
    {#key tabs.active}
      <RepoView id={tabs.active} />
    {/key}
  {:else}
    <Welcome />
  {/if}

  {#if aboutOpen}
    <About onclose={() => (aboutOpen = false)} />
  {/if}
  {#if updates.open && updates.info}
    <UpdateDialog />
  {/if}
  <ConfirmDialog />
  <ContextMenu />
  <Toasts />
</main>

<style>
  main {
    display: flex;
    flex-direction: column;
    height: 100vh;
  }
  .tabbar {
    display: flex;
    align-items: flex-end;
    gap: 2px;
    height: 34px;
    padding: 0 8px;
    background: var(--bg);
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
    overflow-x: auto;
    overflow-y: hidden;
  }
  .logo {
    display: flex;
    align-self: center;
    color: var(--brand);
    margin-right: 8px;
  }
  .tab {
    display: flex;
    align-items: center;
    gap: 6px;
    max-width: 220px;
    height: 28px;
    padding: 0 6px 0 10px;
    border: 1px solid transparent;
    border-bottom: none;
    border-radius: 6px 6px 0 0;
    color: var(--fg-dim);
    font-size: 12.5px;
    cursor: pointer;
    flex-shrink: 0;
  }
  .tab:hover {
    background: var(--bg-hover);
  }
  .tab.active {
    background: var(--bg-raised);
    border-color: var(--border);
    color: var(--fg);
    font-weight: 600;
    margin-bottom: -1px;
    height: 29px;
  }
  .tab.dragging {
    opacity: 0.4;
  }
  .rename {
    width: 140px;
    min-width: 0;
    padding: 1px 4px;
    background: var(--bg);
    border: 1px solid var(--accent);
    border-radius: 4px;
    color: var(--fg);
    font: inherit;
    outline: none;
    user-select: text;
  }
  .name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .close {
    display: grid;
    place-items: center;
    width: 18px;
    height: 18px;
    border: none;
    border-radius: 3px;
    background: none;
    color: var(--fg-faint);
    cursor: pointer;
  }
  .close:hover {
    background: var(--bg-selected);
    color: var(--fg);
  }
  .add {
    align-self: center;
    width: 24px;
    height: 24px;
    margin-left: 4px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: none;
    color: var(--fg-dim);
    font-size: 16px;
    line-height: 1;
    cursor: pointer;
  }
  .add:hover {
    color: var(--fg);
    border-color: var(--accent);
  }
  .lang,
  .theme,
  .about {
    display: grid;
    place-items: center;
    align-self: center;
    width: 26px;
    height: 24px;
    border: none;
    border-radius: 4px;
    background: none;
    color: var(--fg-dim);
    cursor: pointer;
    flex-shrink: 0;
  }
  .lang {
    margin-left: auto;
  }
  .update {
    display: flex;
    align-items: center;
    gap: 5px;
    align-self: center;
    margin-left: auto;
    height: 22px;
    padding: 0 10px;
    border: 1px solid var(--brand);
    border-radius: 11px;
    background: color-mix(in srgb, var(--brand) 14%, transparent);
    color: var(--fg);
    font-size: 11.5px;
    white-space: nowrap;
    cursor: pointer;
    flex-shrink: 0;
  }
  .update:hover {
    background: color-mix(in srgb, var(--brand) 26%, transparent);
  }
  .update + .lang {
    margin-left: 6px;
  }
  .lang:hover,
  .theme:hover,
  .about:hover {
    background: var(--bg-hover);
    color: var(--fg);
  }
  .loading {
    padding: 24px;
    color: var(--fg-dim);
  }
</style>
