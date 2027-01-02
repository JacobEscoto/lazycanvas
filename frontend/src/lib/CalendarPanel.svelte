<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import {
    AltArrowDownLinear,
    ArrowLeftLinear,
    ArrowRightLinear,
    CalendarLinear,
    ClockCircleLinear,
    Columns2Linear,
    Dialog2Linear,
    DocumentLinear,
    SquareTopDownLinear,
  } from "@icons-d2/svelte";
  import RefreshButton from "./RefreshButton.svelte";
  import NextActionsPanel from "./NextActionsPanel.svelte";
  import { openExternalURL } from "./url";
  import { formatError } from "./errors";
  import { toast } from "./toast.svelte.ts";
  import { CalendarService } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type {
    ActionItem,
    CalendarEvent,
  } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";
  import { Skeleton } from "$lib/components/ui/skeleton/index.js";
  import * as DropdownMenu from "$lib/components/ui/dropdown-menu/index.js";
  import * as Tooltip from "$lib/components/ui/tooltip/index.js";
  import {
    getLocale,
    interpolate,
    translations,
  } from "./i18n/index.svelte.ts";

  const tr = $derived(translations[getLocale()]);

  type ViewMode = "day" | "week" | "month";

  type IconComponent = typeof CalendarLinear;

  interface EnrichedEvent {
    event: CalendarEvent;
    key: string;
    date: Date | null;
    dayKey: string | null;
    timeLabel: string;
    dateTimeLabel: string;
    relativeLabel: string;
    messageText: string;
    meta: {
      color: string;
      bg: string;
      label: string;
      icon: IconComponent;
    };
  }

  interface CalendarCell {
    date: Date;
    dayKey: string;
    dayNumber: number;
    weekdayLabel: string;
    inCurrentMonth: boolean;
    isToday: boolean;
    events: EnrichedEvent[];
  }

  const MAX_CELL_EVENTS = 3;
  const viewOptions = $derived<{ value: ViewMode; label: string }[]>([
    { value: "day", label: tr.calendar.viewDay },
    { value: "week", label: tr.calendar.viewWeek },
    { value: "month", label: tr.calendar.viewMonth },
  ]);

  let events = $state<CalendarEvent[] | null>(null);
  let nextActions = $state<ActionItem[] | null>(null);
  let loadingNextActions = $state(true);
  let nextActionsFailed = $state(false);
  let loading = $state(true);
  let refreshing = $state(false);
  let loadFailed = $state(false);
  let viewMode = $state<ViewMode>("month");
  let sidebarOpen = $state(true);
  let nextActionsSeq = 0;
  let previousView = $state<ViewMode | null>(null);

  const initialToday = startOfDay(new Date());
  let currentMonth = $state(
    new Date(initialToday.getFullYear(), initialToday.getMonth(), 1),
  );
  let selectedDayKey = $state(toDayKey(initialToday));

  let activeEvent = $state<EnrichedEvent | null>(null);
  let detailDialog = $state<HTMLDialogElement | null>(null);

  function startOfDay(date: Date): Date {
    return new Date(date.getFullYear(), date.getMonth(), date.getDate());
  }

  function toDayKey(date: Date): string {
    const y = date.getFullYear();
    const m = String(date.getMonth() + 1).padStart(2, "0");
    const d = String(date.getDate()).padStart(2, "0");
    return `${y}-${m}-${d}`;
  }

  function parseDayKey(dayKey: string): Date {
    const [y, m, d] = dayKey.split("-").map(Number);
    return new Date(y, m - 1, d);
  }

  function parseEventDate(event: CalendarEvent): Date | null {
    const raw = event.due_at || event.timestamp;
    if (!raw) return null;
    const parsed = new Date(raw);
    return Number.isNaN(parsed.getTime()) ? null : parsed;
  }

  function formatTime(date: Date | null): string {
    if (!date) return tr.calendar.noTime;
    return date.toLocaleTimeString(getLocale(), {
      hour: "numeric",
      minute: "2-digit",
    });
  }

  function formatDateTime(date: Date | null): string {
    if (!date) return tr.calendar.noDueDate;
    return date.toLocaleString(getLocale(), {
      dateStyle: "medium",
      timeStyle: "short",
    });
  }

  function formatRelativeDay(date: Date | null, today: Date): string {
    if (!date) return "";
    const diffDays = Math.round(
      (startOfDay(date).getTime() - today.getTime()) / 86_400_000,
    );
    if (diffDays === 0) return tr.calendar.today;
    if (diffDays === 1) return tr.calendar.tomorrow;
    if (diffDays === -1) return tr.calendar.yesterday;
    if (diffDays < -1)
      return interpolate(tr.calendar.daysAgo, { count: Math.abs(diffDays) });
    if (diffDays <= 14)
      return interpolate(tr.calendar.inDays, { count: diffDays });
    return "";
  }

  function plainText(html: string | undefined): string {
    if (!html) return "";
    const doc = new DOMParser().parseFromString(html, "text/html");
    return (doc.body.textContent ?? "").replace(/\s+/g, " ").trim();
  }

  function cleanUrl(url: string): string {
    let clean = url;
    while (clean.endsWith(".") || clean.endsWith(",") || clean.endsWith(";")) {
      clean = clean.slice(0, -1);
    }
    return clean;
  }

  function escapeHtml(text: string): string {
    return text.replace(/[&<>"']/g, (c) => {
      switch (c) {
        case "&":
          return "&amp;";
        case "<":
          return "&lt;";
        case ">":
          return "&gt;";
        case '"':
          return "&quot;";
        case "'":
          return "&#39;";
        default:
          return c;
      }
    });
  }

  function linkifyText(text: string): string {
    if (!text) return "";
    return escapeHtml(text).replace(/https?:\/\/[^\s<>"')]+/gi, (url) => {
      const clean = cleanUrl(url);
      return `<a href="${clean}" class="message-link">${clean}</a>`;
    });
  }

  function handleMessageClick(event: MouseEvent) {
    const anchor = (event.target as HTMLElement | null)?.closest("a");
    if (!anchor) return;
    event.preventDefault();
    const href = anchor.getAttribute("href");
    if (href) openExternalURL(href);
  }

  function eventTypeMeta(type: string): EnrichedEvent["meta"] {
    switch (type.trim().toLowerCase()) {
      case "assignment":
      case "due":
      case "upcoming":
        return {
          color: "#fbbf24",
          bg: "rgba(251, 191, 36, 0.14)",
          label: tr.calendar.typeAssignment,
          icon: DocumentLinear,
        };
      case "quiz":
        return {
          color: "#c084fc",
          bg: "rgba(192, 132, 252, 0.14)",
          label: tr.calendar.typeQuiz,
          icon: ClockCircleLinear,
        };
      case "discussion":
      case "discussion_topic":
        return {
          color: "#4ade80",
          bg: "rgba(74, 222, 128, 0.14)",
          label: tr.calendar.typeDiscussion,
          icon: Dialog2Linear,
        };
      default: {
        const readable = type
          .trim()
          .replace(/[_-]+/g, " ")
          .replace(/\b\w/g, (c) => c.toUpperCase());
        return {
          color: "#60a5fa",
          bg: "rgba(96, 165, 250, 0.14)",
          label: readable || tr.calendar.typeEvent,
          icon: CalendarLinear,
        };
      }
    }
  }

  function eventKey(event: CalendarEvent): string {
    return `${event.type.trim().toLowerCase()}-${event.id}-${event.due_at || event.timestamp || ""}`;
  }

  function sortChronological(items: EnrichedEvent[]): EnrichedEvent[] {
    return [...items].sort((a, b) => {
      const ta = a.date?.getTime() ?? Number.POSITIVE_INFINITY;
      const tb = b.date?.getTime() ?? Number.POSITIVE_INFINITY;
      return ta - tb;
    });
  }

  async function load() {
    loading = true;
    loadFailed = false;
    try {
      const data = await CalendarService.GetUpcomingEvents(0);
      events = (data ?? []).filter((e): e is CalendarEvent => e !== null);
    } catch (err) {
      loadFailed = true;
      toast.error(formatError(err, tr.calendar.loadFailed));
    } finally {
      loading = false;
    }
  }

  async function loadNextActions() {
    const seq = ++nextActionsSeq;
    loadingNextActions = true;
    nextActionsFailed = false;
    try {
      const data = await CalendarService.GetNextActions(0);
      if (seq !== nextActionsSeq) return;
      nextActions = (data ?? []).filter((e): e is ActionItem => e !== null);
    } catch (err) {
      if (seq !== nextActionsSeq) return;
      nextActionsFailed = true;
      toast.error(formatError(err, tr.calendar.loadNextActionsFailed));
    } finally {
      if (seq === nextActionsSeq) {
        loadingNextActions = false;
      }
    }
  }

  async function handleRefresh() {
    refreshing = true;
    const seq = ++nextActionsSeq;
    const [eventsResult, nextActionsResult] = await Promise.allSettled([
      CalendarService.RefreshUpcomingEvents(0),
      CalendarService.RefreshNextActions(0),
    ]);
    let ok = true;
    if (eventsResult.status === "fulfilled") {
      events = (eventsResult.value ?? []).filter(
        (e): e is CalendarEvent => e !== null,
      );
      loadFailed = false;
    } else {
      ok = false;
      toast.error(
        formatError(eventsResult.reason, tr.calendar.refreshFailed),
      );
    }
    if (nextActionsResult.status === "fulfilled") {
      if (seq === nextActionsSeq) {
        nextActions = (nextActionsResult.value ?? []).filter(
          (e): e is ActionItem => e !== null,
        );
        nextActionsFailed = false;
      }
    } else {
      ok = false;
      if (seq === nextActionsSeq) {
        nextActionsFailed = true;
      }
      toast.error(
        formatError(nextActionsResult.reason, tr.calendar.refreshNextActionsFailed),
      );
    }
    loadingNextActions = false;
    refreshing = false;
    if (ok) {
      toast.success(tr.calendar.refreshed);
    }
  }

  onMount(() => {
    load();
    loadNextActions();

    // Background polling refreshed the cache; reload via cached getters only.
    const off = Events.On("canvas:data-updated", (event: any) => {
      const raw = event?.data;
      const kind = Array.isArray(raw) ? raw[0] : raw;
      if (kind === "calendar") {
        void load();
      } else if (kind === "next_actions") {
        void loadNextActions();
      }
    });
    return () => {
      off?.();
    };
  });

  // Fallback light-dismiss for engines without HTMLDialogElement closedby support.
  $effect(() => {
    const dialog = detailDialog;
    if (!dialog || "closedBy" in HTMLDialogElement.prototype) return;

    const outside = (e: PointerEvent) => {
      const r = dialog.getBoundingClientRect();
      return (
        e.clientX < r.left ||
        e.clientX > r.right ||
        e.clientY < r.top ||
        e.clientY > r.bottom
      );
    };

    let pressedOutside = false;
    const onPointerDown = (e: PointerEvent) => {
      pressedOutside = outside(e);
    };
    const onPointerUp = (e: PointerEvent) => {
      if (pressedOutside && outside(e)) {
        dialog.close();
      }
      pressedOutside = false;
    };

    dialog.addEventListener("pointerdown", onPointerDown);
    dialog.addEventListener("pointerup", onPointerUp);
    return () => {
      dialog.removeEventListener("pointerdown", onPointerDown);
      dialog.removeEventListener("pointerup", onPointerUp);
    };
  });

  function openDetail(item: EnrichedEvent) {
    activeEvent = item;
    if (detailDialog && !detailDialog.open) {
      detailDialog.showModal();
    }
  }

  function closeDetail() {
    detailDialog?.close();
  }

  function handleDialogClose() {
    if (detailDialog) {
      detailDialog.returnValue = "";
    }
    activeEvent = null;
  }

  function syncMonthTo(date: Date) {
    currentMonth = new Date(date.getFullYear(), date.getMonth(), 1);
  }

  function prevPeriod() {
    if (viewMode === "month") {
      currentMonth = new Date(
        currentMonth.getFullYear(),
        currentMonth.getMonth() - 1,
        1,
      );
    } else {
      shiftSelected(viewMode === "week" ? -7 : -1);
    }
  }

  function nextPeriod() {
    if (viewMode === "month") {
      currentMonth = new Date(
        currentMonth.getFullYear(),
        currentMonth.getMonth() + 1,
        1,
      );
    } else {
      shiftSelected(viewMode === "week" ? 7 : 1);
    }
  }

  function shiftSelected(days: number) {
    const date = parseDayKey(selectedDayKey);
    date.setDate(date.getDate() + days);
    selectedDayKey = toDayKey(date);
    syncMonthTo(date);
  }

  function goToToday() {
    const now = startOfDay(new Date());
    syncMonthTo(now);
    selectedDayKey = toDayKey(now);
  }

  function selectDay(cell: CalendarCell) {
    if (viewMode !== "day") {
      previousView = viewMode;
    }
    selectedDayKey = cell.dayKey;
    syncMonthTo(cell.date);
    viewMode = "day";
  }

  function goBack() {
    if (!previousView) return;
    viewMode = previousView;
    previousView = null;
  }

  function handleEventClick(e: MouseEvent, item: EnrichedEvent) {
    e.stopPropagation();
    openDetail(item);
  }

  function setView(mode: string) {
    const next = mode as ViewMode;
    if (next !== "day") {
      previousView = null;
    }
    viewMode = next;
    if (next === "day" || next === "week") {
      syncMonthTo(parseDayKey(selectedDayKey));
    }
  }

  const weekdayLabels = $derived.by(() => {
    const base = new Date(2024, 0, 7); // Sunday
    return Array.from({ length: 7 }, (_, i) => {
      const d = new Date(
        base.getFullYear(),
        base.getMonth(),
        base.getDate() + i,
      );
      return d.toLocaleDateString(getLocale(), { weekday: "short" });
    });
  });

  const today = $derived(startOfDay(new Date()));
  const todayKey = $derived(toDayKey(today));

  const enrichedEvents = $derived.by<EnrichedEvent[]>(() => {
    return (events ?? []).map((event) => {
      const date = parseEventDate(event);
      return {
        event,
        key: eventKey(event),
        date,
        dayKey: date ? toDayKey(date) : null,
        timeLabel: formatTime(date),
        dateTimeLabel: formatDateTime(date),
        relativeLabel: formatRelativeDay(date, today),
        messageText: plainText(event.message),
        meta: eventTypeMeta(event.type),
      };
    });
  });

  const eventsByDay = $derived.by(() => {
    const map = new Map<string, EnrichedEvent[]>();
    for (const item of enrichedEvents) {
      const k = item.dayKey ?? "unscheduled";
      const list = map.get(k);
      if (list) {
        list.push(item);
      } else {
        map.set(k, [item]);
      }
    }
    return map;
  });

  function makeCell(date: Date, inCurrentMonth: boolean): CalendarCell {
    const dayKey = toDayKey(date);
    return {
      date,
      dayKey,
      dayNumber: date.getDate(),
      weekdayLabel: date.toLocaleDateString(getLocale(), { weekday: "short" }),
      inCurrentMonth,
      isToday: dayKey === todayKey,
      events: sortChronological(eventsByDay.get(dayKey) ?? []),
    };
  }

  const calendarCells = $derived.by<CalendarCell[]>(() => {
    const year = currentMonth.getFullYear();
    const month = currentMonth.getMonth();
    const firstOfMonth = new Date(year, month, 1);
    const startOffset = firstOfMonth.getDay();
    const gridStart = new Date(year, month, 1 - startOffset);

    const lastOfMonth = new Date(year, month + 1, 0);
    const totalNeeded = startOffset + lastOfMonth.getDate();
    const cellCount = totalNeeded > 35 ? 42 : 35;

    return Array.from({ length: cellCount }, (_, i) => {
      const d = new Date(
        gridStart.getFullYear(),
        gridStart.getMonth(),
        gridStart.getDate() + i,
      );
      return makeCell(d, d.getMonth() === month && d.getFullYear() === year);
    });
  });

  const weekStart = $derived.by(() => {
    const sel = parseDayKey(selectedDayKey);
    return new Date(
      sel.getFullYear(),
      sel.getMonth(),
      sel.getDate() - sel.getDay(),
    );
  });

  const weekCells = $derived.by<CalendarCell[]>(() =>
    Array.from({ length: 7 }, (_, i) => {
      const d = new Date(
        weekStart.getFullYear(),
        weekStart.getMonth(),
        weekStart.getDate() + i,
      );
      return makeCell(d, true);
    }),
  );

  const weekEnd = $derived(
    new Date(
      weekStart.getFullYear(),
      weekStart.getMonth(),
      weekStart.getDate() + 6,
    ),
  );

  const selectedDayDate = $derived(parseDayKey(selectedDayKey));
  const selectedDayEvents = $derived(
    sortChronological(eventsByDay.get(selectedDayKey) ?? []),
  );

  const monthTitle = $derived(
    currentMonth.toLocaleDateString(getLocale(), {
      month: "long",
      year: "numeric",
    }),
  );

  const weekTitle = $derived.by(() => {
    const sameMonth =
      weekStart.getMonth() === weekEnd.getMonth() &&
      weekStart.getFullYear() === weekEnd.getFullYear();
    const start = weekStart.toLocaleDateString(getLocale(), {
      month: "short",
      day: "numeric",
    });
    const end = weekEnd.toLocaleDateString(getLocale(), {
      month: "short",
      day: "numeric",
      year: "numeric",
    });
    return sameMonth
      ? interpolate(tr.calendar.weekRangeSameMonth, {
          month: weekStart.toLocaleDateString(getLocale(), { month: "long" }),
          start: weekStart.getDate(),
          end: weekEnd.getDate(),
          year: weekEnd.getFullYear(),
        })
      : `${start} – ${end}`;
  });

  const periodTitle = $derived.by(() => {
    if (viewMode === "month") return monthTitle;
    if (viewMode === "week") return weekTitle;
    return selectedDayDate.toLocaleDateString(getLocale(), {
      weekday: "long",
      month: "long",
      day: "numeric",
      year: "numeric",
    });
  });

  const viewLabel = $derived(
    viewOptions.find((o) => o.value === viewMode)?.label ?? tr.calendar.viewMonth,
  );

  const activeMessageHtml = $derived(
    activeEvent ? linkifyText(activeEvent.messageText) : "",
  );
</script>

<section class="calendar-panel">
  <header class="panel-header">
    <div class="header-left">
      {#if viewMode === "day" && previousView}
        <Tooltip.Root>
          <Tooltip.Trigger>
            {#snippet child({ props: tooltipProps })}
              <button
                {...tooltipProps}
                type="button"
                class="nav-btn back-btn"
                onclick={goBack}
                aria-label={previousView === "week" ? tr.calendar.backToWeek : tr.calendar.backToMonth}
              >
                <ArrowLeftLinear size={14} />
                <span>{previousView === "week" ? tr.calendar.viewWeek : tr.calendar.viewMonth}</span>
              </button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content side="bottom">{previousView === "week" ? tr.calendar.backToWeek : tr.calendar.backToMonth}</Tooltip.Content>
        </Tooltip.Root>
      {/if}
      <h1 class="period-title">{periodTitle}</h1>
      <div class="nav-group">
        <Tooltip.Root>
          <Tooltip.Trigger>
            {#snippet child({ props: tooltipProps })}
              <button
                {...tooltipProps}
                type="button"
                class="icon-btn"
                onclick={prevPeriod}
                aria-label={tr.calendar.previousPeriod}
              >
                <ArrowLeftLinear size={15} />
              </button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content side="bottom">{tr.calendar.previous}</Tooltip.Content>
        </Tooltip.Root>
        <Tooltip.Root>
          <Tooltip.Trigger>
            {#snippet child({ props: tooltipProps })}
              <button
                {...tooltipProps}
                type="button"
                class="icon-btn"
                onclick={nextPeriod}
                aria-label={tr.calendar.nextPeriod}
              >
                <ArrowRightLinear size={15} />
              </button>
            {/snippet}
          </Tooltip.Trigger>
          <Tooltip.Content side="bottom">{tr.calendar.next}</Tooltip.Content>
        </Tooltip.Root>
        <button type="button" class="nav-btn" onclick={goToToday}>
          {tr.calendar.today}
        </button>
      </div>
    </div>
    <div class="controls">
      <DropdownMenu.Root>
        <DropdownMenu.Trigger>
          {#snippet child({ props: menuProps })}
            <Tooltip.Root>
              <Tooltip.Trigger>
                {#snippet child({ props: tooltipProps })}
                  <button
                    {...tooltipProps}
                    {...menuProps}
                    type="button"
                    class="view-menu-btn"
                    aria-label={tr.calendar.calendarView}
                  >
                    <span>{viewLabel}</span>
                    <AltArrowDownLinear size={14} aria-hidden="true" />
                  </button>
                {/snippet}
              </Tooltip.Trigger>
              <Tooltip.Content side="bottom">{tr.calendar.view}</Tooltip.Content>
            </Tooltip.Root>
          {/snippet}
        </DropdownMenu.Trigger>
        <DropdownMenu.Content align="end" class="w-36">
          <DropdownMenu.RadioGroup
            value={viewMode}
            onValueChange={(value) => setView(value)}
          >
            {#each viewOptions as option (option.value)}
              <DropdownMenu.RadioItem value={option.value}>
                {option.label}
              </DropdownMenu.RadioItem>
            {/each}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Content>
      </DropdownMenu.Root>
      <Tooltip.Root>
        <Tooltip.Trigger>
          {#snippet child({ props: tooltipProps })}
            <button
              {...tooltipProps}
              type="button"
              class={["icon-btn", { active: sidebarOpen }]}
              onclick={() => (sidebarOpen = !sidebarOpen)}
              aria-pressed={sidebarOpen}
              aria-label={sidebarOpen ? tr.calendar.collapsePanel : tr.calendar.expandPanel}
            >
              <Columns2Linear size={15} />
            </button>
          {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Content side="bottom">
          {sidebarOpen ? tr.calendar.collapsePanel : tr.calendar.expandPanel}
        </Tooltip.Content>
      </Tooltip.Root>
      <RefreshButton
        onRefresh={handleRefresh}
        inline
        disabled={loading || refreshing}
      />
    </div>
  </header>

  {#if loading && events === null}
    <div
      class="loading-grid"
      aria-busy="true"
      role="status"
      aria-label={tr.calendar.loading}
    >
      <div class="skeleton-calendar" aria-hidden="true">
        {#each Array.from({ length: 35 }, (_, i) => i) as idx (idx)}
          <Skeleton class="h-full w-full rounded-none" />
        {/each}
      </div>
    </div>
  {:else if loadFailed && events === null}
    <div class="state-message">
      <button type="button" class="retry-btn" onclick={load} disabled={loading}>
        {tr.calendar.tryAgain}
      </button>
    </div>
  {:else if events !== null}
    <div class="layout" aria-busy={refreshing}>
      <div class="calendar-main">
        {#if viewMode === "month"}
          <div class="grid-wrapper">
            <div class="weekday-row" aria-hidden="true">
              {#each weekdayLabels as label (label)}
                <div class="weekday-label">{label}</div>
              {/each}
            </div>
            <div class="month-grid" role="grid" aria-label={monthTitle}>
              {#each calendarCells as cell (cell.dayKey)}
                <!-- svelte-ignore a11y_click_events_have_key_events -->
                <div
                  class={[
                    "day-cell",
                    {
                      "outside-month": !cell.inCurrentMonth,
                      "is-today": cell.isToday,
                      "is-selected": cell.dayKey === selectedDayKey,
                    },
                  ]}
                  role="gridcell"
                  tabindex="0"
                  aria-selected={cell.dayKey === selectedDayKey}
                  onclick={() => selectDay(cell)}
                >
                  <button
                    type="button"
                    class="day-header"
                    onclick={(e) => {
                      e.stopPropagation();
                      selectDay(cell);
                    }}
                    aria-label={cell.date.toLocaleDateString(getLocale(), {
                      weekday: "long",
                      month: "long",
                      day: "numeric",
                      year: "numeric",
                    })}
                  >
                    <span class="day-number">{cell.dayNumber}</span>
                  </button>
                  {#if cell.events.length > 0}
                    <ul class="cell-events">
                      {#each cell.events.slice(0, MAX_CELL_EVENTS) as item (item.key)}
                        <li>
                          <Tooltip.Root>
                            <Tooltip.Trigger>
                              {#snippet child({ props: tooltipProps })}
                                <button
                                  {...tooltipProps}
                                  type="button"
                                  class="event-pill"
                                  style="--event-color: {item.meta
                                    .color}; --event-bg: {item.meta.bg}"
                                  onclick={(e) => handleEventClick(e, item)}
                                >
                                  <span class="event-dot" aria-hidden="true"></span>
                                  <span class="event-pill-text">
                                    {item.event.title}
                                  </span>
                                </button>
                              {/snippet}
                            </Tooltip.Trigger>
                            <Tooltip.Content>
                              {item.timeLabel} · {item.event.title}
                            </Tooltip.Content>
                          </Tooltip.Root>
                        </li>
                      {/each}
                    </ul>
                    {#if cell.events.length > MAX_CELL_EVENTS}
                      <button
                        type="button"
                        class="more-btn"
                        onclick={(e) => {
                          e.stopPropagation();
                          selectDay(cell);
                        }}
                      >
                        {interpolate(tr.calendar.moreEvents, {
                          count: cell.events.length - MAX_CELL_EVENTS,
                        })}
                      </button>
                    {/if}
                  {/if}
                </div>
              {/each}
            </div>
          </div>
        {:else if viewMode === "week"}
          <div class="week-grid" role="grid" aria-label={weekTitle}>
            {#each weekCells as cell (cell.dayKey)}
              <!-- svelte-ignore a11y_click_events_have_key_events -->
              <div
                class={[
                  "week-cell",
                  {
                    "is-today": cell.isToday,
                    "is-selected": cell.dayKey === selectedDayKey,
                  },
                ]}
                role="gridcell"
                tabindex="0"
                aria-selected={cell.dayKey === selectedDayKey}
                onclick={() => selectDay(cell)}
              >
                <button
                  type="button"
                  class="week-header"
                  onclick={(e) => {
                    e.stopPropagation();
                    selectDay(cell);
                  }}
                  aria-label={cell.date.toLocaleDateString(getLocale(), {
                    weekday: "long",
                    month: "long",
                    day: "numeric",
                    year: "numeric",
                  })}
                >
                  <span class="weekday-label-cell">{cell.weekdayLabel}</span>
                  <span class="day-number">{cell.dayNumber}</span>
                </button>
                <ul class="week-events">
                  {#each cell.events as item (item.key)}
                    <li>
                      <Tooltip.Root>
                        <Tooltip.Trigger>
                          {#snippet child({ props: tooltipProps })}
                            <button
                              {...tooltipProps}
                              type="button"
                              class="event-pill"
                              style="--event-color: {item.meta
                                .color}; --event-bg: {item.meta.bg}"
                              onclick={(e) => handleEventClick(e, item)}
                            >
                              <span class="event-dot" aria-hidden="true"></span>
                              <span class="event-pill-text">{item.event.title}</span>
                            </button>
                          {/snippet}
                        </Tooltip.Trigger>
                        <Tooltip.Content>
                          {item.timeLabel} · {item.event.title}
                        </Tooltip.Content>
                      </Tooltip.Root>
                    </li>
                  {:else}
                    <li class="week-empty" aria-hidden="true"></li>
                  {/each}
                </ul>
              </div>
            {/each}
          </div>
        {:else}
          <div class="day-view" aria-label={periodTitle}>
            {#if selectedDayEvents.length === 0}
              <div class="day-empty">
                <span class="day-empty-icon" aria-hidden="true">
                  <CalendarLinear size={40} />
                </span>
                <p class="day-empty-title">{tr.calendar.emptyDayTitle}</p>
                <p class="day-empty-subtitle">
                  {tr.calendar.emptyDaySubtitle}
                </p>
              </div>
            {:else}
              <ul class="day-timeline">
                {#each selectedDayEvents as item (item.key)}
                  <li>
                    <button
                      type="button"
                      class="day-row"
                      style="--event-color: {item.meta.color}"
                      onclick={() => openDetail(item)}
                    >
                      <span class="day-row-time">{item.timeLabel}</span>
                      <span class="day-row-main">
                        <span class="day-row-title">{item.event.title}</span>
                        <span class="day-row-meta">
                          {item.meta.label}
                          {#if item.relativeLabel}
                            · {item.relativeLabel}
                          {/if}
                        </span>
                        {#if item.messageText}
                          <span class="day-row-message">
                            {item.messageText}
                          </span>
                        {/if}
                      </span>
                    </button>
                  </li>
                {/each}
              </ul>
            {/if}
          </div>
        {/if}
      </div>

      {#if sidebarOpen}
        <aside class="sidebar" aria-label={tr.calendar.nextActions}>
          <NextActionsPanel
            items={nextActions}
            loading={loadingNextActions}
            {refreshing}
            failed={nextActionsFailed}
            onRetry={loadNextActions}
          />
        </aside>
      {/if}
    </div>
  {/if}

  <dialog
    bind:this={detailDialog}
    class="detail-dialog"
    {...{ closedby: "any" } as any}
    aria-labelledby="calendar-detail-title"
    onclose={handleDialogClose}
  >
    {#if activeEvent}
      <header class="detail-header">
        <div class="detail-heading">
          <div class="detail-type-row">
            <span
              class="type-icon"
              style="color: {activeEvent.meta.color}"
              aria-hidden="true"
            >
              <activeEvent.meta.icon size={17} />
            </span>
            <span
              class="detail-type-label"
              style="color: {activeEvent.meta.color}"
            >
              {activeEvent.meta.label}
            </span>
          </div>
          <h1 id="calendar-detail-title" class="detail-title">
            {activeEvent.event.title}
          </h1>
          <p class="detail-date">
            {activeEvent.dateTimeLabel}
            {#if activeEvent.relativeLabel}
              <span class="detail-relative">· {activeEvent.relativeLabel}</span>
            {/if}
          </p>
        </div>
        <button
          type="button"
          class="close-btn"
          onclick={closeDetail}
          aria-label={tr.calendar.closeDetails}
        >
          ✕
        </button>
      </header>

      <div class="detail-body">
        <div class="message-section">
          <h2 class="section-label">{tr.calendar.details}</h2>
          {#if activeEvent.messageText}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
            <p class="detail-message" onclick={handleMessageClick}>
              {@html activeMessageHtml}
            </p>
          {:else}
            <p class="detail-message muted">{tr.calendar.noDetails}</p>
          {/if}
        </div>
      </div>

      {#if activeEvent.event.html_url}
        <footer class="detail-footer">
          <button
            type="button"
            class="detail-link-btn"
            onclick={() => openExternalURL(activeEvent!.event.html_url!)}
          >
            <SquareTopDownLinear size={15} />
            {tr.calendar.openInCanvas}
          </button>
        </footer>
      {/if}
    {/if}
  </dialog>
</section>

<style>
  .calendar-panel {
    display: flex;
    flex-direction: column;
    height: 100%;
    position: relative;
    color: var(--text);
  }

  .panel-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    height: var(--header-height);
    padding: 0 1.5rem;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
    flex-shrink: 0;
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 0.875rem;
    min-width: 0;
  }

  .period-title {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .controls,
  .nav-group {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    flex-shrink: 0;
  }

  .nav-btn,
  .icon-btn,
  .view-menu-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.35rem;
    height: 32px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text-muted);
    font-size: 0.8rem;
    font-weight: 500;
    cursor: pointer;
    transition:
      border-color 0.15s ease,
      color 0.15s ease,
      background-color 0.15s ease;
  }

  .nav-btn {
    padding: 0 0.75rem;
  }

  .icon-btn {
    width: 32px;
    padding: 0;
  }

  .view-menu-btn {
    padding: 0 0.625rem;
    color: var(--text);
  }

  .nav-btn:hover,
  .icon-btn:hover,
  .view-menu-btn:hover {
    border-color: var(--text);
    color: var(--text);
  }

  .icon-btn.active {
    border-color: var(--accent);
    color: var(--text);
    background: rgba(227, 36, 52, 0.14);
  }

  .nav-btn:focus-visible,
  .icon-btn:focus-visible,
  .view-menu-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .state-message {
    display: flex;
    align-items: center;
    justify-content: center;
    flex: 1;
    padding: 3rem 1.5rem;
  }

  .back-btn {
    padding: 0 0.625rem;
    color: var(--text);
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

  .loading-grid {
    flex: 1;
    min-height: 0;
    display: flex;
    padding: 1rem 1.25rem 1.25rem 1.5rem;
  }

  .skeleton-calendar {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    grid-template-rows: repeat(5, minmax(0, 1fr));
    gap: 1px;
    flex: 1;
    background: var(--border);
    border: 1px solid var(--border);
    border-radius: 10px;
    overflow: hidden;
  }

  .layout {
    display: flex;
    flex: 1;
    min-height: 0;
    overflow: hidden;
  }

  .calendar-main {
    flex: 1;
    min-width: 0;
    min-height: 0;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .grid-wrapper {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    background: var(--border);
  }

  .weekday-row {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    background: var(--panel);
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .weekday-label {
    padding: 0.5rem 0.625rem;
    font-size: 0.72rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .month-grid {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    grid-auto-rows: minmax(0, 1fr);
    gap: 1px;
    flex: 1;
    min-height: 0;
    background: var(--border);
  }

  .day-cell {
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
    padding: 0.375rem;
    background: var(--panel);
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    cursor: pointer;
    transition: background-color 0.15s ease;
  }

  .day-cell:hover {
    background: #171717;
  }

  .day-cell.outside-month .day-number {
    color: #535d70;
  }

  .day-cell.is-selected,
  .week-cell.is-selected {
    background: var(--panel);
    box-shadow: inset 0 0 0 1px rgba(227, 36, 52, 0.55);
  }

  .day-header,
  .week-header {
    display: flex;
    align-items: center;
    justify-content: flex-start;
    width: 100%;
    padding: 0;
    border: none;
    background: transparent;
    cursor: pointer;
    flex-shrink: 0;
  }

  .week-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.15rem;
    padding: 0.375rem 0.25rem 0.25rem;
  }

  .day-header:focus-visible,
  .week-header:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
    border-radius: 4px;
  }

  .day-number {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 24px;
    height: 24px;
    padding: 0 0.25rem;
    border-radius: 999px;
    font-size: 0.78rem;
    font-weight: 500;
    font-variant-numeric: tabular-nums;
    color: var(--text);
  }

  .day-cell.is-today .day-number,
  .week-cell.is-today .day-number {
    background: var(--accent);
    color: #ffffff;
    font-weight: 600;
  }

  .weekday-label-cell {
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--text-muted);
  }

  .cell-events,
  .week-events {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    list-style: none;
    margin: 0;
    padding: 0;
    min-width: 0;
  }

  .week-events {
    overflow-y: auto;
    min-height: 0;
    flex: 1;
  }

  .event-pill {
    display: flex;
    align-items: center;
    gap: 0.3rem;
    width: 100%;
    padding: 0.16rem 0.35rem;
    border: none;
    border-radius: 4px;
    background: var(--event-bg);
    color: var(--text);
    font-size: 0.71rem;
    font-weight: 500;
    line-height: 1.3;
    text-align: left;
    cursor: pointer;
    min-width: 0;
    transition: filter 0.12s ease;
  }

  .event-pill:hover {
    filter: brightness(1.2);
  }

  .event-pill:focus-visible {
    outline: 2px solid var(--event-color);
    outline-offset: 1px;
  }

  .event-dot {
    width: 5px;
    height: 5px;
    border-radius: 50%;
    background: var(--event-color);
    flex-shrink: 0;
  }

  .event-pill-text {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    min-width: 0;
  }

  .more-btn {
    align-self: flex-start;
    padding: 0.1rem 0.3rem;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: var(--text-muted);
    font-size: 0.68rem;
    font-weight: 600;
    cursor: pointer;
    flex-shrink: 0;
  }

  .more-btn:hover {
    color: var(--text);
  }

  .week-grid {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    gap: 1px;
    flex: 1;
    min-height: 0;
    background: var(--border);
  }

  .week-cell {
    display: flex;
    flex-direction: column;
    background: var(--panel);
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    padding: 0.25rem 0.375rem 0.5rem;
    cursor: pointer;
    transition: background-color 0.15s ease;
  }

  .week-cell:hover {
    background: #171717;
  }

  .week-empty {
    list-style: none;
  }

  /* Day view (main) */
  .day-view {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 1rem 1.5rem 1.5rem;
  }

  .day-timeline {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    list-style: none;
    margin: 0 auto;
    padding: 0;
    max-width: 720px;
  }

  .day-row {
    display: flex;
    align-items: flex-start;
    gap: 1rem;
    width: 100%;
    padding: 0.75rem 0.875rem;
    border: 1px solid var(--border);
    border-left: 3px solid var(--event-color);
    border-radius: 8px;
    background: var(--panel);
    color: var(--text);
    text-align: left;
    cursor: pointer;
    transition:
      border-color 0.15s ease,
      background-color 0.15s ease;
  }

  .day-row:hover {
    border-color: #3a4659;
    border-left-color: var(--event-color);
    background: #171717;
  }

  .day-row:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .day-row-time {
    flex: 0 0 72px;
    font-size: 0.78rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    color: var(--text-muted);
    white-space: nowrap;
    padding-top: 0.1rem;
  }

  .day-row-main {
    display: flex;
    flex-direction: column;
    gap: 0.15rem;
    min-width: 0;
    flex: 1;
  }

  .day-row-title {
    font-size: 0.875rem;
    font-weight: 600;
    line-height: 1.35;
    color: var(--text);
    overflow-wrap: anywhere;
  }

  .day-row-meta {
    font-size: 0.74rem;
    color: var(--text-muted);
  }

  .day-row-message {
    font-size: 0.78rem;
    line-height: 1.45;
    color: var(--text-muted);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  /* Sidebar */
  .sidebar {
    flex: 0 0 300px;
    display: flex;
    flex-direction: column;
    border-left: 1px solid var(--border);
    background: var(--panel);
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .sidebar-tabs {
    display: flex;
    flex-shrink: 0;
    border-bottom: 1px solid var(--border);
  }

  .sidebar-tab {
    flex: 1;
    padding: 0.65rem 0.5rem;
    border: none;
    border-bottom: 2px solid transparent;
    margin-bottom: -1px;
    background: transparent;
    color: var(--text-muted);
    font-size: 0.82rem;
    font-weight: 500;
    cursor: pointer;
    transition:
      color 0.15s ease,
      border-color 0.15s ease;
  }

  .sidebar-tab:hover {
    color: var(--text);
  }

  .sidebar-tab.active {
    color: var(--text);
    border-bottom-color: var(--accent);
  }

  .sidebar-tab:focus-visible {
    outline: none;
    box-shadow: inset 0 0 0 2px rgba(227, 36, 52, 0.25);
  }

  .day-panel {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    overflow: hidden;
  }

  .day-panel-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.875rem 1rem;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .day-panel-heading {
    min-width: 0;
  }

  .day-panel-title {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--text);
  }

  .day-panel-subtitle {
    margin: 0.125rem 0 0;
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .day-panel-count {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-width: 24px;
    height: 24px;
    padding: 0 0.45rem;
    border-radius: 999px;
    background: #141a26;
    border: 1px solid var(--border);
    color: var(--text-muted);
    font-size: 0.74rem;
    font-weight: 600;
    font-variant-numeric: tabular-nums;
    flex-shrink: 0;
  }

  .day-empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    flex: 1;
    gap: 0.4rem;
    padding: 2rem 1.25rem;
    text-align: center;
  }

  .day-empty-icon {
    display: inline-flex;
    color: var(--text-muted);
    opacity: 0.45;
  }

  .day-empty-title {
    margin: 0;
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--text-muted);
  }

  .day-empty-subtitle {
    margin: 0;
    font-size: 0.85rem;
    color: var(--text-muted);
    opacity: 0.8;
  }

  .day-event-list {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    list-style: none;
    margin: 0;
    padding: 0.875rem 1rem;
    overflow-y: auto;
    flex: 1;
    min-height: 0;
  }

  .day-event-card {
    display: flex;
    flex-direction: column;
    gap: 0.3rem;
    width: 100%;
    padding: 0.625rem 0.75rem;
    border: 1px solid var(--border);
    border-left: 3px solid var(--event-color);
    border-radius: 8px;
    background: var(--panel);
    color: var(--text);
    text-align: left;
    cursor: pointer;
    transition:
      border-color 0.15s ease,
      background-color 0.15s ease;
  }

  .day-event-card:hover {
    border-color: #3a4659;
    border-left-color: var(--event-color);
    background: #171717;
  }

  .day-event-card:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .day-event-top {
    display: flex;
    align-items: center;
    gap: 0.4rem;
    font-size: 0.72rem;
    color: var(--text-muted);
  }

  .day-event-type {
    font-weight: 600;
  }

  .day-event-time {
    margin-inline-start: auto;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .day-event-title {
    font-size: 0.85rem;
    font-weight: 600;
    line-height: 1.35;
    color: var(--text);
    overflow-wrap: anywhere;
  }

  .day-event-message {
    font-size: 0.76rem;
    line-height: 1.45;
    color: var(--text-muted);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .type-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  /* Native modal dialog */
  .detail-dialog {
    width: calc(100% - 2rem);
    max-width: 560px;
    max-height: 85vh;
    padding: 0;
    border: 1px solid var(--border);
    border-radius: 12px;
    background: var(--panel);
    color: var(--text);
    box-shadow: 0 24px 60px rgba(0, 0, 0, 0.6);
    overflow: hidden;
  }

  .detail-dialog[open] {
    display: flex;
    flex-direction: column;
  }

  .detail-dialog:modal {
    overscroll-behavior: contain;
  }

  .detail-dialog::backdrop {
    background: rgba(2, 4, 8, 0.65);
    backdrop-filter: blur(2px);
    overflow: hidden;
    overscroll-behavior: contain;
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
    gap: 0.35rem;
    min-width: 0;
  }

  .detail-type-row {
    display: flex;
    align-items: center;
    gap: 0.4rem;
  }

  .detail-type-label {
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

  .detail-date {
    margin: 0;
    font-size: 0.8rem;
    color: var(--text-muted);
  }

  .detail-relative {
    color: var(--text);
    font-weight: 500;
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

  .message-section {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  .section-label {
    margin: 0;
    font-size: 0.7rem;
    font-weight: 600;
    letter-spacing: 0.02em;
    color: var(--text-muted);
  }

  .detail-message {
    margin: 0;
    font-size: 0.875rem;
    line-height: 1.55;
    color: var(--text);
    opacity: 0.9;
    white-space: pre-wrap;
  }

  .detail-message.muted {
    color: var(--text-muted);
  }

  .detail-message :global(.message-link) {
    color: #60a5fa;
    text-decoration: underline;
    text-decoration-color: #60a5fa;
    text-underline-offset: 2px;
  }

  .detail-message :global(.message-link:hover) {
    color: #93c5fd;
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
    cursor: pointer;
    transition: border-color 0.15s ease;
  }

  .detail-link-btn:hover {
    border-color: var(--accent);
  }

  @media (prefers-reduced-motion: reduce) {
    .nav-btn,
    .icon-btn,
    .view-menu-btn,
    .day-cell,
    .week-cell,
    .event-pill,
    .day-event-card,
    .day-row,
    .sidebar-tab,
    .detail-link-btn {
      transition: none;
    }
  }

  @media (max-width: 960px) {
    .layout {
      flex-direction: column;
    }

    .sidebar {
      flex: 0 0 260px;
      border-left: none;
      border-top: 1px solid var(--border);
    }
  }

  @media (max-width: 640px) {
    .panel-header {
      height: auto;
      min-height: var(--header-height);
      padding: 0.5rem 1rem;
      flex-wrap: wrap;
      gap: 0.625rem;
    }

    .month-grid {
      grid-auto-rows: minmax(56px, 1fr);
    }

    .weekday-label {
      padding: 0.375rem 0.25rem;
      text-align: center;
      font-size: 0.65rem;
    }

    .day-view {
      padding: 0.75rem 1rem 1rem;
    }

    .day-row-time {
      flex-basis: 60px;
    }
  }
</style>
