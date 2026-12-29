<script lang="ts">
  import { onMount } from "svelte";
  import {
    ArrowLeftLinear,
    ArrowRightLinear,
    CalendarLinear,
    ClockCircleLinear,
    Dialog2Linear,
    DocumentLinear,
    SleepingSquareLinear,
    SquareTopDownLinear,
  } from "@icons-d2/svelte";
  import RefreshButton from "./RefreshButton.svelte";
  import { openExternalURL } from "./url";
  import { formatError } from "./errors";
  import { toast } from "./toast.svelte.ts";
  import { CalendarService } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type { CalendarEvent } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";

  type ViewMode = "month" | "agenda";
  type AgendaRange = "all" | "7" | "30";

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
    inCurrentMonth: boolean;
    isToday: boolean;
    events: EnrichedEvent[];
  }

  interface AgendaGroup {
    key: string;
    label: string;
    sublabel: string;
    isToday: boolean;
    events: EnrichedEvent[];
  }

  const MAX_CELL_EVENTS = 3;

  let events = $state<CalendarEvent[] | null>(null);
  let loading = $state(true);
  let refreshing = $state(false);
  let loadFailed = $state(false);
  let viewMode = $state<ViewMode>("month");
  let agendaRange = $state<AgendaRange>("all");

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
    if (!date) return "No time";
    return date.toLocaleTimeString(undefined, {
      hour: "numeric",
      minute: "2-digit",
    });
  }

  function formatDateTime(date: Date | null): string {
    if (!date) return "No due date";
    return date.toLocaleString(undefined, {
      dateStyle: "medium",
      timeStyle: "short",
    });
  }

  function formatRelativeDay(date: Date | null, today: Date): string {
    if (!date) return "";
    const diffDays = Math.round(
      (startOfDay(date).getTime() - today.getTime()) / 86_400_000,
    );
    if (diffDays === 0) return "Today";
    if (diffDays === 1) return "Tomorrow";
    if (diffDays === -1) return "Yesterday";
    if (diffDays < -1) return `${Math.abs(diffDays)}d ago`;
    if (diffDays <= 14) return `In ${diffDays}d`;
    return "";
  }

  function formatGroupHeading(
    dayKey: string,
    today: Date,
  ): { label: string; sublabel: string; isToday: boolean } {
    if (dayKey === "unscheduled") {
      return { label: "Unscheduled", sublabel: "No due date", isToday: false };
    }
    const date = parseDayKey(dayKey);
    const diffDays = Math.round(
      (date.getTime() - today.getTime()) / 86_400_000,
    );
    const full = date.toLocaleDateString(undefined, {
      weekday: "short",
      month: "short",
      day: "numeric",
    });
    if (diffDays === 0) {
      return { label: "Today", sublabel: full, isToday: true };
    }
    if (diffDays === 1) {
      return { label: "Tomorrow", sublabel: full, isToday: false };
    }
    if (diffDays === -1) {
      return { label: "Yesterday", sublabel: full, isToday: false };
    }
    return {
      label: date.toLocaleDateString(undefined, {
        weekday: "long",
      }),
      sublabel: date.toLocaleDateString(undefined, {
        month: "long",
        day: "numeric",
        year:
          date.getFullYear() !== today.getFullYear() ? "numeric" : undefined,
      }),
      isToday: false,
    };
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
          label: "Assignment",
          icon: DocumentLinear,
        };
      case "quiz":
        return {
          color: "#c084fc",
          bg: "rgba(192, 132, 252, 0.14)",
          label: "Quiz",
          icon: ClockCircleLinear,
        };
      case "discussion":
      case "discussion_topic":
        return {
          color: "#4ade80",
          bg: "rgba(74, 222, 128, 0.14)",
          label: "Discussion",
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
          label: readable || "Event",
          icon: CalendarLinear,
        };
      }
    }
  }

  function eventKey(event: CalendarEvent): string {
    return `${event.type.trim().toLowerCase()}-${event.id}-${event.due_at || event.timestamp || ""}`;
  }

  async function load() {
    loading = true;
    loadFailed = false;
    try {
      const data = await CalendarService.GetUpcomingEvents(0);
      events = (data ?? []).filter((e): e is CalendarEvent => e !== null);
    } catch (err) {
      loadFailed = true;
      toast.error(formatError(err, "Failed to load calendar events"));
    } finally {
      loading = false;
    }
  }

  async function handleRefresh() {
    refreshing = true;
    try {
      const data = await CalendarService.RefreshUpcomingEvents(0);
      events = (data ?? []).filter((e): e is CalendarEvent => e !== null);
      loadFailed = false;
    } catch (err) {
      toast.error(formatError(err, "Failed to refresh calendar events"));
    } finally {
      refreshing = false;
    }
  }

  onMount(() => {
    load();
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

  function prevMonth() {
    currentMonth = new Date(
      currentMonth.getFullYear(),
      currentMonth.getMonth() - 1,
      1,
    );
  }

  function nextMonth() {
    currentMonth = new Date(
      currentMonth.getFullYear(),
      currentMonth.getMonth() + 1,
      1,
    );
  }

  function goToToday() {
    const now = startOfDay(new Date());
    currentMonth = new Date(now.getFullYear(), now.getMonth(), 1);
    selectedDayKey = toDayKey(now);
  }

  function selectDay(cell: CalendarCell) {
    selectedDayKey = cell.dayKey;
    if (!cell.inCurrentMonth) {
      currentMonth = new Date(cell.date.getFullYear(), cell.date.getMonth(), 1);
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
      return d.toLocaleDateString(undefined, { weekday: "short" });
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

  const monthTitle = $derived(
    currentMonth.toLocaleDateString(undefined, {
      month: "long",
      year: "numeric",
    }),
  );

  const calendarCells = $derived.by<CalendarCell[]>(() => {
    const year = currentMonth.getFullYear();
    const month = currentMonth.getMonth();
    const firstOfMonth = new Date(year, month, 1);
    const startOffset = firstOfMonth.getDay();
    const gridStart = new Date(year, month, 1 - startOffset);

    const lastOfMonth = new Date(year, month + 1, 0);
    const totalNeeded = startOffset + lastOfMonth.getDate();
    const cellCount = totalNeeded > 35 ? 42 : 35;

    const cells: CalendarCell[] = [];
    for (let i = 0; i < cellCount; i++) {
      const d = new Date(
        gridStart.getFullYear(),
        gridStart.getMonth(),
        gridStart.getDate() + i,
      );
      const dayKey = toDayKey(d);
      cells.push({
        date: d,
        dayKey,
        dayNumber: d.getDate(),
        inCurrentMonth: d.getMonth() === month && d.getFullYear() === year,
        isToday: dayKey === todayKey,
        events: eventsByDay.get(dayKey) ?? [],
      });
    }
    return cells;
  });

  const monthEventCount = $derived.by(() => {
    const year = currentMonth.getFullYear();
    const month = currentMonth.getMonth();
    let count = 0;
    for (const item of enrichedEvents) {
      if (
        item.date &&
        item.date.getFullYear() === year &&
        item.date.getMonth() === month
      ) {
        count++;
      }
    }
    return count;
  });

  const selectedDayDate = $derived(parseDayKey(selectedDayKey));
  const selectedDayEvents = $derived(eventsByDay.get(selectedDayKey) ?? []);
  const selectedDayHeading = $derived(
    formatGroupHeading(selectedDayKey, today),
  );

  const agendaGroups = $derived.by<AgendaGroup[]>(() => {
    const days = agendaRange === "all" ? 0 : Number(agendaRange);
    const cutoff =
      days > 0
        ? new Date(
            today.getFullYear(),
            today.getMonth(),
            today.getDate() + days,
            23,
            59,
            59,
            999,
          )
        : null;

    const filtered = enrichedEvents.filter((item) => {
      if (!cutoff || !item.date) return true;
      return item.date <= cutoff;
    });

    const grouped = new Map<string, EnrichedEvent[]>();
    for (const item of filtered) {
      const key = item.dayKey ?? "unscheduled";
      const list = grouped.get(key);
      if (list) {
        list.push(item);
      } else {
        grouped.set(key, [item]);
      }
    }

    const keys = Array.from(grouped.keys()).sort((a, b) => {
      if (a === "unscheduled") return 1;
      if (b === "unscheduled") return -1;
      return a.localeCompare(b);
    });

    return keys.map((key) => {
      const heading = formatGroupHeading(key, today);
      return {
        key,
        ...heading,
        events: grouped.get(key) ?? [],
      };
    });
  });

  const activeMessageHtml = $derived(
    activeEvent ? linkifyText(activeEvent.messageText) : "",
  );
</script>

<section class="calendar-panel">
  <header class="panel-header">
    <div class="header-left">
      <div class="panel-title">
        <h1 class="panel-title-text">Calendar</h1>
        <p class="panel-subtitle">Upcoming deadlines and events.</p>
      </div>
    </div>
    <div class="controls">
      <div class="view-toggle" role="group" aria-label="Calendar view">
        <button
          type="button"
          class={["filter-btn", { active: viewMode === "month" }]}
          aria-pressed={viewMode === "month"}
          onclick={() => (viewMode = "month")}
        >
          Month
        </button>
        <button
          type="button"
          class={["filter-btn", { active: viewMode === "agenda" }]}
          aria-pressed={viewMode === "agenda"}
          onclick={() => (viewMode = "agenda")}
        >
          Agenda
        </button>
      </div>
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
      aria-label="Loading calendar"
    >
      <div class="skeleton-toolbar" aria-hidden="true">
        <div class="skeleton-title"></div>
        <div class="skeleton-controls"></div>
      </div>
      <div class="skeleton-calendar" aria-hidden="true">
        {#each Array.from({ length: 35 }, (_, i) => i) as idx (idx)}
          <div class="skeleton-cell"></div>
        {/each}
      </div>
    </div>
  {:else if loadFailed && events === null}
    <div class="state-message">
      <button
        type="button"
        class="retry-btn"
        onclick={load}
        disabled={loading}
      >
        Try again
      </button>
    </div>
  {:else}
    {#if events !== null}
      {#if viewMode === "month"}
        <div class="month-layout" aria-busy={refreshing}>
          <div class="calendar-main">
            <div class="month-toolbar">
              <div class="month-heading-group">
                <h2 class="month-title">{monthTitle}</h2>
                <span class="month-count">
                  {monthEventCount}
                  {monthEventCount === 1 ? "event" : "events"}
                </span>
              </div>
              <div class="month-nav">
                <button
                  type="button"
                  class="nav-btn"
                  onclick={goToToday}
                  aria-label="Jump to today"
                >
                  Today
                </button>
                <div class="nav-arrows">
                  <button
                    type="button"
                    class="icon-btn"
                    onclick={prevMonth}
                    aria-label="Previous month"
                    title="Previous month"
                  >
                    <ArrowLeftLinear size={15} />
                  </button>
                  <button
                    type="button"
                    class="icon-btn"
                    onclick={nextMonth}
                    aria-label="Next month"
                    title="Next month"
                  >
                    <ArrowRightLinear size={15} />
                  </button>
                </div>
              </div>
            </div>

            <div class="calendar-grid-wrapper">
              <div class="weekday-row" aria-hidden="true">
                {#each weekdayLabels as label (label)}
                  <div class="weekday-label">{label}</div>
                {/each}
              </div>

              <div class="calendar-grid" role="grid" aria-label={monthTitle}>
                {#each calendarCells as cell (cell.dayKey)}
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
                    aria-selected={cell.dayKey === selectedDayKey}
                  >
                    <button
                      type="button"
                      class="day-header"
                      onclick={() => selectDay(cell)}
                      aria-label={cell.date.toLocaleDateString(undefined, {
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
                            <button
                              type="button"
                              class="event-pill"
                              style="--event-color: {item.meta
                                .color}; --event-bg: {item.meta.bg}"
                              onclick={() => {
                                selectDay(cell);
                                openDetail(item);
                              }}
                              title="{item.timeLabel} · {item.event.title}"
                            >
                              <span class="event-dot" aria-hidden="true"></span>
                              <span class="event-pill-text">
                                {item.event.title}
                              </span>
                            </button>
                          </li>
                        {/each}
                      </ul>
                      {#if cell.events.length > MAX_CELL_EVENTS}
                        <button
                          type="button"
                          class="more-btn"
                          onclick={() => selectDay(cell)}
                        >
                          +{cell.events.length - MAX_CELL_EVENTS} more
                        </button>
                      {/if}
                    {/if}
                  </div>
                {/each}
              </div>
            </div>
          </div>

          <aside class="day-sidebar" aria-label="Selected day events">
            <header class="day-sidebar-header">
              <div class="day-sidebar-heading">
                <h3 class="day-sidebar-title">
                  {selectedDayHeading.label}
                </h3>
                <p class="day-sidebar-subtitle">
                  {selectedDayDate.toLocaleDateString(undefined, {
                    weekday: "short",
                    month: "long",
                    day: "numeric",
                    year: "numeric",
                  })}
                </p>
              </div>
              <span class="day-sidebar-count">
                {selectedDayEvents.length}
              </span>
            </header>

            {#if selectedDayEvents.length === 0}
              <div class="day-empty">
                <span class="day-empty-icon" aria-hidden="true">
                  <CalendarLinear size={28} />
                </span>
                <p class="day-empty-title">No events due</p>
                <p class="day-empty-subtitle">
                  Nothing scheduled for this day.
                </p>
              </div>
            {:else}
              <ul class="day-event-list">
                {#each selectedDayEvents as item (item.key)}
                  <li>
                    <button
                      type="button"
                      class="day-event-card"
                      style="--event-color: {item.meta.color}"
                      onclick={() => openDetail(item)}
                    >
                      <div class="day-event-top">
                        <span
                          class="type-icon"
                          style="color: {item.meta.color}"
                          aria-hidden="true"
                        >
                          <item.meta.icon size={15} />
                        </span>
                        <span class="day-event-type">{item.meta.label}</span>
                        <span class="day-event-time">{item.timeLabel}</span>
                      </div>
                      <p class="day-event-title">{item.event.title}</p>
                      {#if item.messageText}
                        <p class="day-event-message">{item.messageText}</p>
                      {/if}
                    </button>
                  </li>
                {/each}
              </ul>
            {/if}
          </aside>
        </div>
      {:else}
        <div class="agenda-view" aria-busy={refreshing}>
          <div class="agenda-toolbar">
            <span class="agenda-label">Show</span>
            <div class="range-filters" role="group" aria-label="Agenda range">
              <button
                type="button"
                class={["filter-btn", { active: agendaRange === "all" }]}
                aria-pressed={agendaRange === "all"}
                onclick={() => (agendaRange = "all")}
              >
                All upcoming
              </button>
              <button
                type="button"
                class={["filter-btn", { active: agendaRange === "7" }]}
                aria-pressed={agendaRange === "7"}
                onclick={() => (agendaRange = "7")}
              >
                Next 7 days
              </button>
              <button
                type="button"
                class={["filter-btn", { active: agendaRange === "30" }]}
                aria-pressed={agendaRange === "30"}
                onclick={() => (agendaRange = "30")}
              >
                Next 30 days
              </button>
            </div>
          </div>

          {#if agendaGroups.length === 0}
            <div class="empty">
              <div class="empty-icon" aria-hidden="true">
                <SleepingSquareLinear size={44} />
              </div>
              <p class="empty-title">Nothing scheduled</p>
              <p class="empty-subtitle">
                No upcoming deadlines in this timeframe.
              </p>
            </div>
          {:else}
            <div class="agenda-list">
              {#each agendaGroups as group (group.key)}
                <section class="agenda-group">
                  <header class="agenda-group-header">
                    <h2
                      class={[
                        "agenda-group-title",
                        { "is-today": group.isToday },
                      ]}
                    >
                      {group.label}
                    </h2>
                    <span class="agenda-group-sublabel">{group.sublabel}</span>
                  </header>
                  <ul class="agenda-items">
                    {#each group.events as item (item.key)}
                      <li>
                        <button
                          type="button"
                          class="agenda-card"
                          style="--event-color: {item.meta.color}"
                          onclick={() => openDetail(item)}
                        >
                          <span
                            class="type-icon"
                            style="color: {item.meta.color}"
                            role="img"
                            aria-label={item.meta.label}
                            title={item.meta.label}
                          >
                            <item.meta.icon size={17} />
                          </span>
                          <div class="agenda-card-main">
                            <h3 class="agenda-card-title">
                              {item.event.title}
                            </h3>
                            <div class="agenda-card-meta">
                              <span>{item.meta.label}</span>
                              <span aria-hidden="true">·</span>
                              <span>{item.timeLabel}</span>
                              {#if item.relativeLabel}
                                <span aria-hidden="true">·</span>
                                <span class="relative-label">
                                  {item.relativeLabel}
                                </span>
                              {/if}
                            </div>
                          </div>
                          <span class="card-arrow" aria-hidden="true">
                            <ArrowRightLinear size={14} />
                          </span>
                        </button>
                      </li>
                    {/each}
                  </ul>
                </section>
              {/each}
            </div>
          {/if}
        </div>
      {/if}
    {/if}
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
              <span class="detail-relative">
                · {activeEvent.relativeLabel}
              </span>
            {/if}
          </p>
        </div>
        <button
          type="button"
          class="close-btn"
          onclick={closeDetail}
          aria-label="Close details"
        >
          ✕
        </button>
      </header>

      <div class="detail-body">
        <div class="message-section">
          <h2 class="section-label">Details</h2>
          {#if activeEvent.messageText}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
            <p class="detail-message" onclick={handleMessageClick}>
              {@html activeMessageHtml}
            </p>
          {:else}
            <p class="detail-message muted">No additional details provided.</p>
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
            Open in Canvas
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

  .panel-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.75rem 1.5rem;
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

  .panel-title {
    min-width: 0;
  }

  .panel-title-text {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .panel-subtitle {
    margin: 0.125rem 0 0;
    font-size: 0.8125rem;
    color: var(--text-muted);
  }

  .controls,
  .view-toggle,
  .range-filters {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    flex-wrap: wrap;
  }

  .filter-btn {
    display: inline-flex;
    align-items: center;
    padding: 0.3125rem 0.75rem;
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text-muted);
    border-radius: 999px;
    font-size: 0.8rem;
    font-weight: 500;
    cursor: pointer;
    transition:
      border-color 0.15s ease,
      color 0.15s ease,
      background-color 0.15s ease;
  }

  .filter-btn:hover {
    border-color: #3a4659;
    color: var(--text);
  }

  .filter-btn.active {
    border-color: var(--accent);
    color: var(--text);
    background: rgba(227, 36, 52, 0.14);
  }

  .filter-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .state-message {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.875rem;
    flex: 1;
    padding: 3rem 1.5rem;
    text-align: center;
    color: var(--text-muted);
    font-size: 0.9rem;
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
    display: flex;
    flex-direction: column;
    gap: 1rem;
    padding: 1.25rem 1.5rem;
    flex: 1;
    overflow: hidden;
  }

  .skeleton-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .skeleton-title {
    width: 180px;
    height: 22px;
    border-radius: 4px;
    background: var(--border);
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-controls {
    width: 140px;
    height: 30px;
    border-radius: var(--radius);
    background: var(--border);
    animation: pulse 1.4s ease-in-out infinite;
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

  .skeleton-cell {
    background: var(--panel);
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

  /* Month view */
  .month-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 290px;
    flex: 1;
    min-height: 0;
    overflow: hidden;
  }

  .calendar-main {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    padding: 1rem 1.25rem 1.25rem 1.5rem;
    gap: 0.75rem;
    overflow: auto;
  }

  .month-toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    flex-shrink: 0;
  }

  .month-heading-group {
    display: flex;
    align-items: baseline;
    gap: 0.625rem;
    min-width: 0;
  }

  .month-title {
    margin: 0;
    font-size: 1.05rem;
    font-weight: 600;
    letter-spacing: -0.01em;
    color: var(--text);
  }

  .month-count {
    font-size: 0.78rem;
    color: var(--text-muted);
    font-variant-numeric: tabular-nums;
  }

  .month-nav {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .nav-arrows {
    display: flex;
    align-items: center;
    gap: 0.25rem;
  }

  .nav-btn,
  .icon-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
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
      color 0.15s ease;
  }

  .nav-btn {
    padding: 0 0.75rem;
  }

  .icon-btn {
    width: 32px;
    padding: 0;
  }

  .nav-btn:hover,
  .icon-btn:hover {
    border-color: var(--text);
    color: var(--text);
  }

  .nav-btn:focus-visible,
  .icon-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .calendar-grid-wrapper {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 440px;
    border: 1px solid var(--border);
    border-radius: 10px;
    overflow: hidden;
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

  .calendar-grid {
    display: grid;
    grid-template-columns: repeat(7, minmax(0, 1fr));
    grid-auto-rows: minmax(84px, 1fr);
    gap: 1px;
    flex: 1;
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
    transition: background-color 0.15s ease;
  }

  .day-cell:hover {
    background: #171717;
  }

  .day-cell.outside-month {
    background: var(--panel);
  }

  .day-cell.outside-month .day-number {
    color: #535d70;
  }

  .day-cell.is-selected {
    background: var(--panel);
    box-shadow: inset 0 0 0 1px rgba(227, 36, 52, 0.55);
  }

  .day-header {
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

  .day-header:focus-visible {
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

  .day-cell.is-today .day-number {
    background: var(--accent);
    color: #ffffff;
    font-weight: 600;
  }

  .cell-events {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    list-style: none;
    margin: 0;
    padding: 0;
    min-width: 0;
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
  }

  .more-btn:hover {
    color: var(--text);
  }

  /* Selected day sidebar */
  .day-sidebar {
    display: flex;
    flex-direction: column;
    border-left: 1px solid var(--border);
    background: var(--panel);
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }

  .day-sidebar-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 1rem 1.25rem;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .day-sidebar-heading {
    min-width: 0;
  }

  .day-sidebar-title {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 600;
    color: var(--text);
  }

  .day-sidebar-subtitle {
    margin: 0.125rem 0 0;
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .day-sidebar-count {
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
    margin-bottom: 0.25rem;
  }

  .day-empty-title {
    margin: 0;
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--text);
  }

  .day-empty-subtitle {
    margin: 0;
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .day-event-list {
    display: flex;
    flex-direction: column;
    gap: 0.625rem;
    list-style: none;
    margin: 0;
    padding: 1rem 1.25rem;
    overflow-y: auto;
    flex: 1;
  }

  .day-event-card {
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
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
    font-size: 0.74rem;
    color: var(--text-muted);
  }

  .day-event-type {
    font-weight: 600;
    color: var(--text-muted);
  }

  .day-event-time {
    margin-inline-start: auto;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  .day-event-title {
    margin: 0;
    font-size: 0.875rem;
    font-weight: 600;
    line-height: 1.35;
    color: var(--text);
    overflow-wrap: anywhere;
  }

  .day-event-message {
    margin: 0;
    font-size: 0.78rem;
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

  /* Agenda view */
  .agenda-view {
    display: flex;
    flex-direction: column;
    flex: 1;
    min-height: 0;
    overflow: hidden;
  }

  .agenda-toolbar {
    display: flex;
    align-items: center;
    gap: 0.625rem;
    padding: 0.75rem 1.5rem;
    border-bottom: 1px solid var(--border);
    background: var(--panel);
    flex-shrink: 0;
  }

  .agenda-label {
    font-size: 0.78rem;
    font-weight: 500;
    color: var(--text-muted);
  }

  .agenda-list {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    padding: 1.25rem 1.5rem 2rem;
    overflow-y: auto;
    flex: 1;
  }

  .agenda-group {
    display: flex;
    flex-direction: column;
    gap: 0.625rem;
  }

  .agenda-group-header {
    display: flex;
    align-items: baseline;
    gap: 0.5rem;
    padding-bottom: 0.375rem;
    border-bottom: 1px solid var(--border);
  }

  .agenda-group-title {
    margin: 0;
    font-size: 0.9rem;
    font-weight: 600;
    color: var(--text);
  }

  .agenda-group-title.is-today {
    color: var(--accent);
  }

  .agenda-group-sublabel {
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .agenda-items {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    list-style: none;
    margin: 0;
    padding: 0;
  }

  .agenda-card {
    display: flex;
    align-items: center;
    gap: 0.875rem;
    width: 100%;
    padding: 0.85rem 1rem;
    border: 1px solid var(--border);
    border-left: 3px solid var(--event-color);
    border-radius: 10px;
    background: var(--panel);
    color: var(--text);
    text-align: left;
    cursor: pointer;
    transition:
      border-color 0.15s ease,
      background-color 0.15s ease,
      transform 0.15s ease;
  }

  .agenda-card:hover {
    border-color: #3a4659;
    border-left-color: var(--event-color);
    background: #171717;
    transform: translateY(-1px);
  }

  .agenda-card:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .agenda-card-main {
    display: flex;
    flex-direction: column;
    gap: 0.2rem;
    min-width: 0;
    flex: 1;
  }

  .agenda-card-title {
    margin: 0;
    font-size: 0.925rem;
    font-weight: 600;
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .agenda-card-meta {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.375rem;
    font-size: 0.78rem;
    color: var(--text-muted);
  }

  .relative-label {
    color: var(--text);
    font-weight: 500;
  }

  .card-arrow {
    display: inline-flex;
    align-items: center;
    color: var(--text-muted);
    transition:
      transform 0.15s ease,
      color 0.15s ease;
  }

  .agenda-card:hover .card-arrow {
    color: var(--accent-hover);
    transform: translateX(3px);
  }

  .empty {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    min-height: 0;
    gap: 0.625rem;
    padding: 2rem;
    text-align: center;
  }

  .empty-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 72px;
    height: 72px;
    opacity: 0.45;
  }

  .empty-title {
    margin: 0;
    font-size: 1rem;
    font-weight: 600;
    color: var(--text);
  }

  .empty-subtitle {
    margin: 0;
    font-size: 0.875rem;
    color: var(--text-muted);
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
    .filter-btn,
    .nav-btn,
    .icon-btn,
    .day-cell,
    .event-pill,
    .day-event-card,
    .agenda-card,
    .card-arrow,
    .detail-link-btn {
      transition: none;
    }

    .agenda-card:hover,
    .agenda-card:hover .card-arrow {
      transform: none;
    }

    .skeleton-title,
    .skeleton-controls,
    .skeleton-cell {
      animation: none;
    }
  }

  @media (max-width: 960px) {
    .month-layout {
      grid-template-columns: 1fr;
      grid-template-rows: minmax(0, 1fr) 240px;
    }

    .day-sidebar {
      border-left: none;
      border-top: 1px solid var(--border);
    }
  }

  @media (max-width: 640px) {
    .panel-header {
      padding: 0.625rem 1rem;
      flex-wrap: wrap;
      gap: 0.625rem;
    }

    .calendar-main {
      padding: 0.75rem 1rem;
    }

    .calendar-grid {
      grid-auto-rows: minmax(64px, 1fr);
    }

    .weekday-label {
      padding: 0.375rem 0.25rem;
      text-align: center;
      font-size: 0.65rem;
    }

    .agenda-toolbar,
    .agenda-list {
      padding-inline: 1rem;
    }

    .filter-btn {
      padding: 0.25rem 0.625rem;
      font-size: 0.75rem;
    }
  }
</style>
