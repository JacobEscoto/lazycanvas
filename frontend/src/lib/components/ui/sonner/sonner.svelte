<script lang="ts">
  import {
    Toaster as Sonner,
    type ToasterProps as SonnerProps,
  } from "svelte-sonner";
  import {
    CheckCircleLinear,
    CloseCircleLinear,
    DangerTriangleLinear,
    InfoCircleLinear,
    LoaderLinear,
  } from "@icons-d2/svelte";
  let { ...restProps }: SonnerProps = $props();
</script>

<Sonner
  theme="dark"
  position="top-center"
  class="toaster group"
  style="--normal-bg: var(--panel); --normal-text: var(--text); --normal-border: var(--border); --success-bg: var(--panel); --success-text: var(--text); --success-border: var(--border); --error-bg: var(--panel); --error-text: var(--text); --error-border: var(--border); --info-bg: var(--panel); --info-text: var(--text); --info-border: var(--border); --warning-bg: var(--panel); --warning-text: var(--text); --warning-border: var(--border); --border-radius: var(--radius);"
  toastOptions={{
    classes: {
      toast: "cn-toast",
    },
  }}
  {...restProps}
>
  {#snippet loadingIcon()}
    <LoaderLinear class="size-4 animate-spin text-muted-foreground" />
  {/snippet}
  {#snippet successIcon()}
    <CheckCircleLinear size={16} color="var(--success)" />
  {/snippet}
  {#snippet errorIcon()}
    <CloseCircleLinear size={16} color="var(--error)" />
  {/snippet}
  {#snippet infoIcon()}
    <InfoCircleLinear size={16} color="#60a5fa" />
  {/snippet}
  {#snippet warningIcon()}
    <DangerTriangleLinear size={16} color="#fbbf24" />
  {/snippet}
</Sonner>
