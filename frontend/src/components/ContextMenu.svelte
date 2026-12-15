<script lang="ts">
  import { menu, closeMenu } from '../lib/menu.svelte'

  let el = $state<HTMLDivElement>()
  let pos = $state({ x: 0, y: 0 })

  // Keep the menu inside the window.
  $effect(() => {
    if (!menu.items || !el) return
    const r = el.getBoundingClientRect()
    pos = {
      x: Math.min(menu.x, window.innerWidth - r.width - 4),
      y: Math.min(menu.y, window.innerHeight - r.height - 4),
    }
  })

  function onkeydown(e: KeyboardEvent) {
    if (menu.items && e.key === 'Escape') closeMenu()
  }
</script>

<svelte:window {onkeydown} onblur={closeMenu} />

{#if menu.items}
  <div class="catcher" onpointerdown={closeMenu} oncontextmenu={(e) => (e.preventDefault(), closeMenu())} role="presentation"></div>
  <div class="menu" role="menu" bind:this={el} style="left: {pos.x || menu.x}px; top: {pos.y || menu.y}px">
    {#each menu.items as item}
      {#if item.separator}
        <div class="sep"></div>
      {:else if item.heading}
        <div class="heading">{item.label}</div>
      {:else}
        <button
          role="menuitem"
          class:danger={item.danger}
          disabled={item.disabled}
          onclick={() => {
            closeMenu()
            item.action?.()
          }}
        >
          <span>{item.label}</span>
          {#if item.hint}<span class="hint">{item.hint}</span>{/if}
        </button>
      {/if}
    {/each}
  </div>
{/if}

<style>
  .catcher {
    position: fixed;
    inset: 0;
    z-index: 90;
  }
  .menu {
    position: fixed;
    z-index: 91;
    min-width: 220px;
    max-width: 420px;
    padding: 4px;
    background: var(--bg-raised);
    border: 1px solid var(--border);
    border-radius: 6px;
    box-shadow: 0 8px 28px var(--shadow);
  }
  button {
    display: flex;
    justify-content: space-between;
    gap: 16px;
    width: 100%;
    padding: 5px 10px;
    background: none;
    border: none;
    border-radius: 4px;
    color: var(--fg);
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }
  button:hover:not(:disabled) {
    background: var(--bg-selected);
  }
  button:disabled {
    color: var(--fg-faint);
    cursor: default;
  }
  button.danger {
    color: var(--del-fg);
  }
  .hint {
    color: var(--fg-faint);
    font-family: var(--mono);
    font-size: 11px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .heading {
    padding: 6px 10px 3px;
    color: var(--fg-faint);
    font-size: 10.5px;
    font-weight: 600;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }
  .sep {
    height: 1px;
    margin: 4px 6px;
    background: var(--border);
  }
</style>
