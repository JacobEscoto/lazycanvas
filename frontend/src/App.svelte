<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { ArrowLeftLinear } from "@icons-d2/svelte";
  import RefreshButton from "./lib/RefreshButton.svelte";
  import {
    ConfigService,
    UpdateService,
  } from "../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type { Course } from "../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";
  import { openExternalURL } from "./lib/url";
  import { toast } from "./lib/toast.svelte.ts";
  import SetupEmptyState from "@/lib/SetupEmptyState.svelte";
  import SettingsPanel from "@/lib/SettingsPanel.svelte";
  import CoursesList from "@/lib/CoursesList.svelte";
  import AssignmentsPanel from "@/lib/AssignmentsPanel.svelte";
  import CourseFilesPanel from "@/lib/CourseFilesPanel.svelte";
  import InboxPanel from "@/lib/InboxPanel.svelte";
  import CalendarPanel from "@/lib/CalendarPanel.svelte";
  import Sidebar, { type SettingsSection } from "@/lib/Sidebar.svelte";
  import { Toaster } from "$lib/components/ui/sonner/index.js";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import { getLocale, translations } from "./lib/i18n/index.svelte.ts";

  const tr = $derived(translations[getLocale()]);

  const SIDEBAR_STORAGE_KEY = "lazycanvas:sidebar-collapsed";

  type NavSection = "inbox" | "calendar" | "courses" | "settings";
  type CourseSection = "assignments" | "files";

  let hasConfig = $state(false);
  let loading = $state(true);
  let errorMsg = $state("");
  let selectedCourse = $state<Course | null>(null);
  let courseSection = $state<CourseSection>("assignments");
  let navSection: NavSection = $state("courses");

  let settingsSection = $state<SettingsSection>("general");

  function loadSidebarCollapsed(): boolean {
    try {
      return localStorage.getItem(SIDEBAR_STORAGE_KEY) === "true";
    } catch {
      return false;
    }
  }

  let collapsed = $state(loadSidebarCollapsed());

  let refreshAction = $state<{
    run: () => Promise<void>;
    disabled: boolean;
  } | null>(null);

  function registerRefreshAction(
    run: (() => Promise<void>) | null,
    disabled: boolean,
  ) {
    refreshAction = run ? { run, disabled } : null;
  }

  async function refreshCurrentView() {
    await refreshAction?.run();
  }

  const NAV_SECTIONS: NavSection[] = [
    "inbox",
    "calendar",
    "courses",
    "settings",
  ];

  onMount(() => {
    const offNav = Events.On("ui:navigate", (ev: any) => {
      const raw = ev?.data;
      const view = Array.isArray(raw) ? raw[0] : raw;
      if (
        typeof view === "string" &&
        NAV_SECTIONS.includes(view as NavSection)
      ) {
        openSection(view as NavSection);
      }
    });

    return () => {
      offNav?.();
    };
  });

  onMount(async () => {
    try {
      hasConfig = await ConfigService.HasConfig();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }

    try {
      const info = await UpdateService.CheckForUpdates(false);
      if (info?.update_available) {
        const versionLabel = info.latest_version || "A new version";
        toast.info(
          `Update available: ${versionLabel}`,
          0,
          info.release_url
            ? {
                label: "View release",
                onClick: () => openExternalURL(info.release_url),
              }
            : undefined,
        );
      }
    } catch {
      // Ignore silent startup update check failures.
    }
  });

  function toggleSidebar() {
    collapsed = !collapsed;
    try {
      localStorage.setItem(SIDEBAR_STORAGE_KEY, String(collapsed));
    } catch {
      // ignore storage errors
    }
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.ctrlKey && event.shiftKey && event.key === "s") {
      event.preventDefault();
      toggleSidebar();
    }
  }

  onMount(() => {
    window.addEventListener("keydown", handleKeydown);
    return () => {
      window.removeEventListener("keydown", handleKeydown);
    };
  });

  async function reload() {
    errorMsg = "";
    loading = true;
    try {
      hasConfig = await ConfigService.HasConfig();
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : String(err);
    } finally {
      loading = false;
    }
  }

  function openCourses() {
    refreshAction = null;
    selectedCourse = null;
    courseSection = "assignments";
    navSection = "courses";
  }

  function openSection(section: NavSection, sub?: SettingsSection) {
    refreshAction = null;
    navSection = section;
    if (sub) settingsSection = sub;
    selectedCourse = null;
    courseSection = "assignments";
  }
</script>

<Tooltip.Provider>
  <main class="app">
    <Sidebar
      active={navSection}
      {settingsSection}
      {collapsed}
      needsConfig={!loading && !errorMsg && !hasConfig}
      onToggle={toggleSidebar}
      onNavigate={openSection}
    />
    <div class="app-body">
      <div class="app-content">
        {#if loading}
          <div class="loader">
            <p class="status">Checking local configuration…</p>
          </div>
        {:else if navSection === "settings"}
          <SettingsPanel
            section={settingsSection}
            {hasConfig}
            onSaved={() => {
              hasConfig = true;
              errorMsg = "";
            }}
          />
        {:else if errorMsg}
          <div class="error-state">
            <p class="error">{errorMsg}</p>
            <button class="btn" onclick={reload}>Try again</button>
          </div>
        {:else if !hasConfig}
          <SetupEmptyState
            section={navSection}
            onConfigure={() => openSection("settings")}
          />
        {:else if navSection === "inbox"}
          <InboxPanel />
        {:else if navSection === "calendar"}
          <CalendarPanel />
        {:else if selectedCourse}
          <section class="course-detail">
            <header class="course-header">
              <div class="course-header-left">
                <button
                  class="back-btn"
                  type="button"
                  onclick={openCourses}
                  aria-label={tr.courseDetail.backToCourses}
                >
                  <ArrowLeftLinear size={14} />
                  <span>{tr.courseDetail.back}</span>
                </button>
                <div class="course-heading">
                  <h1 class="course-name">{selectedCourse.name}</h1>
                  {#if selectedCourse.course_code}
                    <p class="course-code">{selectedCourse.course_code}</p>
                  {/if}
                </div>
              </div>
              <RefreshButton
                onRefresh={refreshCurrentView}
                inline
                disabled={!refreshAction || refreshAction.disabled}
              />
            </header>

            <header
              class="course-tabs"
              role="tablist"
              aria-label={tr.courseDetail.sections}
            >
              <button
                class={[
                  "course-tab",
                  { active: courseSection === "assignments" },
                ]}
                role="tab"
                aria-selected={courseSection === "assignments"}
                onclick={() => (courseSection = "assignments")}
              >
                {tr.courseDetail.assignmentsTab}
              </button>
              <button
                class={["course-tab", { active: courseSection === "files" }]}
                role="tab"
                aria-selected={courseSection === "files"}
                onclick={() => (courseSection = "files")}
              >
                {tr.courseDetail.filesTab}
              </button>
            </header>

            {#if courseSection === "assignments"}
              <AssignmentsPanel
                course={selectedCourse}
                onRefreshReady={registerRefreshAction}
              />
            {:else}
              <CourseFilesPanel
                course={selectedCourse}
                onRefreshReady={registerRefreshAction}
              />
            {/if}
          </section>
        {:else}
          <CoursesList
            onSelectCourse={(course) => {
              refreshAction = null;
              selectedCourse = course;
              courseSection = "assignments";
              navSection = "courses";
            }}
          />
        {/if}
      </div>
    </div>
  </main>

  <Toaster position="top-center" closeButton />
</Tooltip.Provider>

<style>
  .loader,
  .error-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 40vh;
    padding: 1.5rem;
    color: var(--text);
  }

  .error-state {
    gap: 1rem;
    text-align: center;
  }

  .error {
    margin: 0;
    color: var(--error);
    font-size: 0.85rem;
  }

  .status {
    margin: 0;
    color: var(--text-muted);
    font-size: 0.85rem;
  }

  .app {
    display: flex;
    flex-direction: row;
    width: 100%;
    height: 100vh;
    height: 100dvh;
    background: var(--panel);
    color: var(--text);
    font-family: var(--font-sans);
    overflow: hidden;
  }

  .app-body {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-width: 0;
    overflow: hidden;
  }

  .btn {
    display: inline-flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.875rem;
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text);
    border-radius: var(--radius);
    font-size: 0.875rem;
    font-weight: 500;
    cursor: pointer;
  }

  .btn:hover {
    border-color: var(--text);
  }

  .btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .app-content {
    flex: 1;
    overflow: hidden;
    padding: 0;
  }

  .course-detail {
    display: grid;
    grid-template-rows: 68px 46px minmax(0, 1fr);
    height: 100%;
  }

  .course-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.75rem 1.5rem;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
  }

  .course-header-left {
    display: flex;
    align-items: center;
    gap: 0.875rem;
    min-width: 0;
    flex: 1;
  }

  .back-btn {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    min-height: 28px;
    padding: 0.25rem 0.375rem;
    border: none;
    border-radius: var(--radius);
    background: transparent;
    color: var(--text-muted);
    font-size: 0.78rem;
    font-weight: 500;
    cursor: pointer;
  }

  .back-btn:hover {
    color: var(--text);
  }

  .back-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 2px rgba(227, 36, 52, 0.25);
  }

  .course-heading {
    min-width: 0;
  }

  .course-name {
    margin: 0;
    overflow: hidden;
    color: var(--text);
    font-size: 1rem;
    font-weight: 600;
    letter-spacing: -0.01em;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .course-code {
    margin: 0.125rem 0 0;
    overflow: hidden;
    color: var(--text-muted);
    font-size: 0.78rem;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .course-tabs {
    display: flex;
    align-items: stretch;
    gap: 0.25rem;
    padding: 0 1.5rem;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
  }

  .course-tab {
    position: relative;
    border: none;
    background: transparent;
    color: var(--text-muted);
    padding: 0 0.75rem;
    font-size: 0.82rem;
    font-weight: 600;
    cursor: pointer;
  }

  .course-tab.active {
    color: var(--text);
  }

  .course-tab.active::after {
    content: "";
    position: absolute;
    right: 0.75rem;
    bottom: -1px;
    left: 0.75rem;
    height: 2px;
    background: var(--accent);
  }

  .course-tab:focus-visible {
    outline: none;
    box-shadow: inset 0 0 0 2px rgba(227, 36, 52, 0.25);
  }

  @media (max-width: 640px) {
    .course-detail {
      grid-template-rows: 60px 46px minmax(0, 1fr);
    }

    .course-header {
      padding-inline: 1rem;
    }

    .course-tabs {
      padding-inline: 1rem;
    }
  }
</style>
