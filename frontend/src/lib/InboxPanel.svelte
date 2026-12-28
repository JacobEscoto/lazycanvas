<script lang="ts">
  import { onMount } from "svelte";
  import {
    ArrowRightLinear,
    BellLinear,
    CalendarLinear,
    Dialog2Linear,
    DocumentAddLinear,
    HashtagChatLinear,
    SleepingSquareLinear,
    SquareTopDownLinear,
  } from "@icons-d2/svelte";
  import RefreshButton from "./RefreshButton.svelte";
  import { openExternalURL } from "./url";
  import { formatError } from "./errors";
  import { InboxService } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type { InboxItem } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";

  type Filter = "all" | "upcoming" | "graded" | "announcements";

  let inboxItems = $state<InboxItem[] | null>(null);
  let upcomingItems = $state<InboxItem[] | null>(null);
  let loading = $state(true);
  let refreshing = $state(false);
  let errorMsg = $state("");
  let filter = $state<Filter>("all");
  let openItemKey = $state<string | null>(null);

  function normalizedType(item: InboxItem): string {
    return item.type.trim().toLowerCase();
  }

  function itemKey(item: InboxItem): string {
    return `${normalizedType(item)}-${item.course_id ?? "global"}-${item.id}`;
  }

  function isUpcomingItem(item: InboxItem): boolean {
    return /upcoming|due|assignment/i.test(item.type);
  }

  async function load() {
    loading = true;
    errorMsg = "";
    try {
      const inbox = await InboxService.GetInbox();
      inboxItems = (inbox ?? []).filter((item): item is InboxItem => item !== null);
      upcomingItems = inboxItems.filter(isUpcomingItem);
    } catch (err) {
      errorMsg = formatError(err, "Failed to load inbox");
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
      if (filter === "upcoming") {
        const upcoming = await InboxService.RefreshUpcomingEvents();
        upcomingItems = (upcoming ?? []).filter(
          (item): item is InboxItem => item !== null,
        );
      } else {
        const inbox = await InboxService.RefreshInbox();
        inboxItems = (inbox ?? []).filter(
          (item): item is InboxItem => item !== null,
        );
        upcomingItems = inboxItems.filter(isUpcomingItem);
      }
    } catch (err) {
      errorMsg = formatError(err, "Failed to refresh inbox");
    } finally {
      refreshing = false;
    }
  }

  function formatTime(ts: string | null | undefined): string {
    if (!ts) return "";
    try {
      return new Date(ts).toLocaleString(undefined, {
        dateStyle: "medium",
        timeStyle: "short",
      });
    } catch {
      return "";
    }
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

  type IconComponent = typeof BellLinear;

  function typeStyle(type: string): {
    color: string;
    label: string;
    icon: IconComponent;
  } {
    switch (type.toLowerCase()) {
      case "announcement":
        return {
          color: "#60a5fa",
          label: "Announcement",
          icon: HashtagChatLinear,
        };
      case "graded":
      case "submission":
        return {
          color: "#4ade80",
          label: "Grade",
          icon: DocumentAddLinear,
        };
      case "message":
      case "conversation":
        return {
          color: "#c084fc",
          label: "Message",
          icon: Dialog2Linear,
        };
      case "discussion":
        return {
          color: "#c084fc",
          label: "Discussion",
          icon: Dialog2Linear,
        };
      case "upcoming":
      case "due":
      case "assignment":
        return {
          color: "#fbbf24",
          label: "Upcoming",
          icon: CalendarLinear,
        };
      default: {
        const readable = type
          .replace(/[_-]+/g, " ")
          .replace(/\b\w/g, (c) => c.toUpperCase());
        return {
          color: "#94a3b8",
          label: readable || "Update",
          icon: BellLinear,
        };
      }
    }
  }

  function emptyState(activeFilter: Filter): {
    title: string;
    subtitle: string;
  } {
    switch (activeFilter) {
      case "upcoming":
        return {
          title: "Nothing scheduled",
          subtitle: "No upcoming events right now. Enjoy the calm.",
        };
      case "graded":
        return {
          title: "Nothing graded yet",
          subtitle: "Graded work and feedback will appear here.",
        };
      case "announcements":
        return {
          title: "No announcements",
          subtitle: "Course announcements will appear here.",
        };
      default:
        return {
          title: "Nothing here yet",
          subtitle: "Your Canvas updates and messages will appear here.",
        };
    }
  }

  function openDetail(item: InboxItem) {
    openItemKey = itemKey(item);
  }

  function closeDetail() {
    openItemKey = null;
  }

  function handleKeydown(event: KeyboardEvent) {
    if (event.key === "Escape" && openItemKey !== null) {
      closeDetail();
    }
  }

  let activeItems = $derived(
    filter === "upcoming" ? (upcomingItems ?? []) : (inboxItems ?? []),
  );

  let filteredSource = $derived.by(() => {
    const unread = activeItems.filter((item) => !item.read_state);
    if (filter === "upcoming") {
      return unread.filter(isUpcomingItem);
    }
    if (filter === "graded") {
      return unread.filter((item) => {
        const type = normalizedType(item);
        return type === "graded" || type === "submission";
      });
    }
    if (filter === "announcements") {
      return unread.filter((item) => normalizedType(item) === "announcement");
    }
    return unread;
  });

  let inboxCards = $derived(
    filteredSource.map((item) => {
      const type = normalizedType(item);
      return {
        item,
        key: itemKey(item),
        meta: typeStyle(item.type),
        time: formatTime(item.timestamp),
        messageText: plainText(item.message),
        grade:
          type === "graded" || type === "submission"
            ? item.grade || (item.score != null ? String(item.score) : null)
            : null,
      };
    }),
  );

  let detailCard = $derived.by(() => {
    if (openItemKey === null) return null;
    const card = inboxCards.find((candidate) => candidate.key === openItemKey);
    if (!card) return null;
    return {
      ...card,
      messageHtml: linkifyText(card.messageText),
    };
  });

  let allRead = $derived(
    activeItems.length > 0 && activeItems.every((item) => item.read_state),
  );

  let empty = $derived(emptyState(filter));
</script>

<svelte:window onkeydown={handleKeydown} />

<section class="inbox-panel">
  <header class="panel-header">
    <div class="header-left">
      <div class="panel-title">
        <h1 class="panel-title-text">Inbox</h1>
        <p class="panel-subtitle">Recent updates from your courses.</p>
      </div>
    </div>
    <div class="filters" role="group" aria-label="Filter inbox items">
      <button
        class={["filter-btn", { active: filter === "all" }]}
        aria-pressed={filter === "all"}
        onclick={() => (filter = "all")}
      >
        All
      </button>
      <button
        class={["filter-btn", { active: filter === "upcoming" }]}
        aria-pressed={filter === "upcoming"}
        onclick={() => (filter = "upcoming")}
      >
        Upcoming
      </button>
      <button
        class={["filter-btn", { active: filter === "graded" }]}
        aria-pressed={filter === "graded"}
        onclick={() => (filter = "graded")}
      >
        Graded
      </button>
      <button
        class={["filter-btn", { active: filter === "announcements" }]}
        aria-pressed={filter === "announcements"}
        onclick={() => (filter = "announcements")}
      >
        Announcements
      </button>
      <RefreshButton onRefresh={handleRefresh} inline disabled={loading || refreshing} />
    </div>
  </header>

  {#if loading && inboxItems === null}
    <div class="list" aria-busy="true" role="status" aria-label="Loading inbox">
      {#each [0, 1, 2, 3] as idx (idx)}
        <div class="card-skeleton" aria-hidden="true">
          <div class="skeleton-row">
            <div class="skeleton-pill"></div>
            <div class="skeleton-time"></div>
          </div>
          <div class="skeleton-line"></div>
          <div class="skeleton-line medium"></div>
        </div>
      {/each}
    </div>
  {:else}
    {#if errorMsg}
      {#if inboxItems === null}
        <div class="state-message error" role="alert">
          <p>{errorMsg}</p>
          <button class="retry-btn" onclick={load} disabled={loading}>Try again</button>
        </div>
      {:else}
        <div class="refresh-error" role="alert">
          <p>{errorMsg}</p>
          <button class="retry-btn" onclick={handleRefresh} disabled={refreshing}>
            Try again
          </button>
        </div>
      {/if}
    {/if}

    {#if inboxItems !== null}
      {#if allRead}
        <div class="empty">
          <div class="empty-icon" aria-hidden="true">
            <SleepingSquareLinear size={44} />
          </div>
          <p class="empty-title">All caught up!</p>
          <p class="empty-subtitle">
            Everything's up to date. Go grab a cup of coffee.
          </p>
        </div>
      {:else if inboxCards.length === 0}
        <div class="empty">
          <div class="empty-icon" aria-hidden="true">
            <SleepingSquareLinear size={44} />
          </div>
          <p class="empty-title">{empty.title}</p>
          <p class="empty-subtitle">{empty.subtitle}</p>
        </div>
      {:else}
        <div class="list" aria-busy={refreshing}>
          {#each inboxCards as { item, meta, messageText, grade, key } (key)}
            <button class="card unread" onclick={() => openDetail(item)}>
              <div class="card-top">
                <div class="card-top-left">
                  <span class="unread-dot" aria-label="Unread"></span>
                  <span
                    class="type-icon"
                    style="color: {meta.color}"
                    title={meta.label}
                    role="img"
                    aria-label={meta.label}
                  >
                    <meta.icon size={16} />
                  </span>
                  <h3 class="card-name">{item.title}</h3>
                </div>
                {#if grade}
                  <span class="grade-badge" aria-label="Grade {grade}">
                    {grade}
                  </span>
                {/if}
              </div>
              {#if messageText}
                <p class="card-message">{messageText}</p>
              {/if}
              <div class="card-footer">
                <span class="card-cta">View details</span>
                <span class="card-arrow" aria-hidden="true">
                  <ArrowRightLinear size={14} />
                </span>
              </div>
            </button>
          {/each}
        </div>
      {/if}
    {/if}
  {/if}

  {#if detailCard}
    <div class="detail-backdrop" onclick={closeDetail} aria-hidden="true"></div>
    <div
      class="detail-panel"
      role="dialog"
      aria-modal="true"
      aria-labelledby="inbox-detail-title"
    >
      <header class="detail-header">
        <div class="detail-heading">
          <span class="unread-dot" aria-label="Unread"></span>
          <span
            class="type-icon"
            style="color: {detailCard.meta.color}"
            title={detailCard.meta.label}
            role="img"
            aria-label={detailCard.meta.label}
          >
            <detailCard.meta.icon size={18} />
          </span>
          <div class="detail-heading-text">
            <div class="detail-title-wrapper">
              <h2 id="inbox-detail-title" class="detail-title">
                {detailCard.item.title}
              </h2>
              {#if detailCard.grade}
                <span
                  class="grade-badge detail-grade"
                  aria-label="Grade {detailCard.grade}"
                >
                  {detailCard.grade}
                </span>
              {/if}
            </div>
            {#if detailCard.time}
              <p class="detail-date">{detailCard.time}</p>
            {/if}
          </div>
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
        <div class="message-section">
          <h3 class="section-label">Message</h3>
          {#if detailCard.messageText}
            <!-- svelte-ignore a11y_click_events_have_key_events -->
            <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
            <p class="detail-message" onclick={handleMessageClick}>
              {@html detailCard.messageHtml}
            </p>
          {:else}
            <p class="detail-message muted">No additional message provided.</p>
          {/if}
        </div>
      </div>

      {#if detailCard.item.html_url}
        <footer class="detail-footer">
          <button
            class="detail-link-btn"
            onclick={() => openExternalURL(detailCard.item.html_url!)}
          >
            <SquareTopDownLinear size={15} />
            Open in Canvas
          </button>
        </footer>
      {/if}
    </div>
  {/if}

</section>

<style>
  .inbox-panel {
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

  .filters {
    display: flex;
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
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    margin: 0;
    padding: 1.25rem 1.5rem 1.75rem;
    overflow: auto;
    flex: 1;
  }

  .card {
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
    width: 100%;
    padding: 0.95rem 1.1rem;
    text-align: left;
    background: #0f131b;
    border: 1px solid var(--border);
    border-radius: 10px;
    cursor: pointer;
    transition:
      border-color 0.18s ease,
      background-color 0.18s ease,
      transform 0.18s ease;
    min-width: 0;
  }

  .card:focus-visible {
    outline: none;
    border-color: var(--accent);
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .card:hover {
    border-color: #3a4659;
    background: #131823;
    transform: translateY(-1px);
  }

  .card.unread {
    border-left: 3px solid var(--accent);
  }

  .card-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
  }

  .card-top-left {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-width: 0;
    flex: 1;
  }

  .unread-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--accent);
    flex-shrink: 0;
  }

  .type-icon {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
  }

  .card-name {
    margin: 0;
    font-size: 0.95rem;
    font-weight: 600;
    line-height: 1.35;
    color: var(--text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .card-message {
    margin: 0;
    font-size: 0.825rem;
    line-height: 1.5;
    color: var(--text-muted);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .card-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 0.5rem;
    padding-top: 0.35rem;
    font-size: 0.78rem;
    font-weight: 500;
    color: var(--text-muted);
    transition: color 0.18s ease;
  }

  .card:hover .card-footer {
    color: var(--text);
  }

  .card-arrow {
    display: inline-flex;
    align-items: center;
    transition:
      transform 0.18s ease,
      color 0.18s ease;
  }

  .card:hover .card-arrow {
    color: var(--accent-hover);
    transform: translateX(3px);
  }

  .grade-badge {
    display: inline-flex;
    align-items: center;
    background: var(--success);
    color: #051015;
    font-size: 0.68rem;
    font-weight: 700;
    padding: 0.125rem 0.5rem;
    border-radius: 999px;
    white-space: nowrap;
    flex-shrink: 0;
  }

  .grade-badge.detail-grade {
    font-size: 0.72rem;
    padding: 0.15rem 0.55rem;
  }

  .card-skeleton {
    display: flex;
    flex-direction: column;
    gap: 0.55rem;
    padding: 0.95rem 1.1rem;
    border: 1px solid var(--border);
    border-radius: 10px;
    background: #0f131b;
  }

  .skeleton-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .skeleton-pill {
    width: 84px;
    height: 18px;
    border-radius: 999px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-time {
    width: 110px;
    height: 10px;
    border-radius: 4px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-line {
    height: 12px;
    border-radius: 4px;
    background: #1a212e;
    animation: pulse 1.4s ease-in-out infinite;
  }

  .skeleton-line.medium {
    width: 72%;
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
    align-items: center;
    gap: 0.55rem;
    min-width: 0;
  }

  .detail-heading-text {
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
    min-width: 0;
  }

  .detail-title-wrapper {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    min-width: 0;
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
    justify-content: flex-start;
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
    .card,
    .card-footer,
    .card-arrow,
    .filter-btn,
    .detail-link-btn {
      transition: none;
    }

    .card:hover,
    .card:hover .card-arrow {
      transform: none;
    }

    .skeleton-pill,
    .skeleton-time,
    .skeleton-line {
      animation: none;
    }
  }

  @media (max-width: 640px) {
    .panel-header {
      padding: 0.625rem 1rem;
      flex-wrap: wrap;
      gap: 0.625rem;
    }

    .list {
      padding: 1rem;
    }

    .filters {
      gap: 0.25rem;
    }

    .filter-btn {
      padding: 0.25rem 0.625rem;
      font-size: 0.75rem;
    }
  }
</style>
