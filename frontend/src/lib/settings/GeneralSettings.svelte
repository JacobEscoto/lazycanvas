<script lang="ts">
  import { onMount } from "svelte";
  import {
    AltArrowDownLinear,
    BroomLinear,
    QuestionCircleLinear,
  } from "@icons-d2/svelte";
  import { Checkbox } from "$lib/components/ui/checkbox/index.js";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
  import {
    CacheService,
    ConfigService,
  } from "../../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import { toast } from "../toast.svelte.ts";
  import {
    getLocale,
    interpolate,
    setLocale,
    translations,
    type Locale,
  } from "../i18n/index.svelte.ts";

  const tr = $derived(translations[getLocale()]);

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
  let minimizeToTray = $state(false);
  let savingTray = $state(false);
  let pollingInterval = $state(30);
  let savingPolling = $state(false);

  const pollingOptions = $derived<{ value: number; label: string }[]>([
    { value: 0, label: tr.general.pollingOff },
    ...[10, 15, 30, 60].map((minutes) => ({
      value: minutes,
      label: interpolate(tr.general.pollingEvery, { minutes }),
    })),
  ]);

  const languageOptions: { value: Locale; label: string }[] = [
    { value: "en", label: "English" },
    { value: "es", label: "Español" },
  ];

  const pollingLabel = $derived(
    pollingOptions.find((option) => option.value === pollingInterval)
      ?.label ??
      interpolate(tr.general.pollingEvery, { minutes: pollingInterval }),
  );

  onMount(async () => {
    try {
      minimizeToTray = await ConfigService.GetMinimizeToTray();
    } catch {
      // Ignore tray preference load errors.
    }

    try {
      pollingInterval = await ConfigService.GetPollingInterval();
    } catch {
      // Ignore polling preference load errors.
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
      toast.error(tr.general.enterBoth);
      return;
    }

    saving = true;
    try {
      await ConfigService.Save(trimmedURL, trimmedToken);
      instituteURL = trimmedURL;
      token = "";
      toast.success(tr.general.connectionSaved);
      onSaved?.();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      saving = false;
    }
  }

  async function toggleMinimizeToTray(checked: boolean) {
    savingTray = true;
    try {
      await ConfigService.SetMinimizeToTray(checked);
      minimizeToTray = checked;
    } catch {
      toast.error(tr.general.traySaveFailed);
    } finally {
      savingTray = false;
    }
  }

  async function setPollingInterval(value: string) {
    const minutes = Number(value);
    if (Number.isNaN(minutes) || minutes === pollingInterval) return;
    savingPolling = true;
    try {
      await ConfigService.SetPollingInterval(minutes);
      pollingInterval = minutes;
      toast.success(tr.general.pollingSaved);
    } catch {
      toast.error(tr.general.pollingSaveFailed);
    } finally {
      savingPolling = false;
    }
  }

  async function clearCache() {
    clearingCache = true;
    try {
      await CacheService.Clear();
      toast.success(tr.general.cacheCleared);
    } catch {
      toast.error(tr.general.cacheClearFailed);
    } finally {
      clearingCache = false;
    }
  }
</script>

<div class="mx-auto flex w-full max-w-2xl flex-col">
  <section class="py-6 first:pt-0" aria-labelledby="connection-title">
    <div class="flex max-w-xl items-center gap-2">
      <h2
        id="connection-title"
        class="text-[0.95rem] font-semibold text-foreground"
      >
        {tr.general.connectionTitle}
      </h2>
      <Tooltip.Root>
        <Tooltip.Trigger
          class="inline-flex cursor-help text-muted-foreground/70 transition-colors hover:text-muted-foreground"
          aria-label={tr.general.aboutConnection}
        >
          <QuestionCircleLinear size={15} />
        </Tooltip.Trigger>
        <Tooltip.Content side="top">
          {hasConfig
            ? tr.general.connectionTooltipWithConfig
            : tr.general.connectionTooltipNoConfig}
        </Tooltip.Content>
      </Tooltip.Root>
    </div>

    <form class="mt-5 flex max-w-xl flex-col gap-4" onsubmit={handleSave}>
      <div class="flex flex-col gap-1.5">
        <label
          for="canvas-url"
          class="text-[0.8125rem] font-medium text-foreground/85"
        >
          {tr.general.canvasUrl}
        </label>
        <input
          id="canvas-url"
          name="canvas-url"
          type="url"
          bind:value={instituteURL}
          placeholder={loadingConfig
            ? tr.general.loadingSavedAddress
            : "https://canvas.example.edu"}
          autocomplete="url"
          inputmode="url"
          autocapitalize="none"
          spellcheck="false"
          disabled={saving || loadingConfig}
          required
          class="min-h-11 w-full rounded-md border border-border bg-input px-3 py-2 text-sm text-foreground placeholder:text-[#788293] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-55"
        />
      </div>

      <div class="flex flex-col gap-1.5">
        <div class="flex items-baseline justify-between gap-3">
          <label
            for="canvas-token"
            class="text-[0.8125rem] font-medium text-foreground/85"
          >
            {tr.general.accessToken}
          </label>
          <span class="text-[11px] text-muted-foreground">
            {hasConfig ? tr.general.savedTokenHidden : tr.general.storedLocally}
          </span>
        </div>
        <input
          id="canvas-token"
          name="canvas-token"
          type="password"
          bind:value={token}
          placeholder={tr.general.tokenPlaceholder}
          autocomplete="new-password"
          autocapitalize="none"
          spellcheck="false"
          disabled={saving || loadingConfig}
          required
          class="min-h-11 w-full rounded-md border border-border bg-input px-3 py-2 text-sm text-foreground placeholder:text-[#788293] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-55"
        />
      </div>

      <div class="pt-1">
        <button
          type="submit"
          disabled={saving || loadingConfig}
          class="inline-flex min-h-10 min-w-36 cursor-pointer items-center justify-center rounded-md bg-primary px-4 py-2 text-sm font-medium text-primary-foreground hover:bg-(--accent-hover) focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground disabled:cursor-not-allowed disabled:opacity-55"
        >
          {saving ? tr.general.saving : hasConfig ? tr.general.saveChanges : tr.general.saveConnection}
        </button>
      </div>
    </form>
  </section>

  <section class="border-t border-border py-6" aria-labelledby="behavior-title">
    <div class="flex max-w-xl items-center gap-2">
      <h2
        id="behavior-title"
        class="text-[0.95rem] font-semibold text-foreground"
      >
        {tr.general.behaviorTitle}
      </h2>
      <Tooltip.Root>
        <Tooltip.Trigger
          class="inline-flex cursor-help text-muted-foreground/70 transition-colors hover:text-muted-foreground"
          aria-label={tr.general.aboutBehavior}
        >
          <QuestionCircleLinear size={15} />
        </Tooltip.Trigger>
        <Tooltip.Content side="top">
          {tr.general.behaviorTooltip}
        </Tooltip.Content>
      </Tooltip.Root>
    </div>

    <label
      class="mt-4 flex max-w-xl cursor-pointer items-start gap-3 text-sm text-foreground"
    >
      <Checkbox
        checked={minimizeToTray}
        disabled={savingTray}
        onCheckedChange={(value) => toggleMinimizeToTray(value === true)}
        aria-label={tr.general.minimizeToTray}
      />
      <span class="flex flex-col gap-0.5">
        <span>{tr.general.minimizeToTray}</span>
        <span class="text-xs leading-relaxed text-muted-foreground">
          {tr.general.minimizeToTrayDescription}
        </span>
      </span>
    </label>

    <div class="mt-5 flex max-w-xl items-center justify-between gap-3">
      <span class="flex items-center gap-2 text-sm text-foreground">
        <span>{tr.general.backgroundRefresh}</span>
        <Tooltip.Root>
          <Tooltip.Trigger
            class="inline-flex cursor-help text-muted-foreground/70 transition-colors hover:text-muted-foreground"
            aria-label={tr.general.aboutBackgroundRefresh}
          >
            <QuestionCircleLinear size={15} />
          </Tooltip.Trigger>
          <Tooltip.Content side="top">
            {tr.general.backgroundRefreshTooltip}
          </Tooltip.Content>
        </Tooltip.Root>
      </span>
      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          {#snippet child({ props: menuProps })}
            <button
              {...menuProps}
              type="button"
              disabled={savingPolling}
              aria-label={tr.general.pollingInterval}
              class="inline-flex min-h-10 items-center justify-center gap-2 rounded-md border border-border bg-input px-3.5 py-2 text-sm text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground disabled:cursor-not-allowed disabled:opacity-55"
            >
              <span>{pollingLabel}</span>
              <AltArrowDownLinear size={14} aria-hidden="true" />
            </button>
          {/snippet}
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="end" class="w-44">
          <DropdownMenu.RadioGroup
            value={String(pollingInterval)}
            onValueChange={(value) => setPollingInterval(value)}
          >
            {#each pollingOptions as option (option.value)}
              <DropdownMenu.RadioItem value={String(option.value)}>
                {option.label}
              </DropdownMenu.RadioItem>
            {/each}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    </div>
  </section>

  <section class="border-t border-border py-6" aria-labelledby="language-title">
    <div class="flex max-w-xl items-center gap-2">
      <h2
        id="language-title"
        class="text-[0.95rem] font-semibold text-foreground"
      >
        {tr.general.languageTitle}
      </h2>
    </div>

    <div class="mt-4 flex max-w-xl items-center justify-between gap-3">
      <span class="text-sm text-foreground">
        <span>{tr.general.displayLanguage}</span>
      </span>
      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          {#snippet child({ props: menuProps })}
            <button
              {...menuProps}
              type="button"
              aria-label={tr.general.displayLanguage}
              class="inline-flex min-h-10 items-center justify-center gap-2 rounded-md border border-border bg-input px-3.5 py-2 text-sm text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground"
            >
              <span>{languageOptions.find((option) => option.value === getLocale())?.label}</span>
              <AltArrowDownLinear size={14} aria-hidden="true" />
            </button>
          {/snippet}
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="end" class="w-44">
          <DropdownMenu.RadioGroup
            value={getLocale()}
            onValueChange={(value) => setLocale(value as Locale)}
          >
            {#each languageOptions as option (option.value)}
              <DropdownMenu.RadioItem value={option.value}>
                {option.label}
              </DropdownMenu.RadioItem>
            {/each}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
    </div>
  </section>

  {#if hasConfig}
    <section class="border-t border-border py-6" aria-labelledby="cache-title">
      <div
        class="flex max-w-xl flex-col gap-4 sm:flex-row sm:items-start sm:justify-between"
      >
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <h2
              id="cache-title"
              class="text-[0.95rem] font-semibold text-foreground"
            >
              {tr.general.localDataTitle}
            </h2>
            <Tooltip.Root>
              <Tooltip.Trigger
                class="inline-flex cursor-help text-muted-foreground/70 transition-colors hover:text-muted-foreground"
                aria-label={tr.general.aboutLocalData}
              >
                <QuestionCircleLinear size={15} />
              </Tooltip.Trigger>
              <Tooltip.Content side="top">
                {tr.general.localDataTooltip}
              </Tooltip.Content>
            </Tooltip.Root>
          </div>
        </div>

        <button
          type="button"
          onclick={clearCache}
          disabled={clearingCache || saving}
          class="inline-flex min-h-10 shrink-0 cursor-pointer items-center justify-center gap-2 self-start rounded-md border border-border bg-input px-3.5 py-2 text-sm font-medium text-foreground hover:border-muted-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-foreground disabled:cursor-not-allowed disabled:opacity-55"
        >
          <BroomLinear size={16} aria-hidden="true" />
          <span>{clearingCache ? tr.general.clearingCache : tr.general.clearCache}</span>
        </button>
      </div>
    </section>
  {/if}
</div>
