<script lang="ts">
  import type { SettingsSection } from "./Sidebar.svelte";
  import GeneralSettings from "./settings/GeneralSettings.svelte";
  // import AppearanceSettings from "./settings/AppearanceSettings.svelte";
  import AboutSettings from "./settings/AboutSettings.svelte";
  import { getLocale, translations } from "./i18n/index.svelte.ts";

  let {
    section = "general",
    hasConfig = false,
    onSaved,
  }: {
    section?: SettingsSection;
    hasConfig?: boolean;
    onSaved?: () => void;
  } = $props();

  const tr = $derived(translations[getLocale()]);

  const titles = $derived<Record<SettingsSection, string>>({
    general: tr.settings.general,
    appearance: tr.settings.appearance,
    about: tr.settings.about,
  });
</script>

<section class="flex h-full min-h-0 flex-col text-foreground">
  <header
    class="flex h-(--header-height) shrink-0 items-center justify-between gap-4 border-b border-border bg-background px-6 max-sm:px-4"
  >
    <h1 class="text-base font-semibold tracking-tight text-foreground">
      {titles[section]}
    </h1>
  </header>

  <div class="min-h-0 flex-1 overflow-auto p-6 max-sm:p-4">
    {#if section === "general"}
      <GeneralSettings {hasConfig} {onSaved} />
    <!-- {:else if section === "appearance"}
      <AppearanceSettings /> -->
    {:else}
      <AboutSettings />
    {/if}
  </div>
</section>
