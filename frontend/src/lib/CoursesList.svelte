<script lang="ts">
  import { onMount } from "svelte";
  import { formatError } from "./errors";
  import { CoursesService } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type { Course } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";
  import RefreshButton from "./RefreshButton.svelte";

  let {
    onSelectCourse,
  }: {
    onSelectCourse?: (course: Course) => void;
  } = $props();

  const BANNER_COLORS = [
    "#b83244",
    "#c25930",
    "#b57b24",
    "#2f7d64",
    "#2a6f82",
    "#365f96",
    "#4f5399",
    "#724c8c",
    "#8c4362",
    "#475d70",
  ];

  let courses = $state<Course[] | null>(null);
  let loading = $state(true);
  let refreshing = $state(false);
  let errorMsg = $state("");

  async function load() {
    loading = true;
    errorMsg = "";
    try {
      const data = await CoursesService.GetCourses();
      const loaded = (data ?? []).filter((c): c is Course => c !== null);
      courses = loaded;
    } catch (err) {
      errorMsg = formatError(err, "Failed to load courses");
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    load();
  });

  async function handleRefresh() {
    refreshing = true;
    errorMsg = "";
    try {
      const data = await CoursesService.RefreshCourses();
      courses = (data ?? []).filter(
        (course): course is Course => course !== null,
      );
    } catch (err) {
      errorMsg = formatError(err, "Failed to refresh courses");
    } finally {
      refreshing = false;
    }
  }

  function select(course: Course) {
    onSelectCourse?.(course);
  }

  function courseCode(course: Course): string {
    const code = course.course_code?.trim() ?? "";
    const name = course.name?.trim() ?? "";
    if (!code || code.toLowerCase() === name.toLowerCase()) return "";
    return code;
  }

  function bannerColorFor(id: number): string {
    let hash = 0;
    const str = String(id);
    for (let i = 0; i < str.length; i++) {
      hash = (hash << 5) - hash + str.charCodeAt(i);
      hash |= 0;
    }
    return BANNER_COLORS[Math.abs(hash) % BANNER_COLORS.length];
  }

  let courseCards = $derived(
    (courses ?? []).map((course) => ({
      course,
      code: courseCode(course),
      banner: bannerColorFor(course.id),
    })),
  );
</script>

<section class="courses-list">
  <header class="list-header">
    <div class="list-title-wrapper">
      <h2 class="list-title">Courses</h2>
      <p class="list-subtitle">Choose a course to view its assignments.</p>
    </div>
    <RefreshButton
      onRefresh={handleRefresh}
      inline
      disabled={loading || refreshing}
    />
  </header>

  {#if loading && courses === null}
    <div
      class="list"
      aria-busy="true"
      role="status"
      aria-label="Loading courses"
    >
      {#each [0, 1, 2, 3] as idx (idx)}
        <div class="course-skeleton" aria-hidden="true">
          <div class="skeleton-banner"></div>
          <div class="skeleton-body">
            <div class="skeleton-line short"></div>
            <div class="skeleton-line"></div>
          </div>
        </div>
      {/each}
    </div>
  {:else}
    {#if errorMsg}
      <div class="refresh-error" role="alert">
        <p>{errorMsg}</p>
        <button
          class="retry-btn"
          onclick={courses === null ? load : handleRefresh}
          disabled={loading || refreshing}
        >
          Try again
        </button>
      </div>
    {/if}

    {#if courses && courses.length === 0}
      <div class="state-message">
        <p>No courses found right now.</p>
      </div>
    {:else if courses}
      <div class="list" aria-busy={refreshing}>
        {#each courseCards as { course, code, banner } (course.id)}
          <button
            class="course-row"
            onclick={() => select(course)}
            style="--course-color: {banner}"
            aria-label={code
              ? `Open ${course.name}, ${code}`
              : `Open ${course.name}`}
          >
            <span class="course-mark" aria-hidden="true"></span>
            <span class="course-copy">
              {#if code}
                <span class="course-code">{code}</span>
              {/if}
              <span class="course-name">{course.name}</span>
            </span>
            <span class="course-arrow" aria-hidden="true">→</span>
          </button>
        {/each}
      </div>
    {/if}
  {/if}
</section>

<style>
  .courses-list {
    display: flex;
    flex-direction: column;
    height: 100%;
    position: relative;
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

  .list-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.75rem 1.5rem;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
    flex-shrink: 0;
  }

  .list-title-wrapper {
    min-width: 0;
    text-align: left;
  }

  .list-title {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .list-subtitle {
    margin: 0.125rem 0 0;
    font-size: 0.8125rem;
    color: var(--text-muted);
  }

  .state-message {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.875rem;
    padding: 3rem 1.5rem;
    text-align: center;
    color: var(--text-muted);
    font-size: 0.9rem;
  }

  .state-message p {
    margin: 0;
    max-width: 28rem;
    line-height: 1.5;
  }

  .refresh-error {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    margin: 0.75rem 1.5rem 0;
    padding: 0.625rem 0.75rem;
    border: 1px solid rgba(248, 113, 113, 0.35);
    border-radius: var(--radius);
    background: rgba(248, 113, 113, 0.08);
    color: var(--error);
    font-size: 0.8125rem;
  }

  .refresh-error p {
    margin: 0;
  }

  .retry-btn {
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text);
    border-radius: var(--radius);
    padding: 0.45rem 0.875rem;
    font-size: 0.85rem;
    font-weight: 500;
    cursor: pointer;
  }

  .retry-btn:hover {
    border-color: var(--text);
  }

  .list {
    display: flex;
    flex-direction: column;
    margin: 0;
    padding: 0.5rem 1.5rem 1.75rem;
    overflow: auto;
    flex: 1;
  }

  .course-row {
    --course-color: var(--accent);
    position: relative;
    display: grid;
    grid-template-columns: 4px minmax(0, 1fr) 1.5rem;
    align-items: center;
    gap: 1rem;
    width: 100%;
    min-height: 4.75rem;
    padding: 0.75rem 0;
    text-align: left;
    color: var(--text);
    background: transparent;
    border: 0;
    border-bottom: 1px solid var(--border);
    cursor: pointer;
  }

  .course-row:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 4px;
  }

  .course-row:hover {
    background: linear-gradient(
      90deg,
      rgba(255, 255, 255, 0.025),
      transparent 85%
    );
  }

  .course-mark {
    width: 4px;
    height: 2.5rem;
    border-radius: 2px;
    background: var(--course-color);
    transition:
      height 150ms ease,
      width 150ms ease;
  }

  .course-row:hover .course-mark,
  .course-row:focus-visible .course-mark {
    width: 5px;
    height: 3rem;
  }

  .course-copy {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    min-width: 0;
  }

  .course-code {
    color: var(--text-muted);
    font-size: 0.72rem;
    font-weight: 650;
    letter-spacing: 0.055em;
    line-height: 1.2;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .course-name {
    color: var(--text);
    font-size: 1rem;
    font-weight: 620;
    line-height: 1.35;
    overflow-wrap: anywhere;
  }

  .course-arrow {
    justify-self: end;
    color: var(--text-muted);
    font-size: 1.1rem;
    line-height: 1;
    transition:
      color 150ms ease,
      transform 150ms ease;
  }

  .course-row:hover .course-arrow,
  .course-row:focus-visible .course-arrow {
    color: var(--course-color);
    transform: translateX(3px);
  }

  .course-skeleton {
    display: grid;
    grid-template-columns: 4px minmax(0, 1fr);
    align-items: center;
    gap: 1rem;
    min-height: 4.75rem;
    border-bottom: 1px solid var(--border);
  }

  .skeleton-banner {
    width: 4px;
    height: 2.5rem;
    border-radius: 2px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-body {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .skeleton-line {
    width: 70%;
    height: 12px;
    border-radius: 3px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-line.short {
    width: 24%;
    height: 9px;
  }

  @keyframes pulse {
    0%,
    100% {
      opacity: 0.55;
    }
    50% {
      opacity: 1;
    }
  }

  @media (prefers-reduced-motion: reduce) {
    .course-mark,
    .course-arrow {
      transition: none;
    }

    .course-row:hover .course-mark,
    .course-row:focus-visible .course-mark {
      width: 4px;
      height: 2.5rem;
    }

    .course-row:hover .course-arrow,
    .course-row:focus-visible .course-arrow {
      transform: none;
    }

    .skeleton-banner,
    .skeleton-line {
      animation: none;
    }
  }

  @media (max-width: 640px) {
    .list-header {
      padding: 0.625rem 1rem;
    }

    .list {
      padding: 0.25rem 1rem 1.25rem;
    }

    .course-row {
      grid-template-columns: 4px minmax(0, 1fr) 1.25rem;
      gap: 0.75rem;
      min-height: 4.5rem;
    }
  }
</style>
