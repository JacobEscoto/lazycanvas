<script lang="ts">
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

<button
  class={inline ? "refresh-fab inline" : "refresh-fab"}
  onclick={refresh}
  {disabled}
  aria-label="Refresh"
  title="Refresh"
  type="button"
>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    width="20"
    height="20"
    viewBox="0 0 24 24"
    fill="none"
    stroke="currentColor"
    stroke-linejoin="round"
    stroke-linecap="round"
    stroke-width="1.5"
    aria-hidden="true"
  >
    <path
      d="M4.304 12.925V11.383C4.304 7.126 7.782 3.675 12.073 3.675C14.884 3.675 17.346 5.156 18.71 7.375M2.75 11.383L4.304 12.925L5.858 11.383"
    />
    <path
      d="M19.69 11.075V12.617C19.69 16.874 16.199 20.325 11.891 20.325C9.07 20.325 6.598 18.844 5.229 16.625M21.25 12.617L19.69 11.075L18.131 12.617"
    />
  </svg>
</button>

<style>
  .refresh-fab {
    position: absolute;
    right: 1.5rem;
    bottom: 1.5rem;
    z-index: 10;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 36px;
    height: 36px;
    padding: 0;
    border: 1px solid #2b3548;
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text-muted);
    cursor: pointer;
  }

  .refresh-fab.inline {
    position: static;
    flex: 0 0 36px;
  }

  .refresh-fab:hover {
    border-color: var(--text);
    color: var(--text);
  }

  .refresh-fab:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .refresh-fab:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
</style>
