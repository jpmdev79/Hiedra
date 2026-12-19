<script lang="ts">
  // Release notes of a newer Hiedra and, after the user confirms what will
  // be downloaded and replaced, the update itself.
  import { updates, installUpdate } from '../lib/update.svelte'
  import { t } from '../lib/i18n.svelte'
  import { OpenURL } from '../../wailsjs/go/main/App'
  import Icon from './Icon.svelte'

  const info = $derived(updates.info!)
  const close = () => !updates.installing && (updates.open = false)

  let primary = $state<HTMLButtonElement>()
  $effect(() => primary?.focus())
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && close()} />

<div class="backdrop" onclick={close} role="presentation">
  <div
    class="dialog"
    role="dialog"
    aria-modal="true"
    aria-labelledby="update-title"
    tabindex="-1"
    onclick={(e) => e.stopPropagation()}
    onkeydown={() => {}}
  >
    <h2 id="update-title"><Icon name="up" size={15} /> {t('Hiedra {version} available', { version: info.latest })}</h2>
    <p class="dim">{t('You have version {version}.', { version: info.current })}</p>

    {#if info.notes}
      <h3>{t("What's new")}</h3>
      <pre class="notes">{info.notes}</pre>
    {/if}

    {#if info.canInstall}
      <dl>
        <dt>{t('Downloads')}</dt>
        <dd><code>{info.asset}</code></dd>
        <dt>{t('Replaces')}</dt>
        <dd><code>{info.target}</code></dd>
      </dl>
      <p class="dim">{t('It is verified against SHA256SUMS before installing. Then Hiedra restarts with your tabs.')}</p>
    {:else}
      <p class="reason"><Icon name="info" /> {info.reason} {t('You can download it from the release page.')}</p>
    {/if}

    {#if updates.error}<p class="error">{updates.error}</p>{/if}

    <div class="buttons">
      <button onclick={() => OpenURL(info.url)} disabled={!info.url}>{t('View on GitHub')}</button>
      <span class="spacer"></span>
      <button onclick={close} disabled={updates.installing}>{t('Later')}</button>
      {#if info.canInstall}
        <button class="primary" bind:this={primary} onclick={installUpdate} disabled={updates.installing}>
          {#if updates.installing}<span class="spin"></span> {t('Downloading…')}{:else}{t('Update and restart')}{/if}
        </button>
      {:else}
        <button class="primary" bind:this={primary} onclick={() => OpenURL(info.url)}>{t('Open download page')}</button>
      {/if}
    </div>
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
    width: min(560px, calc(100vw - 32px));
    max-height: calc(100vh - 64px);
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 20px 22px 16px;
    background: var(--bg-raised);
    border: 1px solid var(--border);
    border-radius: 10px;
    box-shadow: 0 12px 40px var(--shadow);
    outline: none;
  }
  h2 {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 0;
    font-size: 16px;
    color: var(--brand);
  }
  h3 {
    margin: 6px 0 0;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--fg-dim);
    font-weight: 500;
  }
  p {
    margin: 0;
  }
  .dim {
    color: var(--fg-dim);
    font-size: 12px;
  }
  .notes {
    margin: 0;
    padding: 10px 12px;
    max-height: 260px;
    overflow: auto;
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 6px;
    font: 12.5px/1.5 var(--sans);
    white-space: pre-wrap;
  }
  dl {
    display: grid;
    grid-template-columns: auto 1fr;
    gap: 4px 10px;
    margin: 6px 0 0;
    font-size: 12px;
  }
  dt {
    color: var(--fg-dim);
  }
  dd {
    margin: 0;
    min-width: 0;
    word-break: break-all;
  }
  code {
    font-family: var(--mono);
    font-size: 11.5px;
  }
  .reason {
    display: flex;
    gap: 6px;
    align-items: baseline;
    font-size: 12.5px;
    color: var(--mod);
  }
  .error {
    color: var(--del);
    font-size: 12px;
    white-space: pre-wrap;
  }
  .buttons {
    display: flex;
    gap: 8px;
    margin-top: 8px;
  }
  .spacer {
    flex: 1;
  }
  button {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 5px 14px;
    border: 1px solid var(--border);
    border-radius: 5px;
    background: var(--bg);
    color: var(--fg);
    font-size: 12.5px;
    cursor: pointer;
  }
  button:hover:not(:disabled) {
    border-color: var(--accent);
  }
  button:disabled {
    opacity: 0.5;
    cursor: default;
  }
  button.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--on-accent);
    font-weight: 600;
  }
  .spin {
    width: 11px;
    height: 11px;
    border: 2px solid currentColor;
    border-top-color: transparent;
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }
  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }
</style>
