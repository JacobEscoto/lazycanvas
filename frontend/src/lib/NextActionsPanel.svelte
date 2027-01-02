<script lang="ts">
  import { CupHotLinear, SquareTopDownLinear } from "@icons-d2/svelte";
  import { Skeleton } from "$lib/components/ui/skeleton/index.js";
  import { openExternalURL } from "./url";
  import type { ActionItem } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import { getLocale, interpolate, translations } from "./i18n/index.svelte.ts";

  const tr = $derived(translations[getLocale()]);

  let {
    items,
    loading = false,
    refreshing = false,
    failed = false,
    onRetry,
  }: {
    items: ActionItem[] | null;
    loading?: boolean;
    refreshing?: boolean;
    failed?: boolean;
    onRetry?: () => void | Promise<void>;
  } = $props();

  // Done items are hidden by default; pending/missing come first.
  let showDone = $state(false);

  type StatusMeta = { color: string; bg: string; label: string };

  function statusMeta(status: string): StatusMeta {
    switch (status.trim().toLowerCase()) {
      case "missing":
        return {
          color: "#f87171",
          bg: "rgba(248, 113, 113, 0.14)",
          label: tr.nextActions.statusMissing,
        };
      case "submitted":
        return {
          color: "#60a5fa",
          bg: "rgba(96, 165, 250, 0.14)",
          label: tr.nextActions.statusSubmitted,
        };
      case "graded":
        return {
          color: "#4ade80",
          bg: "rgba(74, 222, 128, 0.14)",
          label: tr.nextActions.statusGraded,
        };
      case "pending":
      default:
        return {
          color: "#fbbf24",
          bg: "rgba(251, 191, 36, 0.14)",
          label: tr.nextActions.statusPending,
        };
    }
  }

  function isDone(item: ActionItem): boolean {
    const s = item.status.trim().toLowerCase();
    return s === "submitted" || s === "graded";
  }

  function parseDue(item: ActionItem): Date | null {
    if (!item.due_at) return null;
    const parsed = new Date(item.due_at);
    return Number.isNaN(parsed.getTime()) ? null : parsed;
  }

  function formatDue(item: ActionItem): string {
    const date = parseDue(item);
    if (!date) return tr.nextActions.noDueDate;
    return date.toLocaleString(getLocale(), {
      month: "short",
      day: "numeric",
      hour: "numeric",
      minute: "2-digit",
    });
  }

  function formatPoints(item: ActionItem): string | null {
    if (item.points_possible == null) return null;
    const value = item.points_possible;
    return interpolate(tr.nextActions.pointsValue, {
      value: Number.isInteger(value) ? value : value.toFixed(1),
    });
  }

  function itemKey(item: ActionItem, index: number): string {
    return `${item.id}-${item.assignment_id ?? 0}-${item.course_id}-${index}`;
  }

  const sorted = $derived.by<ActionItem[]>(() =>
    [...(items ?? [])].sort((a, b) => {
      if (b.score !== a.score) return b.score - a.score;
      const da = parseDue(a)?.getTime() ?? Number.POSITIVE_INFINITY;
      const db = parseDue(b)?.getTime() ?? Number.POSITIVE_INFINITY;
      return da - db;
    }),
  );

  const visible = $derived(
    showDone ? sorted : sorted.filter((item) => !isDone(item)),
  );

  const maxScore = $derived(
    sorted.reduce((max, item) => Math.max(max, item.score), 0),
  );

  function scorePercent(item: ActionItem): number {
    if (maxScore <= 0) return 0;
    return Math.min(100, Math.max(0, (item.score / maxScore) * 100));
  }

  interface NextActionRow {
    key: string;
    title: string;
    htmlUrl?: string;
    courseLabel: string;
    scoreLabel: string;
    meta: StatusMeta;
    dueLabel: string;
    pointsLabel: string | null;
    percent: number;
  }

  const rows = $derived.by<NextActionRow[]>(() =>
    visible.map((item, idx) => ({
      key: itemKey(item, idx),
      title: item.title,
      htmlUrl: item.html_url,
      courseLabel: item.course_name?.trim() || tr.nextActions.noCourse,
      scoreLabel: interpolate(tr.nextActions.priority, { score: item.score.toFixed(1) }),
      meta: statusMeta(item.status),
      dueLabel: formatDue(item),
      pointsLabel: formatPoints(item),
      percent: scorePercent(item),
    })),
  );
</script>

<section
  class="next-actions"
  aria-label={tr.nextActions.title}
  aria-busy={loading || refreshing}
>
  <header class="next-actions-header">
    {#if items !== null && !loading}
      <span class="next-actions-count">{visible.length}</span>
    {:else}
      <span></span>
    {/if}
    <Tooltip.Root>
      <Tooltip.Trigger>
        {#snippet child({ props: tooltipProps })}
          <button
            {...tooltipProps}
            type="button"
            class={["toggle-btn", { active: showDone }]}
            aria-pressed={showDone}
            onclick={() => (showDone = !showDone)}
          >
            {tr.nextActions.showDone}
          </button>
        {/snippet}
      </Tooltip.Trigger>
      <Tooltip.Content side="bottom">{tr.nextActions.showDoneTooltip}</Tooltip.Content>
    </Tooltip.Root>
  </header>

  {#if loading && items === null}
    <div class="next-actions-skeleton" aria-hidden="true">
      {#each Array.from({ length: 3 }, (_, i) => i) as idx (idx)}
        <Skeleton class="h-9 w-full" />
      {/each}
    </div>
  {:else if failed && items === null}
    <div class="next-actions-state">
      <button
        type="button"
        class="retry-btn"
        onclick={() => onRetry?.()}
        disabled={loading}
      >
        {tr.nextActions.tryAgain}
      </button>
    </div>
  {:else if rows.length === 0}
    <div class="empty">
      <div class="empty-icon" aria-hidden="true">
        <CupHotLinear size={44} />
      </div>
      <p class="empty-title">
        {showDone ? tr.nextActions.emptyDoneTitle : tr.nextActions.emptyTitle}
      </p>
      <p class="empty-subtitle">
        {showDone
          ? tr.nextActions.emptyDoneSubtitle
          : tr.nextActions.emptySubtitle}
      </p>
    </div>
  {:else}
    <ul class="next-actions-list">
      {#each rows as row (row.key)}
        <li
          class="next-action-row"
          style="--status-color: {row.meta.color}; --status-bg: {row.meta.bg}"
        >
          <Tooltip.Root>
            <Tooltip.Trigger>
              {#snippet child({ props: tooltipProps })}
                <span
                  {...tooltipProps}
                  class="score-track"
                  role="img"
                  aria-label={row.scoreLabel}
                >
                  <span class="score-fill" style="width: {row.percent}%"></span>
                </span>
              {/snippet}
            </Tooltip.Trigger>
            <Tooltip.Content side="right">{row.scoreLabel}</Tooltip.Content>
          </Tooltip.Root>
          <div class="next-action-main">
            {#if row.htmlUrl}
              <Tooltip.Root>
                <Tooltip.Trigger>
                  {#snippet child({ props: tooltipProps })}
                    <button
                      {...tooltipProps}
                      type="button"
                      class="next-action-title is-link"
                      onclick={() => openExternalURL(row.htmlUrl!)}
                    >
                      <span class="next-action-title-text">{row.title}</span>
                      <SquareTopDownLinear size={12} class="next-action-external" />
                    </button>
                  {/snippet}
                </Tooltip.Trigger>
                <Tooltip.Content side="right">{row.title}</Tooltip.Content>
              </Tooltip.Root>
            {:else}
              <Tooltip.Root>
                <Tooltip.Trigger>
                  {#snippet child({ props: tooltipProps })}
                    <span {...tooltipProps} class="next-action-title">
                      <span class="next-action-title-text">{row.title}</span>
                    </span>
                  {/snippet}
                </Tooltip.Trigger>
                <Tooltip.Content side="right">{row.title}</Tooltip.Content>
              </Tooltip.Root>
            {/if}
            <div class="next-action-meta">
              <span class="next-action-course">{row.courseLabel}</span>
              <span aria-hidden="true">·</span>
              <span>{row.dueLabel}</span>
              {#if row.pointsLabel}
                <span aria-hidden="true">·</span>
                <span>{row.pointsLabel}</span>
              {/if}
            </div>
          </div>
          <span class="status-badge">{row.meta.label}</span>
        </li>
      {/each}
    </ul>
  {/if}
</section>

<style>
  .next-actions {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    background: var(--panel);
    padding: 0.75rem 1rem;
  }

  .next-actions-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    margin-bottom: 0.625rem;
    flex-shrink: 0;
  }

  .next-actions-count {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 22px;
    height: 22px;
    padding: 0 0.4rem;
    border: 1px solid var(--border);
    border-radius: 999px;
    background: #141a26;
    color: var(--text-muted);
    font-size: 0.72rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
  }

  .toggle-btn {
    padding: 0.3125rem 0.75rem;
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text-muted);
    border-radius: 999px;
    font-size: 0.78rem;
    font-weight: 500;
    cursor: pointer;
    transition:
      border-color 0.15s ease,
      color 0.15s ease,
      background-color 0.15s ease;
  }

  .toggle-btn:hover {
    border-color: #3a4659;
    color: var(--text);
  }

  .toggle-btn.active {
    border-color: var(--accent);
    color: var(--text);
    background: rgba(227, 36, 52, 0.14);
  }

  .toggle-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .next-actions-skeleton {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .next-actions-list {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
    list-style: none;
    margin: 0;
    padding: 0;
    flex: 1;
    min-height: 0;
    overflow-y: auto;
  }

  .next-action-row {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.5rem 0.75rem;
    border: 1px solid var(--border);
    border-left: 3px solid var(--status-color);
    border-radius: 8px;
    background: var(--panel);
    min-width: 0;
  }

  .score-track {
    flex: 0 0 20px;
    height: 4px;
    border-radius: 999px;
    background: var(--border);
    overflow: hidden;
  }

  .score-fill {
    display: block;
    height: 100%;
    border-radius: inherit;
    background: var(--status-color);
  }

  .next-action-main {
    display: flex;
    flex-direction: column;
    gap: 0.1rem;
    min-width: 0;
    flex: 1;
  }

  .next-action-title {
    display: inline-flex;
    align-items: center;
    gap: 0.3rem;
    max-width: 100%;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--text);
    font-size: 0.85rem;
    font-weight: 600;
    line-height: 1.3;
    text-align: left;
    min-width: 0;
  }

  .next-action-title.is-link {
    cursor: pointer;
  }

  .next-action-title.is-link:hover .next-action-title-text {
    text-decoration: underline;
    text-underline-offset: 2px;
  }

  .next-action-title:focus-visible {
    outline: 2px solid var(--status-color);
    outline-offset: 2px;
    border-radius: 4px;
  }

  .next-action-title-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    min-width: 0;
  }

  .next-action-title :global(.next-action-external) {
    flex-shrink: 0;
    color: var(--text-muted);
  }

  .next-action-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.375rem;
    font-size: 0.75rem;
    color: var(--text-muted);
  }

  .next-action-course {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    max-width: 110px;
  }

  .status-badge {
    flex-shrink: 0;
    padding: 0.15rem 0.5rem;
    border-radius: 999px;
    background: var(--status-bg);
    color: var(--status-color);
    font-size: 0.7rem;
    font-weight: 600;
    line-height: 1.2;
    white-space: nowrap;
  }

  .empty {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 0;
    gap: 0.5rem;
    padding: 2rem 1.25rem;
    text-align: center;
  }

  .empty-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 68px;
    height: 68px;
    color: var(--text-muted);
    opacity: 0.45;
  }

  .empty-title {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--text);
  }

  .empty-subtitle {
    margin: 0;
    font-size: 0.82rem;
    line-height: 1.45;
    color: var(--text-muted);
  }

  .next-actions-state {
    display: flex;
    padding: 0.5rem 0;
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

  @media (prefers-reduced-motion: reduce) {
    .toggle-btn {
      transition: none;
    }
  }

  @media (max-width: 640px) {
    .next-action-course {
      max-width: 160px;
    }
  }
</style>
