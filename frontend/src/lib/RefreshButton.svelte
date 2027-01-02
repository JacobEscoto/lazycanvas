<script lang="ts">
  import { RefreshLinear } from "@icons-d2/svelte";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import { getLocale, translations } from "./i18n/index.svelte.ts";

  const tr = $derived(translations[getLocale()]);

  let {
    onRefresh,
    inline = false,
    disabled = false,
  }: {
    onRefresh: () => void | Promise<void>;
    inline?: boolean;
    disabled?: boolean;
  } = $props();

  async function refresh() {
    await onRefresh();
  }
</script>

<Tooltip.Root>
  <Tooltip.Trigger>
    {#snippet child({ props: tooltipProps })}
      <button
        {...tooltipProps}
        class={inline ? "refresh-fab inline" : "refresh-fab"}
        onclick={refresh}
        {disabled}
        aria-label={tr.refreshButton.refresh}
        type="button"
      >
        <RefreshLinear aria-hidden="true" size={15} />
      </button>
    {/snippet}
  </Tooltip.Trigger>
  <Tooltip.Content>{tr.refreshButton.refresh}</Tooltip.Content>
</Tooltip.Root>

<style>
  .refresh-fab {
    position: absolute;
    right: 1.5rem;
    bottom: 1.5rem;
    z-index: 10;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    padding: 0;
    border: none;
    border-radius: var(--radius);
    background: transparent;
    color: var(--text-muted);
    cursor: pointer;
    line-height: 0;
    transition:
      background-color 0.15s ease,
      color 0.15s ease;
  }

  .refresh-fab.inline {
    position: static;
    flex: 0 0 32px;
  }

  .refresh-fab:hover:not(:disabled) {
    background: #171717;
    color: var(--text);
  }

  .refresh-fab:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px rgba(227, 36, 52, 0.25);
  }

  .refresh-fab:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }
</style>
