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
  let errorMsg = $state("");
  let currentPage = $state(1);
  const pageSize = 15;

  let isDetailOpen = $state(false);
  let openAssignment = $state<Assignment | null>(null);
  let loadingDetail = $state(false);
  let detailError = $state("");
  let exporting = $state(false);
  let exportError = $state("");
  let exportMessage = $state("");

  async function load() {
    if (!course) return;
    currentPage = 1;
    loading = true;
    errorMsg = "";
    try {
      const data = await AssignmentsService.GetAssignments(course.id);
      assignments = (data ?? []).filter((a): a is Assignment => a !== null);
    } catch (err) {
      errorMsg = formatError(err, "Failed to load assignments");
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
    errorMsg = "";
    try {
      const data = await AssignmentsService.RefreshAssignments(course.id);
      assignments = (data ?? []).filter(
        (item): item is Assignment => item !== null,
      );
      currentPage = Math.min(
        currentPage,
        Math.max(1, Math.ceil(assignments.length / pageSize)),
      );
    } catch (err) {
      errorMsg = formatError(err, "Failed to refresh assignments");
      if (assignments?.length) toast.error("Failed to refresh assignments");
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
    exportError = "";
    exportMessage = "";
    try {
      const outputPath = await ExportService.SelectGradesSavePath(
        exportFilename(course),
      );
      if (!outputPath) return;

      const result = await ExportService.ExportCourseGrades(
        course.id,
        outputPath,
      );
      if (!result) throw new Error("The export did not return a result.");
      toast.success(`Gradebook saved to ${result.output_path || outputPath}`);
    } catch (err) {
      toast.error(formatError(err, "Failed to export grades"));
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
    fallback = "No due date",
  ): string {
    if (!ts) return fallback;
    try {
      return new Date(ts).toLocaleString(undefined, {
        dateStyle: "medium",
        timeStyle: "short",
      });
    } catch {
      return fallback;
    }
  }

  function submissionMeta(a: Assignment): {
    label: string;
    color: string;
    bg: string;
    isGraded: boolean;
  } {
    const sub = a.submission;
    if (!sub) {
      return {
        label: "Not submitted",
        color: "#94a3b8",
        bg: "rgba(148, 163, 184, 0.14)",
        isGraded: false,
      };
    }
    if (sub.workflow_state === "graded" || sub.score != null) {
      const qualifiers = [
        sub.missing ? "Missing" : "",
        sub.late ? "Late" : "",
      ].filter(Boolean);
      return {
        label: ["Graded", ...qualifiers].join(" · "),
        color: sub.missing ? "#f87171" : sub.late ? "#fbbf24" : "#60a5fa",
        bg: "rgba(59, 130, 246, 0.14)",
        isGraded: true,
      };
    }
    if (sub.missing) {
      return {
        label: "Missing",
        color: "#f87171",
        bg: "rgba(248, 113, 113, 0.14)",
        isGraded: false,
      };
    }
    if (sub.late) {
      return {
        label: "Submitted late",
        color: "#fbbf24",
        bg: "rgba(251, 191, 36, 0.14)",
        isGraded: false,
      };
    }
    if (sub.workflow_state === "submitted") {
      return {
        label: "Submitted",
        color: "#4ade80",
        bg: "rgba(74, 222, 128, 0.14)",
        isGraded: false,
      };
    }
    if (sub.workflow_state === "unsubmitted") {
      return {
        label: "Not submitted",
        color: "#94a3b8",
        bg: "rgba(148, 163, 184, 0.14)",
        isGraded: false,
      };
    }
    const readable = (sub.workflow_state || "Unknown")
      .replace(/[_-]+/g, " ")
      .replace(/\b\w/g, (c) => c.toUpperCase());
    return {
      label: readable,
      color: "#94a3b8",
      bg: "rgba(148, 163, 184, 0.14)",
      isGraded: false,
    };
  }

  type StatusIconComponent = typeof CheckCircleLinear;

  function statusIcon(
    status: ReturnType<typeof submissionMeta>,
  ): StatusIconComponent {
    const label = status.label.toLowerCase();
    if (label.includes("missing")) return DangerSquareLinear;
    if (label.includes("late")) return ClockCircleLinear;
    if (status.isGraded) return CheckCircleLinear;
    if (label.includes("submitted")) return DocumentLinear;
    return CalendarLinear;
  }

  function formatNumber(value: number): string {
    return Number.isInteger(value)
      ? String(value)
      : value.toFixed(1).replace(/\.0$/, "");
  }

  function formatPoints(points: number | null | undefined): string {
    if (points == null) return "";
    return `${formatNumber(points)} ${points === 1 ? "pt" : "pts"}`;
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
      text: `${formatNumber(score)} pts`,
      percent: null,
      barWidth: 0,
    };
  }

  function formatSubmissionTypes(types: string[] | null | undefined): string {
    if (!types || types.length === 0) return "";
    const labels: Record<string, string> = {
      online_upload: "File upload",
      online_text_entry: "Text entry",
      online_url: "Website link",
      online_quiz: "Online quiz",
      discussion_topic: "Discussion",
      external_tool: "External tool",
      media_recording: "Media recording",
      on_paper: "On paper",
      none: "No submission",
      not_graded: "Not graded",
    };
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
    detailError = "";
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
        detailError = "Could not load full assignment details.";
      }
    } catch (err) {
      detailError = err instanceof Error ? err.message : String(err);
    } finally {
      loadingDetail = false;
    }
  }

  function closeDetail() {
    isDetailOpen = false;
    openAssignment = null;
    detailError = "";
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

  function goToPage(page: number) {
    currentPage = Math.min(totalPages, Math.max(1, page));
  }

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
      aria-label="Loading assignments"
    >
      {#each [0, 1, 2, 3, 4] as idx (idx)}
        <div class="card-skeleton" aria-hidden="true">
          <div class="skeleton-left">
            <div class="skeleton-line"></div>
            <div class="skeleton-line short"></div>
          </div>
          <div class="skeleton-pill"></div>
        </div>
      {/each}
    </div>
  {:else}
    {#if errorMsg}
      <div class="refresh-error" role="alert">
        <p>{errorMsg}</p>
        <button
          class="retry-btn"
          onclick={assignments === null ? load : handleRefresh}
          disabled={loading || refreshing}
        >
          Try again
        </button>
      </div>
    {/if}

    {#if assignments && assignments.length === 0}
      <div class="state-message">
        <p>No assignments found for this course.</p>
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
                  <span class="meta-item">Due: {card.due}</span>
                </div>
              </div>
              <div class="card-right">
                {#if card.assignment.submission?.score != null}
                  <span class="score-inline" aria-label="Score">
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
          aria-label="Close details"
        >
          ✕
        </button>
      </header>

      <div class="detail-body">
        {#if detailSummary.score}
          <div class="score-card">
            <span class="score-label">Your score</span>
            <div class="score-value">{detailSummary.score.text}</div>
          </div>
        {/if}

        <dl class="summary-grid">
          <div class="summary-item">
            <dt>Due</dt>
            <dd>{detailSummary.due}</dd>
          </div>
          {#if detailSummary.points}
            <div class="summary-item">
              <dt>Points</dt>
              <dd>{detailSummary.points}</dd>
            </div>
          {/if}
          {#if detailSummary.submittedAt}
            <div class="summary-item">
              <dt>Submitted</dt>
              <dd>{detailSummary.submittedAt}</dd>
            </div>
          {/if}
          {#if detailSummary.submissionTypes}
            <div class="summary-item">
              <dt>Submission</dt>
              <dd>{detailSummary.submissionTypes}</dd>
            </div>
          {/if}
          {#if detailSummary.extensions}
            <div class="summary-item">
              <dt>Accepted files</dt>
              <dd>{detailSummary.extensions}</dd>
            </div>
          {/if}
        </dl>

        {#if detailError}
          <p class="detail-note error">{detailError}</p>
        {/if}

        <div class="description-section">
          <h3 class="section-label">Summary</h3>
          {#if loadingDetail && !detailSummary.description}
            <p class="detail-description muted">Loading description…</p>
          {:else if detailSummary.description}
            <p class="detail-description">{detailSummary.description}</p>
          {:else}
            <p class="detail-description muted">No description available.</p>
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
          Open in Canvas
        </button>
      </footer>
    </div>
  {/if}

  {#if assignments && assignments.length > 0}
    <footer class="list-footer">
      {#if exportError}
        <p class="export-feedback error" role="alert">{exportError}</p>
      {:else if exportMessage}
        <p class="export-feedback" role="status">{exportMessage}</p>
      {/if}

      <div class="footer-actions">
        {#if assignments.length > pageSize}
          <nav class="pagination" aria-label="Assignment pagination">
            <button
              class="page-btn"
              onclick={() => goToPage(currentPage - 1)}
              disabled={currentPage === 1}
              aria-label="Previous page"
              title="Previous page"
            >
              <ArrowLeftLinear size={15} />
            </button>
            <span class="page-status" aria-live="polite">
              {currentPage} / {totalPages}
            </span>
            <button
              class="page-btn"
              onclick={() => goToPage(currentPage + 1)}
              disabled={currentPage === totalPages}
              aria-label="Next page"
              title="Next page"
            >
              <ArrowRightLinear size={15} />
            </button>
          </nav>
        {/if}

        <button
          class="export-btn"
          type="button"
          onclick={handleExport}
          disabled={exporting || loading || refreshing}
        >
          <FileRightLinear size={16} aria-hidden="true" />
          <span>{exporting ? "Exporting…" : "Export XLSX"}</span>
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
    margin: 0.5rem 1.5rem;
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

  .skeleton-line {
    width: 56%;
    height: 12px;
    border-radius: 4px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-line.short {
    width: 32%;
    height: 10px;
  }

  .skeleton-pill {
    width: 78px;
    height: 20px;
    border-radius: 999px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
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
    justify-content: center;
    flex-wrap: wrap;
    gap: 0.75rem;
    width: 100%;
  }

  .pagination {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.625rem;
    min-height: 36px;
  }

  .export-feedback {
    max-width: 100%;
    margin: 0;
    color: var(--success);
    font-size: 0.78rem;
    line-height: 1.4;
    overflow-wrap: anywhere;
    text-align: center;
  }

  .export-feedback.error {
    color: var(--error);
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

  .page-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 32px;
    height: 32px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text-muted);
    cursor: pointer;
  }

  .page-btn:hover:not(:disabled) {
    border-color: var(--text);
    color: var(--text);
  }

  .page-btn:disabled {
    opacity: 0.35;
    cursor: default;
  }

  .page-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .page-status {
    min-width: 3.5rem;
    text-align: center;
    font-size: 0.78rem;
    font-variant-numeric: tabular-nums;
    color: var(--text-muted);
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
    background: #0f131b;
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

  .detail-note.error {
    margin: 0;
    font-size: 0.825rem;
    color: var(--error);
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

    .skeleton-line,
    .skeleton-pill {
      animation: none;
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
