<script lang="ts">
  import { About, CLIStatus, InstallCLI } from '../../wailsjs/go/main/App'
  import { BrowserOpenURL } from '../../wailsjs/runtime/runtime'
  import { fullDate } from '../lib/format'
  import { t } from '../lib/i18n.svelte'
  import Logo from './Logo.svelte'
  import { updates, checkUpdate } from '../lib/update.svelte'

  let { onclose }: { onclose: () => void } = $props()

  interface Info {
    version: string
    commit: string
    dirty: boolean
    date: string
    platform: string
    repo: string
  }
  let info = $state<Info | null>(null)
  $effect(() => {
    About().then((a) => (info = a))
  })

  // macOS: the terminal command is a link into the .app (see cli.go).
  let cli = $state<{ supported: boolean; installed: boolean; link: string } | null>(null)
  let cliError = $state('')
  let installing = $state(false)
  $effect(() => {
    CLIStatus().then((s) => (cli = s))
  })
  async function installCLI() {
    installing = true
    cliError = ''
    try {
      await InstallCLI()
    } catch (e) {
      cliError = String(e)
    }
    cli = await CLIStatus()
    installing = false
  }

  let closeBtn = $state<HTMLButtonElement>()
  $effect(() => closeBtn?.focus())

  const build = $derived.by(() => {
    if (!info) return ''
    const parts = []
    if (info.commit) parts.push(info.dirty ? t('commit {hash} (with local changes)', { hash: info.commit }) : `commit ${info.commit}`)
    if (info.date) parts.push(fullDate(Date.parse(info.date) / 1000))
    parts.push(info.platform)
    return parts.join(' · ')
  })
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && onclose()} />

<div class="backdrop" onclick={onclose} role="presentation">
  <div
    class="dialog"
    role="dialog"
    aria-modal="true"
    aria-labelledby="about-title"
    tabindex="-1"
    onclick={(e) => e.stopPropagation()}
    onkeydown={() => {}}
  >
    <div class="logo"><Logo size={128} /></div>
    <h1 id="about-title">Hiedra</h1>
    {#if info}
      <p class="version">{info.version ? t('Version {version}', { version: info.version }) : t('Development version')}</p>
      <p class="build code">{build}</p>
    {/if}
    {#if info}
      <button class="link" onclick={() => BrowserOpenURL(info!.repo)} title={t('Open in browser')}>{info.repo}</button>
    {/if}
    <div class="updates">
      {#if updates.checking}
        <span class="dim">{t('Checking for updates…')}</span>
      {:else if updates.error}
        <span class="err">{updates.error}</span>
      {:else if updates.info?.available}
        <button class="pill" onclick={() => ((updates.open = true), onclose())}>{t('Hiedra {version} available', { version: updates.info.latest })}</button>
      {:else if updates.info}
        <span class="dim">{t('You have the latest version.')}</span>
      {/if}
      <button class="small" disabled={updates.checking} onclick={() => checkUpdate(true)}>{t('Check for updates')}</button>
    </div>
    {#if cli?.supported}
      <div class="updates">
        {#if cli.installed}
          <span class="dim">{t('Terminal command installed: {cmd}', { cmd: 'hiedra' })}</span>
        {:else}
          <button class="small" disabled={installing} onclick={installCLI} title={t('Creates {link}, pointing at this app', { link: cli.link })}>
            {t('Install the {cmd} terminal command', { cmd: "'hiedra'" })}
          </button>
        {/if}
        {#if cliError}<span class="err">{cliError}</span>{/if}
      </div>
    {/if}
    <button class="close" bind:this={closeBtn} onclick={onclose}>{t('Close')}</button>
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgb(0 0 0 / 0.5);
    display: grid;
    place-items: center;
    z-index: 100;
  }
  .dialog {
    width: min(420px, calc(100vw - 32px));
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
    padding: 32px 24px 20px;
    background: var(--bg-raised);
    border: 1px solid var(--border);
    border-radius: 10px;
    box-shadow: 0 12px 40px var(--shadow);
    text-align: center;
    outline: none;
    --logo-cut: var(--bg-raised);
  }
  .logo {
    display: flex;
    color: var(--brand);
    margin-bottom: 12px;
  }
  h1 {
    margin: 0;
    font-size: 26px;
    letter-spacing: -0.01em;
  }
  p {
    margin: 0;
  }
  .version {
    font-size: 14px;
    font-weight: 600;
    color: var(--fg);
  }
  .build {
    font-family: var(--mono);
    font-size: 11.5px;
    color: var(--fg-dim);
  }
  .link {
    margin-top: 14px;
    border: none;
    background: none;
    padding: 4px;
    color: var(--accent);
    font: inherit;
    cursor: pointer;
    word-break: break-all;
  }
  .link:hover {
    text-decoration: underline;
  }
  .updates {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    margin-top: 12px;
    font-size: 12px;
  }
  .dim {
    color: var(--fg-dim);
  }
  .err {
    color: var(--del);
    white-space: pre-wrap;
  }
  .pill {
    padding: 2px 10px;
    border: 1px solid var(--brand);
    border-radius: 11px;
    background: color-mix(in srgb, var(--brand) 14%, transparent);
    color: var(--fg);
    font-size: 12px;
    cursor: pointer;
  }
  .small {
    padding: 3px 12px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: none;
    color: var(--fg-dim);
    font-size: 12px;
    cursor: pointer;
  }
  .small:hover:not(:disabled) {
    color: var(--fg);
    border-color: var(--accent);
  }
  .close {
    margin-top: 18px;
    padding: 6px 20px;
    border: 1px solid var(--border);
    border-radius: 5px;
    background: none;
    color: var(--fg);
    cursor: pointer;
  }
  .close:hover {
    border-color: var(--accent);
  }
</style>
