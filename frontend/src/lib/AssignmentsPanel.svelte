<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import {
    ArrowLeftLinear,
    ArrowRightLinear,
    CalendarLinear,
    CheckCircleLinear,
    ClockCircleLinear,
    DocumentLinear,
    DangerSquareLinear,
    FileRightLinear,
    SquareTopDownLinear,
  } from "@icons-d2/svelte";
  import { openExternalURL } from "./url";
  import { formatError } from "./errors";
  import { toast } from "./toast.svelte.ts";
  import {
    AssignmentsService,
    ExportService,
  } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type {
    Assignment,
    Course,
  } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";
  import * as Pagination from "$lib/components/ui/pagination/index.js";
  import { Skeleton } from "$lib/components/ui/skeleton/index.js";
  import {
    getLocale,
    interpolate,
    translations,
  } from "./i18n/index.svelte.ts";

  const tr = $derived(translations[getLocale()]);

  let {
    course,
    onRefreshReady,
  }: {
    course?: Course;
    onRefreshReady?: (
      refresh: (() => Promise<void>) | null,
      disabled: boolean,
    ) => void;
  } = $props();

  let assignments = $state<Assignment[] | null>(null);
  let loading = $state(true);
  let refreshing = $state(false);
  let loadFailed = $state(false);
  let currentPage = $state(1);
  const pageSize = 15;

  let isDetailOpen = $state(false);
  let openAssignment = $state<Assignment | null>(null);
  let loadingDetail = $state(false);
  let exporting = $state(false);

  async function load() {
    if (!course) return;
    currentPage = 1;
    loading = true;
    loadFailed = false;
    try {
      const data = await AssignmentsService.GetAssignments(course.id);
      assignments = (data ?? []).filter((a): a is Assignment => a !== null);
    } catch (err) {
      loadFailed = true;
      toast.error(formatError(err, tr.assignments.loadFailed));
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    load();
  });

  async function handleRefresh() {
    if (!course) return;
    refreshing = true;
    try {
      const data = await AssignmentsService.RefreshAssignments(course.id);
      assignments = (data ?? []).filter(
        (item): item is Assignment => item !== null,
      );
      loadFailed = false;
      currentPage = Math.min(
        currentPage,
        Math.max(1, Math.ceil(assignments.length / pageSize)),
      );
    } catch (err) {
      toast.error(formatError(err, tr.assignments.refreshFailed));
    } finally {
      refreshing = false;
    }
  }

  function exportFilename(course: Course): string {
    const label = (
      course.course_code?.trim() ||
      course.name?.trim() ||
      `course-${course.id}`
    )
      .replace(/[\\?%*:|"<>]/g, "-")
      .replaceAll("/", "-")
      .replace(/\s+/g, "_");
    return `${label || `course-${course.id}`}_grades.xlsx`;
  }

  async function handleExport() {
    if (!course || exporting) return;

    exporting = true;
    try {
      const outputPath = await ExportService.SelectGradesSavePath(
        exportFilename(course),
      );
      if (!outputPath) return;

      const result = await ExportService.ExportCourseGrades(
        course.id,
        outputPath,
      );
      if (!result) throw new Error(tr.assignments.exportNoResult);
      toast.success(
        interpolate(tr.assignments.gradebookSaved, {
          path: result.output_path || outputPath,
        }),
      );
    } catch (err) {
      toast.error(formatError(err, tr.assignments.exportFailed));
    } finally {
      exporting = false;
    }
  }

  $effect(() => {
    onRefreshReady?.(handleRefresh, loading || refreshing);
  });

  onDestroy(() => onRefreshReady?.(null, true));

  function formatDate(
    ts: string | null | undefined,
    fallback = tr.assignments.noDueDate,
  ): string {
    if (!ts) return fallback;
    try {
      return new Date(ts).toLocaleString(getLocale(), {
        dateStyle: "medium",
        timeStyle: "short",
      });
    } catch {
      return fallback;
    }
  }

  type SubmissionKind = "missing" | "late" | "graded" | "submitted" | "other";

  function submissionMeta(a: Assignment): {
    label: string;
    color: string;
    bg: string;
    isGraded: boolean;
    kind: SubmissionKind;
  } {
    const sub = a.submission;
    if (!sub) {
      return {
        label: tr.assignments.statusNotSubmitted,
        color: "#94a3b8",
        bg: "rgba(148, 163, 184, 0.14)",
        isGraded: false,
        kind: "submitted",
      };
    }
    if (sub.workflow_state === "graded" || sub.score != null) {
      const qualifiers = [
        sub.missing ? tr.assignments.statusMissing : "",
        sub.late ? tr.assignments.statusLate : "",
      ].filter(Boolean);
      return {
        label: [tr.assignments.statusGraded, ...qualifiers].join(" · "),
        color: sub.missing ? "#f87171" : sub.late ? "#fbbf24" : "#60a5fa",
        bg: "rgba(59, 130, 246, 0.14)",
        isGraded: true,
        kind: sub.missing ? "missing" : sub.late ? "late" : "graded",
      };
    }
    if (sub.missing) {
      return {
        label: tr.assignments.statusMissing,
        color: "#f87171",
        bg: "rgba(248, 113, 113, 0.14)",
        isGraded: false,
        kind: "missing",
      };
    }
    if (sub.late) {
      return {
        label: tr.assignments.statusSubmittedLate,
        color: "#fbbf24",
        bg: "rgba(251, 191, 36, 0.14)",
        isGraded: false,
        kind: "late",
      };
    }
    if (sub.workflow_state === "submitted") {
      return {
        label: tr.assignments.statusSubmitted,
        color: "#4ade80",
        bg: "rgba(74, 222, 128, 0.14)",
        isGraded: false,
        kind: "submitted",
      };
    }
    if (sub.workflow_state === "unsubmitted") {
      return {
        label: tr.assignments.statusNotSubmitted,
        color: "#94a3b8",
        bg: "rgba(148, 163, 184, 0.14)",
        isGraded: false,
        kind: "submitted",
      };
    }
    const readable = (sub.workflow_state || "Unknown")
      .replace(/[_-]+/g, " ")
      .replace(/\b\w/g, (c) => c.toUpperCase());
    const rawState = readable.toLowerCase();
    return {
      label: readable,
      color: "#94a3b8",
      bg: "rgba(148, 163, 184, 0.14)",
      isGraded: false,
      kind: rawState.includes("missing")
        ? "missing"
        : rawState.includes("late")
          ? "late"
          : rawState.includes("submitted")
            ? "submitted"
            : "other",
    };
  }

  type StatusIconComponent = typeof CheckCircleLinear;

  function statusIcon(
    status: ReturnType<typeof submissionMeta>,
  ): StatusIconComponent {
    if (status.kind === "missing") return DangerSquareLinear;
    if (status.kind === "late") return ClockCircleLinear;
    if (status.isGraded) return CheckCircleLinear;
    if (status.kind === "submitted") return DocumentLinear;
    return CalendarLinear;
  }

  function formatNumber(value: number): string {
    return Number.isInteger(value)
      ? String(value)
      : value.toFixed(1).replace(/\.0$/, "");
  }

  function formatPoints(points: number | null | undefined): string {
    if (points == null) return "";
    return interpolate(
      points === 1 ? tr.assignments.pointValue : tr.assignments.pointsValue,
      { value: formatNumber(points) },
    );
  }

  function scoreInfo(a: Assignment): {
    text: string;
    percent: number | null;
    barWidth: number;
  } | null {
    const score = a.submission?.score;
    if (score == null) return null;
    const possible = a.points_possible;
    if (possible != null && possible > 0) {
      const pct = Math.round((score / possible) * 100);
      return {
        text: `${formatNumber(score)} / ${formatNumber(possible)}`,
        percent: pct,
        barWidth: Math.max(0, Math.min(100, pct)),
      };
    }
    return {
      text: interpolate(tr.assignments.scorePoints, {
        score: formatNumber(score),
      }),
      percent: null,
      barWidth: 0,
    };
  }

  function formatSubmissionTypes(types: string[] | null | undefined): string {
    if (!types || types.length === 0) return "";
    const labels = tr.assignments.submissionTypes as Record<string, string>;
    return types
      .map(
        (t) =>
          labels[t] ??
          t.replace(/[_-]+/g, " ").replace(/\b\w/g, (c) => c.toUpperCase()),
      )
      .join(", ");
  }

  function formatExtensions(exts: string[] | null | undefined): string {
    if (!exts || exts.length === 0) return "";
    return exts
      .map((ext) => (ext.startsWith(".") ? ext : `.${ext}`))
      .join(", ");
  }

  function plainText(html: string | null | undefined): string {
    if (!html) return "";
    const doc = new DOMParser().parseFromString(html, "text/html");
    return (doc.body.textContent ?? "").replace(/\s+/g, " ").trim();
  }

  async function openDetail(clicked: Assignment) {
    if (!course) return;
    isDetailOpen = true;
    openAssignment = clicked;
    loadingDetail = true;
    try {
      const data = await AssignmentsService.GetAssignmentByID(
        course.id,
        clicked.id,
      );
      if (data) {
        openAssignment = {
          ...data,
          submission: data.submission ?? clicked.submission,
        };
      } else {
        toast.error(tr.assignments.detailsLoadFailed);
      }
    } catch (err) {
      toast.error(formatError(err, tr.assignments.detailsLoadError));
    } finally {
      loadingDetail = false;
    }
  }

  function closeDetail() {
    isDetailOpen = false;
    openAssignment = null;
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape" && isDetailOpen) {
      closeDetail();
    }
  }

  let totalPages = $derived(
    Math.max(1, Math.ceil((assignments?.length ?? 0) / pageSize)),
  );

  let paginatedCards = $derived.by(() => {
    const safePage = Math.min(currentPage, totalPages);
    const start = (safePage - 1) * pageSize;
    return assignmentCards.slice(start, start + pageSize);
  });

  let assignmentCards = $derived(
    (assignments ?? []).map((assignment) => {
      const status = submissionMeta(assignment);
      return {
        assignment,
        status,
        statusIcon: statusIcon(status),
        due: formatDate(assignment.due_at),
        points: formatPoints(assignment.points_possible),
      };
    }),
  );

  let detailSummary = $derived.by(() => {
    if (!openAssignment) return null;
    const status = submissionMeta(openAssignment);
    return {
      assignment: openAssignment,
      status,
      statusIcon: statusIcon(status),
      score: scoreInfo(openAssignment),
      due: formatDate(openAssignment.due_at),
      submittedAt: openAssignment.submission?.submitted_at
        ? formatDate(openAssignment.submission.submitted_at, "")
        : "",
      points: formatPoints(openAssignment.points_possible),
      submissionTypes: formatSubmissionTypes(openAssignment.submission_types),
      extensions: formatExtensions(openAssignment.allowed_extensions),
      description: plainText(openAssignment.description),
    };
  });
</script>

<svelte:window onkeydown={handleKeydown} />

<section class="assignments-panel">
  {#if loading && assignments === null}
    <div
      class="list"
      aria-busy="true"
      role="status"
      aria-label={tr.assignments.loading}
    >
      {#each [0, 1, 2, 3, 4] as idx (idx)}
        <div class="card-skeleton" aria-hidden="true">
          <div class="skeleton-left">
            <Skeleton class="h-3 w-[56%]" />
            <Skeleton class="h-2.5 w-[32%]" />
          </div>
          <Skeleton class="h-5 w-19.5 rounded-full" />
        </div>
      {/each}
    </div>
  {:else if loadFailed && assignments === null}
    <div class="state-message">
      <button class="retry-btn" onclick={load} disabled={loading}>
        {tr.assignments.tryAgain}
      </button>
    </div>
  {:else}
    {#if assignments && assignments.length === 0}
      <div class="state-message">
        <p>{tr.assignments.noAssignments}</p>
      </div>
    {:else if assignments}
      <ul class="list" aria-busy={refreshing}>
        {#each paginatedCards as card (card.assignment.id)}
          <li class="assignment-row">
            <button class="card" onclick={() => openDetail(card.assignment)}>
              <span
                class="status-icon"
                role="img"
                style="color: {card.status.color}"
                title={card.status.label}
                aria-label={card.status.label}
              >
                <card.statusIcon size={18} />
              </span>
              <div class="card-main">
                <h2 class="card-name">{card.assignment.name}</h2>
                <div class="card-meta">
                  <span class="meta-item">{interpolate(tr.assignments.dueOn, { date: card.due })}</span>
                </div>
              </div>
              <div class="card-right">
                {#if card.assignment.submission?.score != null}
                  <span class="score-inline" aria-label={tr.assignments.score}>
                    {formatNumber(card.assignment.submission.score)} / {formatNumber(
                      card.assignment.points_possible ?? 0,
                    )}
                  </span>
                {:else if card.points}
                  <span class="points-inline">{card.points}</span>
                {/if}
              </div>
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  {/if}

  {#if isDetailOpen && detailSummary}
    <div class="detail-backdrop" onclick={closeDetail} aria-hidden="true"></div>
    <div
      class="detail-panel"
      role="dialog"
      aria-modal="true"
      aria-labelledby="detail-title"
    >
      <header class="detail-header">
        <div class="detail-heading">
          <div class="detail-status">
            <span
              class="detail-status-icon"
              role="img"
              style="color: {detailSummary.status.color}"
              title={detailSummary.status.label}
              aria-label={detailSummary.status.label}
            >
              <detailSummary.statusIcon size={18}></detailSummary.statusIcon>
            </span>

            <span
              class="detail-status-label"
              style="color: {detailSummary.status.color}"
            >
              {detailSummary.status.label}
            </span>
          </div>

          <h2 id="detail-title" class="detail-title">
            {detailSummary.assignment.name}
          </h2>
        </div>
        <button
          class="close-btn"
          onclick={closeDetail}
          aria-label={tr.assignments.closeDetails}
        >
          ✕
        </button>
      </header>

      <div class="detail-body">
        {#if detailSummary.score}
          <div class="score-card">
            <span class="score-label">{tr.assignments.yourScore}</span>
            <div class="score-value">{detailSummary.score.text}</div>
          </div>
        {/if}

        <dl class="summary-grid">
          <div class="summary-item">
            <dt>{tr.assignments.due}</dt>
            <dd>{detailSummary.due}</dd>
          </div>
          {#if detailSummary.points}
            <div class="summary-item">
              <dt>{tr.assignments.points}</dt>
              <dd>{detailSummary.points}</dd>
            </div>
          {/if}
          {#if detailSummary.submittedAt}
            <div class="summary-item">
              <dt>{tr.assignments.submitted}</dt>
              <dd>{detailSummary.submittedAt}</dd>
            </div>
          {/if}
          {#if detailSummary.submissionTypes}
            <div class="summary-item">
              <dt>{tr.assignments.submission}</dt>
              <dd>{detailSummary.submissionTypes}</dd>
            </div>
          {/if}
          {#if detailSummary.extensions}
            <div class="summary-item">
              <dt>{tr.assignments.acceptedFiles}</dt>
              <dd>{detailSummary.extensions}</dd>
            </div>
          {/if}
        </dl>

        <div class="description-section">
          <h3 class="section-label">{tr.assignments.summary}</h3>
          {#if loadingDetail && !detailSummary.description}
            <div
              class="flex flex-col gap-2 py-1"
              aria-busy="true"
              role="status"
              aria-label={tr.assignments.loadingDescription}
            >
              <Skeleton class="h-3 w-full" />
              <Skeleton class="h-3 w-[88%]" />
              <Skeleton class="h-3 w-[64%]" />
            </div>
          {:else if detailSummary.description}
            <p class="detail-description">{detailSummary.description}</p>
          {:else}
            <p class="detail-description muted">{tr.assignments.noDescription}</p>
          {/if}
        </div>
      </div>

      <footer class="detail-footer">
        <button
          class="detail-link-btn"
          type="button"
          onclick={() => openExternalURL(detailSummary.assignment.html_url)}
        >
          <SquareTopDownLinear size={15} />
          {tr.assignments.openInCanvas}
        </button>
      </footer>
    </div>
  {/if}

  {#if assignments && assignments.length > 0}
    <footer class="list-footer">
      <div class="footer-actions">
        {#if assignments.length > pageSize}
          <Pagination.Root
            count={assignments.length}
            perPage={pageSize}
            bind:page={currentPage}
            class="mx-0 w-auto justify-start"
          >
            {#snippet children({ pages, currentPage: activePage })}
              <Pagination.Content>
                <Pagination.Item>
                  <Pagination.PrevButton disabled={activePage === 1}>
                    <ArrowLeftLinear size={15} />
                  </Pagination.PrevButton>
                </Pagination.Item>
                {#each pages as page (page.key)}
                  {#if page.type === "ellipsis"}
                    <Pagination.Item>
                      <Pagination.Ellipsis />
                    </Pagination.Item>
                  {:else}
                    <Pagination.Item>
                      <Pagination.Link
                        {page}
                        isActive={activePage === page.value}
                      >
                        {page.value}
                      </Pagination.Link>
                    </Pagination.Item>
                  {/if}
                {/each}
                <Pagination.Item>
                  <Pagination.NextButton disabled={activePage === totalPages}>
                    <ArrowRightLinear size={15} />
                  </Pagination.NextButton>
                </Pagination.Item>
              </Pagination.Content>
            {/snippet}
          </Pagination.Root>
        {/if}

        <button
          class="export-btn"
          type="button"
          onclick={handleExport}
          disabled={exporting || loading || refreshing}
        >
          <FileRightLinear size={16} aria-hidden="true" />
          <span>{exporting ? tr.assignments.exporting : tr.assignments.exportXlsx}</span>
        </button>
      </div>
    </footer>
  {/if}
</section>

<style>
  .assignments-panel {
    display: flex;
    flex-direction: column;
    height: 100%;
    position: relative;
    color: var(--text);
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
    list-style: none;
    margin: 0;
    padding: 0.5rem 1.5rem 1.75rem;
    overflow: auto;
    flex: 1;
    background: transparent;
    scrollbar-width: none;
  }

  .list::-webkit-scrollbar {
    display: none;
  }

  .assignment-row {
    min-width: 0;
  }

  .card {
    position: relative;
    display: grid;
    grid-template-columns: 24px minmax(0, 1fr) auto;
    align-items: center;
    gap: 1rem;
    width: 100%;
    min-height: 4.75rem;
    padding: 0.75rem 0;
    text-align: left;
    background: transparent;
    border: 0;
    border-bottom: 1px solid var(--border);
    color: inherit;
    font: inherit;
    cursor: pointer;
  }

  .card:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 4px;
  }

  .card:hover {
    background: linear-gradient(
      90deg,
      rgba(255, 255, 255, 0.025),
      transparent 85%
    );
  }

  .status-icon,
  .detail-status-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 24px;
    min-height: 24px;
    flex-shrink: 0;
  }

  .card-main {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    min-width: 0;
    flex: 1;
  }

  .card-name {
    margin: 0;
    font-size: 1rem;
    font-weight: 620;
    line-height: 1.35;
    color: var(--text);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .card-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.375rem;
    font-size: 0.8rem;
    color: var(--text-muted);
  }

  .meta-item {
    white-space: nowrap;
  }

  .card-right {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    min-width: 7rem;
    flex-shrink: 0;
  }

  .score-inline,
  .points-inline {
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .score-inline {
    font-size: 0.9rem;
    font-weight: 700;
    color: var(--text);
  }

  .points-inline {
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .card-skeleton {
    display: grid;
    grid-template-columns: minmax(0, 1fr) auto;
    align-items: center;
    gap: 1rem;
    min-height: 4.75rem;
    padding: 0.75rem 0;
    border-bottom: 1px solid var(--border);
  }

  .skeleton-left {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    flex: 1;
  }

  .list-footer {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.375rem;
    min-height: 52px;
    padding: 0.625rem 1.5rem;
    border-top: 1px solid var(--border);
  }

  .footer-actions {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    width: 100%;
  }

  .export-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.4rem;
    margin-left: auto;
    min-height: 36px;
    padding: 0.4rem 0.75rem;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text-muted);
    font: inherit;
    font-size: 0.78rem;
    cursor: pointer;
    white-space: nowrap;
  }

  .export-btn:hover:not(:disabled) {
    border-color: var(--text);
    color: var(--text);
  }

  .export-btn:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 3px;
  }

  .export-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .detail-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(2, 4, 8, 0.65);
    backdrop-filter: blur(2px);
    z-index: 60;
  }

  .detail-panel {
    position: fixed;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    z-index: 61;
    width: calc(100% - 2rem);
    max-width: 560px;
    max-height: 85vh;
    background: var(--panel);
    border: 1px solid var(--border);
    border-radius: 12px;
    box-shadow: 0 24px 60px rgba(0, 0, 0, 0.6);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .detail-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 1rem;
    padding: 1.1rem 1.25rem;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .detail-heading {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    min-width: 0;
  }

  .detail-status {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }

  .detail-status-label {
    font-size: 0.78rem;
    font-weight: 600;
    line-height: 1.2;
  }

  .detail-title {
    margin: 0;
    font-size: 1.075rem;
    font-weight: 600;
    line-height: 1.35;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .close-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 30px;
    height: 30px;
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text-muted);
    border-radius: var(--radius);
    font-size: 0.9rem;
    line-height: 1;
    cursor: pointer;
    padding: 0;
    flex-shrink: 0;
  }

  .close-btn:hover {
    border-color: var(--text);
    color: var(--text);
  }

  .close-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .detail-body {
    display: flex;
    flex-direction: column;
    gap: 1.1rem;
    padding: 1.25rem;
    overflow-y: auto;
    flex: 1;
  }

  .score-card {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    padding: 0 0 0.25rem;
  }

  .score-label {
    font-size: 0.72rem;
    font-weight: 500;
    color: var(--text-muted);
  }

  .score-value {
    font-size: 1.5rem;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
    letter-spacing: -0.02em;
    color: var(--text);
  }

  .summary-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 0.75rem;
    margin: 0;
  }

  .summary-item {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    padding: 0.25rem 0;
  }

  .summary-item dt {
    font-size: 0.7rem;
    font-weight: 500;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .summary-item dd {
    margin: 0;
    font-size: 0.85rem;
    font-weight: 500;
    color: var(--text);
    line-height: 1.35;
  }

  .description-section {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  .section-label {
    margin: 0;
    font-size: 0.72rem;
    font-weight: 600;
    color: var(--text-muted);
  }

  .detail-description {
    margin: 0;
    font-size: 0.875rem;
    line-height: 1.55;
    color: var(--text);
    opacity: 0.9;
    white-space: pre-wrap;
  }

  .detail-description.muted {
    color: var(--text-muted);
  }

  .detail-footer {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 0.75rem;
    padding: 0.875rem 1.25rem;
    border-top: 1px solid var(--border);
    background: var(--panel);
    flex-shrink: 0;
  }

  .detail-link-btn {
    display: inline-flex;
    align-items: center;
    gap: 0.45rem;
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text);
    border-radius: var(--radius);
    padding: 0.475rem 0.875rem;
    font-size: 0.85rem;
    font-weight: 500;
    text-decoration: none;
    cursor: pointer;
    transition: border-color 0.15s ease;
  }

  .detail-link-btn:hover {
    border-color: var(--accent);
  }

  @media (prefers-reduced-motion: reduce) {
    .card,
    .detail-link-btn {
      transition: none;
    }
  }

  @media (max-width: 640px) {
    .list {
      margin: 0;
      padding: 0.25rem 1rem 1.25rem;
    }

    .list-footer {
      padding-inline: 1rem;
    }

    .footer-actions {
      gap: 0.5rem;
    }

    .card {
      grid-template-columns: 24px minmax(0, 1fr);
      align-items: start;
      gap: 0.625rem;
    }

    .card-right {
      grid-column: 2;
      justify-content: flex-start;
      min-width: 0;
    }

    .summary-grid {
      grid-template-columns: 1fr;
    }

    .detail-panel {
      max-height: 90vh;
    }

    .detail-body {
      padding: 1rem;
    }
  }
</style>
