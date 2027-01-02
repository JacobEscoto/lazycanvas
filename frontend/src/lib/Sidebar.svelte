<script lang="ts">
  import {
    CalendarLinear,
    InboxLinear,
    NotebookLinear,
    PanelLeftCloseLinear,
    SettingsLinear,
    InfoCircleLinear,
    // PaletteLinear,
  } from "@icons-d2/svelte";
  import AppIcon from "./AppIcon.svelte";
  import { getLocale, translations } from "./i18n/index.svelte.ts";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";

  const tr = $derived(translations[getLocale()]);

  export type SettingsSection = "general" | "appearance" | "about";

  let {
    active = "courses",
    settingsSection = "general",
    collapsed = false,
    onToggle,
    onNavigate,
    needsConfig = false,
  }: {
    active?: "inbox" | "calendar" | "courses" | "settings";
    settingsSection?: SettingsSection;
    collapsed?: boolean;
    onToggle?: () => void;
    onNavigate?: (
      section: "inbox" | "calendar" | "courses" | "settings",
      sub?: SettingsSection,
    ) => void;
    needsConfig?: boolean;
  } = $props();

  function navigate(section: "inbox" | "calendar" | "courses" | "settings") {
    if (section === active) return;
    onNavigate?.(section);
  }

  function openSettings(sub: SettingsSection) {
    onNavigate?.("settings", sub);
  }

  const sections = $derived<
    {
      id: "inbox" | "calendar" | "courses";
      label: string;
      icon: any;
    }[]
  >([
    { id: "inbox", label: tr.sidebar.inbox, icon: InboxLinear },
    { id: "courses", label: tr.sidebar.courses, icon: NotebookLinear },
    { id: "calendar", label: tr.sidebar.calendar, icon: CalendarLinear },
  ]);
</script>

<nav
  class={collapsed ? "sidebar collapsed" : "sidebar"}
  aria-label={tr.sidebar.mainNavigation}
>
  <div class="brand">
    <div class="brand-group">
      <button
        class="brand-mark"
        type="button"
        onclick={onToggle}
        title={collapsed ? tr.sidebar.expandSidebar : tr.sidebar.collapseSidebar}
        aria-label={collapsed
          ? tr.sidebar.expandSidebar
          : tr.sidebar.collapseSidebar}
      >
        <AppIcon size={24} />
      </button>
      {#if !collapsed}
        <span class="brand-name">LazyCanvas</span>
      {/if}
    </div>
    {#if !collapsed}
      <button
        class="toggle"
        type="button"
        onclick={onToggle}
        title={tr.sidebar.collapseSidebar}
        aria-label={tr.sidebar.collapseSidebar}
      >
        <PanelLeftCloseLinear size={18} />
      </button>
    {/if}
  </div>

  <ul class="nav">
    {#each sections as section}
      <li class="nav-item">
        <Tooltip.Root disabled={!collapsed}>
          <Tooltip.Trigger>
            {#snippet child({ props })}
              <button
                {...props}
                class="nav-link {section.id === active ? 'active' : ''}"
                type="button"
                onclick={() => navigate(section.id)}
                aria-pressed={section.id === active}
                aria-label={section.label}
              >
                <span class="nav-icon">
                  <section.icon size={18} />
                </span>
                {#if !collapsed}
                  <span class="nav-label">{section.label}</span>
                {/if}
              </button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content side="right">{section.label}</Tooltip.Content>
        </Tooltip.Root>
      </li>
    {/each}
  </ul>

  <div class="sidebar-footer">
    <DropdownMenu.Root>
      <DropdownMenu.Trigger>
        {#snippet child({ props: menuProps })}
          <Tooltip.Root disabled={!collapsed}>
            <Tooltip.Trigger>
              {#snippet child({ props: tooltipProps })}
                <button
                  {...tooltipProps}
                  {...menuProps}
                  class="nav-link settings-link {active === 'settings'
                    ? 'active'
                    : ''}"
                  type="button"
                  aria-label={tr.sidebar.settings}
                  aria-pressed={active === "settings"}
                >
                  <span class="nav-icon">
                    <SettingsLinear size={18} />
                  </span>
                  {#if !collapsed}
                    <span class="nav-label">{tr.sidebar.settings}</span>
                  {/if}
                  {#if needsConfig}
                    <span class="needs-config-dot" aria-hidden="true"></span>
                  {/if}
                </button>
              {/snippet}
            </Tooltip.Trigger>
            <Tooltip.Content side="right">
              {needsConfig ? tr.sidebar.settingsSetupRequired : tr.sidebar.settings}
            </Tooltip.Content>
          </Tooltip.Root>
        {/snippet}
      </DropdownMenu.Trigger>

      <DropdownMenu.Content
        side={collapsed ? "right" : "top"}
        align={collapsed ? "end" : "start"}
        sideOffset={8}
        class="w-48"
      >
        <DropdownMenu.Item onclick={() => openSettings("general")}>
          <SettingsLinear size={16} />
          <span>{tr.sidebar.general}</span>
        </DropdownMenu.Item>
        <!-- <DropdownMenu.Item onclick={() => openSettings("appearance")}>
          <PaletteLinear size={16} />
          <span>{tr.sidebar.appearance}</span>
        </DropdownMenu.Item> -->
        <DropdownMenu.Separator />
        <DropdownMenu.Item onclick={() => openSettings("about")}>
          <InfoCircleLinear size={16} />
          <span>{tr.sidebar.about}</span>
        </DropdownMenu.Item>
      </DropdownMenu.Content>
    </DropdownMenu.Root>
  </div>
</nav>

<style>
  .sidebar {
    display: flex;
    flex-direction: column;
    width: 280px;
    height: 100%;
    background: var(--panel);
    border-right: 1px solid var(--border);
    flex-shrink: 0;
    color: var(--text);
    transition: width 0.3s ease;
    overflow-x: hidden;
  }

  .sidebar.collapsed {
    width: 80px;
  }

  .brand {
    display: flex;
    align-items: center;
    justify-content: space-between;
    height: var(--header-height);
    padding: 0rem 1.5rem;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .brand-group {
    display: flex;
    align-items: center;
    gap: 0.5rem;
  }

  .sidebar.collapsed .brand {
    justify-content: center;
    padding: 0;
    gap: 0;
  }

  .sidebar.collapsed .brand-group {
    gap: 0;
  }

  .sidebar.collapsed .brand-mark {
    border-radius: 50%;
  }

  .brand-mark {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 40px;
    height: 40px;
    border-radius: var(--radius);
    flex-shrink: 0;
    cursor: pointer;
    border: none;
    background: transparent;
    padding: 0;
    color: inherit;
    font: inherit;
  }

  .brand-mark:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .brand-name {
    font-size: 1.125rem;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text);
    white-space: nowrap;
  }

  .toggle {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    background: transparent;
    color: var(--text-muted);
    border-radius: var(--radius);
    cursor: pointer;
    flex-shrink: 0;
    padding: 0;
    border: none;
  }

  .toggle:hover {
    background: #171717;
    color: var(--text);
  }

  .toggle:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .nav {
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
    list-style: none;
    margin: 0;
    padding: 0.75rem 1rem;
    flex: 1;
    overflow-y: auto;
  }

  .nav-item {
    margin: 0;
  }

  .sidebar-footer {
    flex-shrink: 0;
    padding: 0.75rem 1rem 1rem;
    border-top: 1px solid var(--border);
  }

  .settings-link {
    position: relative;
  }

  .needs-config-dot {
    width: 6px;
    height: 6px;
    margin-inline-start: auto;
    border-radius: 50%;
    background: var(--accent);
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.12);
  }

  .nav-link {
    display: inline-flex;
    align-items: center;
    gap: 0.75rem;
    width: 100%;
    padding: 0.625rem 1rem;
    border: none;
    background: transparent;
    color: var(--text-muted);
    font-size: 0.875rem;
    font-weight: 500;
    text-align: left;
    cursor: pointer;
    border-radius: var(--radius);
    transition:
      background 0.18s ease,
      color 0.18s ease;
  }

  .nav-link .nav-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    flex-shrink: 0;
  }

  .nav-link:hover {
    background: #171717;
    color: var(--text);
  }

  .nav-link.active {
    background: #171717;
    color: var(--text);
  }

  .nav-link.active .nav-icon {
    color: var(--accent);
  }

  .sidebar.collapsed .nav-link {
    justify-content: center;
    padding: 0.625rem 0;
  }

  .sidebar.collapsed .nav-icon {
    width: auto;
  }

  .sidebar.collapsed .nav,
  .sidebar.collapsed .sidebar-footer {
    padding-inline: 0.5rem;
  }

  .sidebar.collapsed .needs-config-dot {
    position: absolute;
    top: 0.5rem;
    right: 0.75rem;
    margin: 0;
  }

  .nav-link:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  @media (max-width: 640px) {
    .sidebar {
      width: 240px;
    }
    .sidebar.collapsed {
      width: 72px;
    }
    .brand-name {
      font-size: 1rem;
    }
    .nav-link {
      padding: 0.5rem 0.875rem;
      font-size: 0.8125rem;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .sidebar {
      transition: none;
    }
    .nav-link {
      transition: none;
    }
  }
</style>
