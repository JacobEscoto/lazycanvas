<script lang="ts">
  import { LinkRoundLinear } from "@icons-d2/svelte";
  type Section = "courses" | "inbox" | "calendar";

  let {
    section,
    onConfigure,
  }: {
    section: Section;
    onConfigure?: () => void;
  } = $props();

  const messages: Record<Section, { title: string; description: string }> = {
    courses: {
      title: "Connect Canvas to see your courses.",
      description:
        "Your courses and assignments will appear here once a Canvas connection is set up.",
    },
    inbox: {
      title: "Connect Canvas to open your inbox.",
      description:
        "Set up your account to see announcements, grades, and upcoming work from Canvas.",
    },
    calendar: {
      title: "Connect Canvas to see your calendar.",
      description:
        "Your upcoming course events will appear here after you connect your Canvas account.",
    },
  };

  let message = $derived(messages[section]);
</script>

<section class="setup-state" aria-labelledby="setup-title">
  <div class="setup-copy">
    <div class="setup-icon" aria-hidden="true">
      <LinkRoundLinear size={32} />
    </div>
    <h1 id="setup-title">{message.title}</h1>
    <p>{message.description}</p>
    <button class="setup-action" type="button" onclick={onConfigure}>
      Configure Canvas
    </button>
  </div>
</section>

<style>
  .setup-state {
    display: flex;
    align-items: center;
    justify-content: center;
    min-height: 100%;
    padding: clamp(2rem, 7vw, 5rem);
    color: var(--text);
    text-align: center;
  }

  .setup-copy {
    width: min(100%, 34rem);
    margin-inline: auto;
  }

  .setup-icon {
    display: flex;
    justify-content: center;
    margin-bottom: 1.25rem;
    color: var(--accent);
  }

  h1 {
    margin: 0;
    font-size: clamp(1.35rem, 2vw, 1.75rem);
    font-weight: 600;
    line-height: 1.25;
    letter-spacing: -0.025em;
  }

  p {
    max-width: 30rem;
    margin: 0.75rem auto 1.5rem;
    color: var(--text-muted);
    font-size: 0.95rem;
    line-height: 1.55;
  }

  .setup-action {
    min-height: 44px;
    padding: 0.625rem 1rem;
    border: 1px solid var(--accent);
    border-radius: var(--radius);
    background: var(--accent);
    color: #fff;
    font: inherit;
    font-size: 0.875rem;
    font-weight: 600;
    cursor: pointer;
  }

  .setup-action:hover {
    background: var(--accent-hover);
    border-color: var(--accent-hover);
  }

  .setup-action:focus-visible {
    outline: 2px solid var(--text);
    outline-offset: 3px;
  }

  @media (max-width: 640px) {
    .setup-state {
      padding: 2rem 1.25rem;
    }
  }
</style>
