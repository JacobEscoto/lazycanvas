<script lang="ts">
  import { onMount } from "svelte";
  import { Events } from "@wailsio/runtime";
  import { SquareTopDownLinear } from "@icons-d2/svelte";
  import { UpdateService } from "../../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import type { Info as UpdateInfo } from "../../../bindings/github.com/JacobEscoto/lazycanvas/internal/updater/models";
  import { formatError } from "../errors";
  import { openExternalURL } from "../url";
  import { toast } from "../toast.svelte.ts";
  import AppIcon from "../AppIcon.svelte";

  const PROFILE_URL = "https://github.com/JacobEscoto";
  const REPO_URL = "https://github.com/JacobEscoto/lazycanvas";

  let currentVersion = $state("");
  let checkingUpdates = $state(false);
  let installingUpdate = $state(false);
  let downloadPercent = $state<number | null>(null);
  let updateReady = $state(false);
  let updateInfo = $state<UpdateInfo | null>(null);

  onMount(() => {
    UpdateService.GetCurrentVersion()
      .then((v) => {
        currentVersion = v;
      })
      .catch(() => {});

    const off = Events.On("updater:download-progress", (ev: any) => {
      const data = ev?.data?.[0] ?? ev?.data ?? ev;
      if (typeof data?.percent === "number") {
        downloadPercent = data.percent;
      }
    });

    return () => {
      off?.();
    };
  });

  async function checkForUpdates() {
    checkingUpdates = true;
    try {
      const info = await UpdateService.CheckForUpdates(true);
      updateInfo = info;
      if (info?.current_version) {
        currentVersion = info.current_version;
      }
      if (info?.update_available) {
        if (info.can_auto_update) {
          toast.info(`Update available: ${info.latest_version}`, 0, {
            label: "Install",
            onClick: () => installUpdate(),
          });
        } else {
          toast.info(
            `Update available: ${info.latest_version}`,
            0,
            info.release_url
              ? {
                  label: "View release",
                  onClick: () => openExternalURL(info.release_url),
                }
              : undefined,
          );
        }
      } else if (info) {
        toast.success("You are up to date.");
      }
    } catch {
      toast.error("Failed to check for updates.");
    } finally {
      checkingUpdates = false;
    }
  }

  async function installUpdate() {
    if (installingUpdate) return;
    installingUpdate = true;
    downloadPercent = 0;
    try {
      const res = await UpdateService.ApplyUpdate();
      if (res?.installer_launched) {
        toast.success(
          `Launching ${res.new_version} installer. LazyCanvas will close shortly.`,
          0,
        );
      } else {
        updateReady = true;
        toast.success(
          `Updated to ${res?.new_version ?? updateInfo?.latest_version}. Restart LazyCanvas to apply.`,
          0,
        );
      }
    } catch (err) {
      toast.error(formatError(err, "Failed to install update."));
    } finally {
      installingUpdate = false;
      downloadPercent = null;
    }
  }
</script>

<div
  class="flex h-full min-h-90 flex-col items-center justify-center gap-6 px-6 text-center"
>
  <div class="flex flex-col items-center gap-2 text-sm text-muted-foreground">
    <p class="tabular-nums text-foreground/85">
      Version {updateInfo?.current_version || currentVersion || "—"}
    </p>
    <p>Released under the GPL-v3 License</p>
  </div>

  <div
    class="flex items-center gap-3 select-none text-muted-foreground/25"
    aria-hidden="true"
  >
    <AppIcon size={40} monochromatic />
    <span class="text-2xl font-bold">LazyCanvas</span>
  </div>

  <div class="flex max-w-md flex-col items-center gap-3">
    <p class="text-xs leading-relaxed text-muted-foreground">
      Written by
      <button
        type="button"
        onclick={() => openExternalURL(PROFILE_URL)}
        class="cursor-pointer text-foreground/85 underline-offset-4 transition-colors hover:text-foreground hover:underline"
      >
        JacobEscoto
      </button>
    </p>

    <div class="mt-1 flex flex-wrap items-center justify-center gap-4 text-xs">
      <button
        type="button"
        onclick={checkForUpdates}
        disabled={checkingUpdates || installingUpdate}
        class="cursor-pointer text-muted-foreground underline-offset-4 transition-colors hover:text-foreground hover:underline disabled:cursor-not-allowed disabled:opacity-50"
      >
        {checkingUpdates ? "Checking…" : "Check for updates"}
      </button>

      {#if updateReady}
        <span class="text-emerald-400">Restart to apply update</span>
      {:else if updateInfo?.update_available && updateInfo.can_auto_update}
        <button
          type="button"
          onclick={installUpdate}
          disabled={installingUpdate}
          class="cursor-pointer text-primary underline-offset-4 hover:underline disabled:cursor-not-allowed disabled:opacity-50"
        >
          {#if installingUpdate}
            {downloadPercent != null && downloadPercent > 0
              ? `Installing… ${downloadPercent}%`
              : "Installing…"}
          {:else}
            Install {updateInfo.latest_version}
          {/if}
        </button>
      {:else if updateInfo?.update_available && updateInfo.release_url}
        <button
          type="button"
          onclick={() => openExternalURL(updateInfo!.release_url)}
          class="inline-flex cursor-pointer items-center gap-1 text-primary underline-offset-4 hover:underline"
        >
          <span>View {updateInfo.latest_version}</span>
          <SquareTopDownLinear size={12} aria-hidden="true" />
        </button>
      {/if}

      <button
        type="button"
        onclick={() => openExternalURL(REPO_URL)}
        class="inline-flex cursor-pointer items-center gap-1 text-muted-foreground underline-offset-4 transition-colors hover:text-foreground hover:underline"
      >
        <span>GitHub</span>
        <SquareTopDownLinear size={12} aria-hidden="true" />
      </button>
    </div>

    <p class="mt-2 text-[11px] text-muted-foreground/60">
      © 2026 JacobEscoto. LazyCanvas is an independent, unofficial client for
      Canvas LMS.
    </p>
  </div>
</div>
