<script lang="ts">
  import { onMount } from "svelte";
  import {
    KeyMinimalisticLinear,
    LinkRoundAngleLinear,
  } from "@icons-d2/svelte";
  import { CacheService, ConfigService } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";

  let {
    hasConfig = false,
    onSaved,
    onClose,
  }: {
    hasConfig?: boolean;
    onSaved?: () => void;
    onClose?: () => void;
  } = $props();

  let saving = $state(false);
  let instituteURL = $state("");
  let token = $state("");
  let errorMsg = $state("");
  let successMsg = $state("");
  let clearingCache = $state(false);
  let cacheMessage = $state("");
  let cacheError = $state("");

  function isDirty() {
    return instituteURL.trim() !== "" || token.trim() !== "";
  }

  function requestClose() {
    if (!isDirty()) {
      onClose?.();
      return;
    }
    if (window.confirm("You have unsaved changes. Leave this page?")) {
      onClose?.();
    }
  }

  function handleKeyDown(event: KeyboardEvent) {
    if (event.key === "Escape") {
      requestClose();
    }
  }

  onMount(() => {
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
    };
  });

  async function handleClearCache() {
    if (!window.confirm("Clear cached Canvas data? The next refresh will fetch fresh data.")) {
      return;
    }

    clearingCache = true;
    cacheMessage = "";
    cacheError = "";
    try {
      await CacheService.Clear();
      cacheMessage = "Canvas cache cleared.";
    } catch (err) {
      cacheError = err instanceof Error ? err.message : String(err);
    } finally {
      clearingCache = false;
    }
  }

  async function handleSave(event: SubmitEvent) {
    event.preventDefault();
    errorMsg = "";
    successMsg = "";

    const trimmedURL = instituteURL.trim();
    const trimmedToken = token.trim();

    if (!trimmedURL || !trimmedToken) {
      errorMsg = "Both the Canvas URL and access token are required.";
      return;
    }

    saving = true;
    try {
      await ConfigService.Save(trimmedURL, trimmedToken);
      instituteURL = "";
      token = "";
      successMsg = "Configuration saved successfully.";
      onSaved?.();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : String(err);
    } finally {
      saving = false;
    }
  }
</script>

<div class="popup" role="dialog" aria-modal="true" aria-labelledby="config-title">
  <div class="backdrop" aria-hidden="true"></div>

  <section class="panel">
    <header class="header">
      <button class="close-btn" onclick={requestClose} aria-label="Close configuration">✕</button>
      <h2 id="config-title" class="title">Canvas LMS configuration</h2>
      <p class="status">{hasConfig ? "Configured" : "Not configured"}</p>
    </header>

    <form onsubmit={handleSave} class="form">
      <div class="field">
        <label for="institute-url" class="label">
          <LinkRoundAngleLinear size={16} />
          Canvas URL
        </label>
        <input
          id="institute-url"
          type="url"
          placeholder="https://canvas.instructure.com"
          bind:value={instituteURL}
          disabled={saving}
          required
          autocomplete="url"
        />
      </div>

      <div class="field">
        <label for="token" class="label">
          <KeyMinimalisticLinear size={16} />
          Access token
        </label>
        <input
          id="token"
          type="password"
          placeholder="Paste your Canvas personal access token"
          bind:value={token}
          disabled={saving}
          required
          autocomplete="new-password"
        />
      </div>

      {#if errorMsg}
        <p class="msg error" role="alert">{errorMsg}</p>
      {:else if successMsg}
        <p class="msg success">{successMsg}</p>
      {/if}

      <button type="submit" class="button" disabled={saving}>
        {saving
          ? "Saving..."
          : hasConfig
            ? "Update configuration"
            : "Save configuration"}
      </button>
    </form>

    {#if hasConfig}
      <div class="cache-actions">
        <button
          type="button"
          class="cache-button"
          onclick={handleClearCache}
          disabled={clearingCache || saving}
        >
          {clearingCache ? "Clearing cache…" : "Clear cache"}
        </button>
        {#if cacheMessage}
          <p class="msg success" role="status">{cacheMessage}</p>
        {:else if cacheError}
          <p class="msg error" role="alert">{cacheError}</p>
        {/if}
      </div>
    {/if}
  </section>
</div>

<style>
  .popup {
    position: fixed;
    inset: 0;
    z-index: 50;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 1.5rem;
    background: rgba(2, 3, 5, 0.5);
    -webkit-backdrop-filter: blur(6px);
    backdrop-filter: blur(6px);
    color: var(--text);
    font-family:
      system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      "Helvetica Neue", Arial, sans-serif, "Apple Color Emoji",
      "Segoe UI Emoji";
  }

  .backdrop {
    position: absolute;
    inset: 0;
    background: rgba(2, 3, 5, 0.45);
  }

  .panel {
    position: relative;
    z-index: 1;
    width: 100%;
    max-width: 440px;
    background: var(--panel);
    border: 1px solid var(--border);
    border-radius: var(--radius);
    box-shadow: 0 24px 48px rgba(0, 0, 0, 0.5);
    padding: 1.75rem;
  }

  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.25rem;
    margin-bottom: 1.5rem;
  }

  .close-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text-muted);
    border-radius: 6px;
    font-size: 1rem;
    line-height: 1;
    cursor: pointer;
    padding: 0;
  }

  .close-btn:hover {
    border-color: var(--text-muted);
    color: var(--text);
  }

  .close-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(59, 130, 246, 0.25);
  }

  .title {
    margin: 0;
    font-size: 1.125rem;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .status {
    margin: 0;
    font-size: 0.8125rem;
    color: var(--text-muted);
  }

  .form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  .label {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    font-size: 0.8125rem;
    font-weight: 500;
    color: var(--text-muted);
  }

  input {
    width: 100%;
    min-width: 0;
    padding: 0.625rem 0.75rem;
    font-size: 0.9rem;
    line-height: 1.5;
    color: var(--text);
    background: var(--input);
    border: 1px solid var(--border);
    border-radius: 6px;
    outline: none;
    transition: border-color 0.15s ease, box-shadow 0.15s ease;
  }

  input::placeholder {
    color: #5c6676;
  }

  input:focus {
    border-color: var(--accent);
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.15);
  }

  input:disabled {
    opacity: 0.7;
    cursor: not-allowed;
  }

  .msg {
    margin: 0;
    font-size: 0.8125rem;
    line-height: 1.45;
  }

  .msg.error {
    color: var(--error);
  }

  .msg.success {
    color: var(--success);
  }

  .button {
    width: 100%;
    margin-top: 0.25rem;
    padding: 0.625rem;
    font-size: 0.875rem;
    font-weight: 600;
    color: #fff;
    background: var(--accent);
    border: none;
    border-radius: var(--radius);
    cursor: pointer;
    outline: none;
    transition: background 0.15s ease, box-shadow 0.15s ease;
  }

  .button:hover:not(:disabled) {
    background: var(--accent-hover);
  }

  .button:focus-visible {
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .button:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  .cache-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    margin-top: 1rem;
    padding-top: 1rem;
    border-top: 1px solid var(--border);
  }

  .cache-button {
    min-height: 36px;
    padding: 0.5rem 0.75rem;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text-muted);
    font: inherit;
    font-size: 0.8125rem;
    cursor: pointer;
  }

  .cache-button:hover:not(:disabled) {
    border-color: var(--text-muted);
    color: var(--text);
  }

  .cache-button:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .cache-button:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }

  @media (max-width: 640px) {
    .popup {
      padding: 1rem;
    }
    .panel {
      border-radius: 6px;
      padding: 1.25rem;
    }
    .header {
      margin-bottom: 1.25rem;
    }
  }
</style>
