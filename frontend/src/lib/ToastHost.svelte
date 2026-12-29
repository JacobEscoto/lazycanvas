<script lang="ts">
  import { toasts, dismissToast } from "./toast.svelte.ts";

  let exiting = $state<Set<number>>(new Set());

  function dismiss(id: number) {
    exiting.add(id);
    setTimeout(() => {
      exiting.delete(id);
      dismissToast(id);
    }, 200);
  }
</script>

<div
  class="toast-host"
  role="status"
  aria-live="polite"
>
  {#each toasts as item (item.id)}
    <div
      class={[
        "toast",
        {
          exiting: exiting.has(item.id),
          error: item.kind === "error",
          success: item.kind === "success",
        },
      ]}
      role={item.kind === "error" ? "alert" : "status"}
      aria-live="polite"
    >
      <span class="toast-indicator" aria-hidden="true"></span>
      <span class="toast-message">{item.message}</span>
      {#if item.action}
        <button
          class="toast-action"
          type="button"
          onclick={() => {
            item.action?.onClick();
            dismiss(item.id);
          }}
        >
          {item.action.label}
        </button>
      {/if}
      <button
        class="toast-dismiss"
        type="button"
        onclick={() => dismiss(item.id)}
        aria-label="Dismiss notification"
      >
        ✕
      </button>
    </div>
  {/each}
</div>

<style>
  .toast-host {
    position: fixed;
    left: 50%;
    bottom: 2rem;
    transform: translateX(-50%);
    z-index: 80;
    display: flex;
    flex-direction: column-reverse;
    gap: 0.5rem;
    padding: 0.25rem;
    pointer-events: none;
  }

  .toast {
    pointer-events: auto;
    display: flex;
    align-items: center;
    gap: 0.625rem;
    padding: 0.625rem 1rem;
    border-radius: var(--radius);
    border: 1px solid var(--border);
    background: var(--panel);
    color: var(--text);
    min-width: 200px;
    max-width: 32rem;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.4);
    font-size: 0.875rem;
    line-height: 1.5;
    animation: fadeIn 200ms ease forwards;
    opacity: 1;
    transform: translateY(0);
  }

  .toast.exiting {
    animation: fadeOut 200ms ease forwards;
  }

  @keyframes fadeIn {
    from {
      opacity: 0;
      transform: translateY(8px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }

  @keyframes fadeOut {
    from {
      opacity: 1;
      transform: translateY(0);
    }
    to {
      opacity: 0;
      transform: translateY(8px);
    }
  }

  .toast-indicator {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    flex-shrink: 0;
    background: var(--text-muted);
  }

  .toast.success .toast-indicator {
    background: var(--success);
  }

  .toast.error .toast-indicator {
    background: var(--error);
  }

  .toast-message {
    flex: 1;
    min-width: 0;
    overflow-wrap: break-word;
  }

  .toast-action {
    flex-shrink: 0;
    padding: 0.25rem 0.625rem;
    border: 1px solid var(--accent);
    border-radius: var(--radius);
    background: rgba(227, 36, 52, 0.14);
    color: var(--text);
    font: inherit;
    font-size: 0.78rem;
    font-weight: 500;
    white-space: nowrap;
    cursor: pointer;
  }

  .toast-action:hover {
    border-color: var(--accent-hover);
    background: rgba(227, 36, 52, 0.24);
  }

  .toast-action:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px var(--accent);
  }

  .toast-dismiss {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    height: 24px;
    margin-left: 0.5rem;
    flex-shrink: 0;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text-muted);
    font-size: 0.95rem;
    line-height: 1;
    cursor: pointer;
    padding: 0;
  }

  .toast-dismiss:hover {
    border-color: var(--text);
    color: var(--text);
  }

  .toast-dismiss:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px var(--accent);
  }

  @media (prefers-reduced-motion: reduce) {
    .toast,
    .toast.exiting {
      animation: none;
      transition: none;
    }
  }
</style>
