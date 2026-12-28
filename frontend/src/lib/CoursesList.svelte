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
  let loading = $state(false);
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
      courses = [];
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    load();
  });

  async function handleRefresh() {
    await load();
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
  </header>

  {#if loading}
    <div
      class="list"
      aria-busy="true"
      role="status"
      aria-label="Loading courses"
    >
      {#each [0, 1, 2, 3] as idx (idx)}
        <div class="card-skeleton" aria-hidden="true">
          <div class="skeleton-banner"></div>
          <div class="skeleton-body">
            <div class="skeleton-line short"></div>
            <div class="skeleton-line"></div>
          </div>
        </div>
      {/each}
    </div>
  {:else if errorMsg}
    <div class="state-message error">
      <p>{errorMsg}</p>
      <button class="retry-btn" onclick={load}>Try again</button>
    </div>
  {:else if courses && courses.length === 0}
    <div class="state-message">
      <p>No courses found right now.</p>
    </div>
  {:else if courses}
    <div class="list">
      {#each courseCards as { course, code, banner } (course.id)}
        <button class="card" onclick={() => select(course)}>
          <div
            class="card-banner"
            style="background-color: {banner}"
            aria-hidden="true"
          ></div>
          <div class="card-body">
            {#if code}
              <span class="card-code">{code}</span>
            {/if}
            <h3 class="card-name">{course.name}</h3>
          </div>
        </button>
      {/each}
    </div>
  {/if}

  <RefreshButton onRefresh={handleRefresh} />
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

  .state-message.error {
    color: var(--error);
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
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(250px, 1fr));
    align-content: start;
    gap: 0.625rem;
    margin: 0;
    padding: 1.25rem 1.5rem 1.75rem;
    overflow: auto;
    flex: 1;
  }

  .card {
    display: flex;
    flex-direction: column;
    align-items: stretch;
    padding: 0;
    text-align: left;
    background: #111722;
    border: none;
    border-radius: 8px;
    overflow: hidden;
    cursor: pointer;
    transition: background-color 0.15s ease;
    min-width: 0;
  }

  .card:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .card:hover {
    background: #171f2b;
  }

  .card-banner {
    width: 100%;
    height: 4px;
    flex-shrink: 0;
  }

  .card-body {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    padding: 0.75rem 0.85rem 0.85rem;
    min-width: 0;
    flex: 1;
  }

  .card-code {
    font-size: 0.72rem;
    font-weight: 500;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    color: var(--text-muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .card-name {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 600;
    line-height: 1.35;
    color: var(--text);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .card-skeleton {
    display: flex;
    flex-direction: column;
    border-radius: 8px;
    background: #10151d;
    overflow: hidden;
  }

  .skeleton-banner {
    height: 4px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-body {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    padding: 0.95rem 1rem 1rem;
  }

  .skeleton-line {
    height: 12px;
    border-radius: 4px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-line.short {
    width: 38%;
    height: 10px;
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
    .card,
    .card-banner {
      transition: none;
    }

    .card:hover {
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
      grid-template-columns: 1fr;
      padding: 1rem;
    }
  }
</style>
