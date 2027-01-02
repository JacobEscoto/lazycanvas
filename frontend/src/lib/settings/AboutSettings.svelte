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
  import {
    getLocale,
    interpolate,
    translations,
  } from "../i18n/index.svelte.ts";

  const tr = $derived(translations[getLocale()]);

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
          toast.info(
            interpolate(tr.about.updateAvailable, {
              version: info.latest_version,
            }),
            0,
            {
              label: tr.about.install,
              onClick: () => installUpdate(),
            },
          );
        } else {
          toast.info(
            interpolate(tr.about.updateAvailable, {
              version: info.latest_version,
            }),
            0,
            info.release_url
              ? {
                  label: tr.about.viewRelease,
                  onClick: () => openExternalURL(info.release_url),
                }
              : undefined,
          );
        }
      } else if (info) {
        toast.success(tr.about.upToDate);
      }
    } catch {
      toast.error(tr.about.checkFailed);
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
          interpolate(tr.about.launchingInstaller, {
            version: res.new_version,
          }),
          0,
        );
      } else {
        updateReady = true;
        toast.success(
          interpolate(tr.about.updatedRestart, {
            version: res?.new_version ?? updateInfo?.latest_version ?? "",
          }),
          0,
        );
      }
    } catch (err) {
      toast.error(formatError(err, tr.about.installFailed));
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
      {interpolate(tr.about.version, {
        version: updateInfo?.current_version || currentVersion || "—",
      })}
    </p>
    <p>{tr.about.license}</p>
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
      {tr.about.writtenBy}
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
        {checkingUpdates ? tr.about.checking : tr.about.checkForUpdates}
      </button>

      {#if updateReady}
        <span class="text-emerald-400">{tr.about.restartToApply}</span>
      {:else if updateInfo?.update_available && updateInfo.can_auto_update}
        <button
          type="button"
          onclick={installUpdate}
          disabled={installingUpdate}
          class="cursor-pointer text-primary underline-offset-4 hover:underline disabled:cursor-not-allowed disabled:opacity-50"
        >
          {#if installingUpdate}
            {downloadPercent != null && downloadPercent > 0
              ? interpolate(tr.about.installingPercent, {
                  percent: downloadPercent,
                })
              : tr.about.installing}
          {:else}
            {interpolate(tr.about.installVersion, {
              version: updateInfo.latest_version,
            })}
          {/if}
        </button>
      {:else if updateInfo?.update_available && updateInfo.release_url}
        <button
          type="button"
          onclick={() => openExternalURL(updateInfo!.release_url)}
          class="inline-flex cursor-pointer items-center gap-1 text-primary underline-offset-4 hover:underline"
        >
          <span>{interpolate(tr.about.viewVersion, {
              version: updateInfo.latest_version,
            })}</span>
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
      {tr.about.footer}
    </p>
  </div>
</div>
