<script lang="ts">
  import { onMount } from "svelte";
  import {
    KeyMinimalisticLinear,
    LinkRoundAngleLinear,
    BroomLinear,
    SquareTopDownLinear,
  } from "@icons-d2/svelte";
  import {
    CacheService,
    ConfigService,
    UpdateService,
  } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type { Info as UpdateInfo } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/updater/models";
  import { openExternalURL } from "./url";
  import { toast } from "./toast.svelte.ts";

  let {
    hasConfig = false,
    onSaved,
  }: {
    hasConfig?: boolean;
    onSaved?: () => void;
  } = $props();

  let instituteURL = $state("");
  let token = $state("");
  let saving = $state(false);
  let loadingConfig = $state(false);
  let clearingCache = $state(false);
  let currentVersion = $state("");
  let checkingUpdates = $state(false);
  let updateInfo = $state<UpdateInfo | null>(null);

  onMount(async () => {
    try {
      currentVersion = await UpdateService.GetCurrentVersion();
    } catch {
      // Ignore version fetch errors.
    }

    if (!hasConfig) return;

    loadingConfig = true;
    try {
      const config = await ConfigService.Load();
      if (config) instituteURL = config.base_url;
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      loadingConfig = false;
    }
  });

  async function handleSave(event: SubmitEvent) {
    event.preventDefault();

    const trimmedURL = instituteURL.trim();
    const trimmedToken = token.trim();
    if (!trimmedURL || !trimmedToken) {
      toast.error("Enter both the Canvas URL and access token.");
      return;
    }

    saving = true;
    try {
      await ConfigService.Save(trimmedURL, trimmedToken);
      instituteURL = trimmedURL;
      token = "";
      toast.success("Canvas connection saved.");
      onSaved?.();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      saving = false;
    }
  }

  async function clearCache() {
    clearingCache = true;
    try {
      await CacheService.Clear();
      toast.success("Canvas cache cleared.");
    } catch {
      toast.error("Failed to clear cache.");
    } finally {
      clearingCache = false;
    }
  }

  async function checkForUpdates() {
    checkingUpdates = true;
    try {
      const info = await UpdateService.CheckForUpdates(true);
      updateInfo = info;
      if (info?.current_version) {
        currentVersion = info.current_version;
      }
      if (info?.update_available) {
        toast.info(
          `Update available: ${info.latest_version}`,
          0,
          info.release_url
            ? {
                label: "View release",
                onClick: () => openExternalURL(info.release_url),
              }
            : undefined,
        );
      } else if (info) {
        toast.success("You are up to date.");
      }
    } catch {
      toast.error("Failed to check for updates.");
    } finally {
      checkingUpdates = false;
    }
  }
</script>

<section class="settings-panel">
  <header class="settings-header">
    <div>
      <h1>Settings</h1>
      <p>Manage your Canvas connection and local data.</p>
    </div>
  </header>

  <div class="settings-content">
    <section class="settings-section" aria-labelledby="connection-title">
      <div class="section-heading">
        <h2 id="connection-title">Canvas Connection</h2>
        <p>
          {hasConfig
            ? "Update the Canvas instance connected to LazyCanvas."
            : "Connect your Canvas account to load courses and assignments."}
        </p>
      </div>

      <form class="connection-form" onsubmit={handleSave}>
        <div class="field">
          <label for="canvas-url">
            <LinkRoundAngleLinear size={16} aria-hidden="true" />
            <span>Canvas URL</span>
          </label>
          <input
            id="canvas-url"
            name="canvas-url"
            type="url"
            bind:value={instituteURL}
            placeholder={loadingConfig
              ? "Loading saved address…"
              : "https://canvas.example.edu"}
            autocomplete="url"
            inputmode="url"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="canvas-url-help"
            disabled={saving || loadingConfig}
            required
          />
          <p id="canvas-url-help" class="field-hint">
            Use the Canvas address provided by your school.
          </p>
        </div>

        <div class="field">
          <label for="canvas-token">
            <KeyMinimalisticLinear size={16} aria-hidden="true" />
            <span>Access token</span>
          </label>
          <input
            id="canvas-token"
            name="canvas-token"
            type="password"
            bind:value={token}
            placeholder="Paste your Canvas access token"
            autocomplete="new-password"
            autocapitalize="none"
            spellcheck="false"
            aria-describedby="canvas-token-help"
            disabled={saving || loadingConfig}
            required
          />
          <p id="canvas-token-help" class="field-hint">
            {hasConfig
              ? "For security, the saved token is not shown. Enter a token to update the connection."
              : "Your token is stored locally and is never displayed after saving."}
          </p>
        </div>

        <button
          class="primary-action"
          type="submit"
          disabled={saving || loadingConfig}
        >
          {saving
            ? "Saving…"
            : hasConfig
              ? "Update connection"
              : "Save connection"}
        </button>
      </form>
    </section>

    <section class="settings-section" aria-labelledby="language-title" hidden>
      <div class="section-heading">
        <h2 id="language-title">Language</h2>
        <p>Choose the language used in the interface.</p>
      </div>
      <div class="field compact-field">
        <label for="language">Display language</label>
        <select
          id="language"
          name="language"
          aria-describedby="language-note"
          disabled
        >
          <option value="en">English</option>
          <option value="es">Español</option>
        </select>
        <p id="language-note" class="field-hint">Coming soon</p>
      </div>
    </section>

    {#if hasConfig}
      <section class="settings-section" aria-labelledby="cache-title">
        <div class="section-heading">
          <h2 id="cache-title">Cache</h2>
          <p>
            Remove locally stored Canvas responses. The next refresh will
            download them again.
          </p>
        </div>
        <div class="cache-actions">
          <button
            class="secondary-action"
            type="button"
            onclick={clearCache}
            disabled={clearingCache || saving}
          >
            <BroomLinear size={16} aria-hidden="true" />
            <span>{clearingCache ? "Clearing cache…" : "Clear cache"}</span>
          </button>
        </div>
      </section>
    {/if}

    <section class="settings-section" aria-labelledby="updates-title">
      <div class="section-heading">
        <h2 id="updates-title">Updates</h2>
        <p>Check GitHub Releases for a newer version of LazyCanvas.</p>
      </div>
      {#if currentVersion || updateInfo}
        <dl class="version-grid">
          <div class="version-item">
            <dt>Current version</dt>
            <dd>
              {updateInfo?.current_version || currentVersion || "Unknown"}
            </dd>
          </div>
          {#if updateInfo}
            <div class="version-item">
              <dt>Latest version</dt>
              <dd>{updateInfo.latest_version || "Unknown"}</dd>
            </div>
          {/if}
        </dl>
      {/if}
      <div class="cache-actions">
        <button
          class="secondary-action"
          type="button"
          onclick={checkForUpdates}
          disabled={checkingUpdates || saving}
        >
          <span>{checkingUpdates ? "Checking…" : "Check for updates"}</span>
        </button>
        {#if updateInfo?.update_available && updateInfo.release_url}
          <button
            class="secondary-action"
            type="button"
            onclick={() => openExternalURL(updateInfo!.release_url)}
          >
            <SquareTopDownLinear size={15} aria-hidden="true" />
            <span>View release</span>
          </button>
        {/if}
      </div>
    </section>
  </div>
</section>

<style>
  .settings-panel {
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
    color: var(--text);
    font-family:
      system-ui,
      -apple-system,
      BlinkMacSystemFont,
      "Segoe UI",
      Roboto,
      "Helvetica Neue",
      Arial,
      sans-serif,
      "Apple Color Emoji",
      "Segoe UI Emoji";
  }

  .settings-header {
    display: flex;
    align-items: center;
    height: var(--header-height);
    padding: 0 1.5rem;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
    flex-shrink: 0;
  }

  .settings-header h1 {
    margin: 0;
    color: var(--text);
    font-size: 1rem;
    font-weight: 600;
    letter-spacing: -0.01em;
  }

  .settings-header p {
    margin: 0.125rem 0 0;
    color: var(--text-muted);
    font-size: 0.8125rem;
  }

  .settings-content {
    flex: 1;
    min-height: 0;
    overflow: auto;
    padding: 1.5rem;
  }

  .settings-section:first-child {
    border-top: none;
  }

  .settings-section {
    width: min(100%, 48rem);
    padding-block: 1.25rem;
    border-top: 1px solid var(--border);
  }

  .section-heading h2 {
    margin: 0;
    color: var(--text);
    font-size: 0.95rem;
    font-weight: 600;
  }

  .section-heading p {
    max-width: 36rem;
    margin: 0.35rem 0 0;
    color: var(--text-muted);
    font-size: 0.8125rem;
    line-height: 1.5;
  }

  .connection-form {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    width: min(100%, 34rem);
    margin-top: 1.25rem;
  }

  .field {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 0.35rem;
  }

  .field label {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    color: var(--text-muted);
    font-size: 0.8125rem;
    font-weight: 500;
  }

  .field input,
  .field select {
    box-sizing: border-box;
    width: 100%;
    min-height: 48px;
    padding: 0.625rem 0.75rem;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text);
    font: inherit;
    font-size: max(1rem, 1em);
  }

  .field input::placeholder {
    color: #788293;
    opacity: 1;
  }

  .field input:focus-visible,
  .field select:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .field input:disabled,
  .field select:disabled {
    cursor: not-allowed;
    opacity: 0.55;
  }

  .field-hint {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.75rem;
    line-height: 1.45;
  }

  .compact-field {
    width: min(100%, 20rem);
    margin-top: 1rem;
  }

  .primary-action,
  .secondary-action {
    min-height: 44px;
    padding: 0.625rem 0.9rem;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text);
    font: inherit;
    font-size: 0.85rem;
    font-weight: 550;
    cursor: pointer;
  }

  .primary-action {
    align-self: flex-start;
    min-width: 9rem;
    border-color: var(--accent);
    background: var(--accent);
    color: #fff;
  }

  .primary-action:hover:not(:disabled) {
    border-color: var(--accent-hover);
    background: var(--accent-hover);
  }

  .secondary-action {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
  }

  .secondary-action:hover:not(:disabled) {
    border-color: var(--text-muted);
    color: var(--text);
  }

  .primary-action:focus-visible,
  .secondary-action:focus-visible {
    outline: 2px solid var(--text);
    outline-offset: 3px;
  }

  .primary-action:disabled,
  .secondary-action:disabled {
    cursor: not-allowed;
    opacity: 0.55;
  }

  .cache-actions {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.75rem 1rem;
    margin-top: 1rem;
  }

  .version-grid {
    display: flex;
    flex-wrap: wrap;
    gap: 1rem 2rem;
    margin: 1rem 0 0;
  }

  .version-item {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
  }

  .version-item dt {
    color: var(--text-muted);
    font-size: 0.72rem;
    font-weight: 500;
    letter-spacing: 0.03em;
    text-transform: uppercase;
  }

  .version-item dd {
    margin: 0;
    color: var(--text);
    font-size: 0.875rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }

  @media (max-width: 640px) {
    .settings-header {
      padding-inline: 1rem;
    }

    .settings-content {
      padding: 1rem;
    }
  }
</style>
