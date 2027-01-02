<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import {
    PresentationGraphLinear,
    FileSpreadsheetLinear,
    FileCodeLinear,
    FileZipLinear,
    FileTextLinear,
    FileImageLinear,
    FilePlayLinear,
    FileLinear,
    FolderDotOpenLinear,
    DownloadMinimalisticLinear,
  } from "@icons-d2/svelte";
  import { ModulesService } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/services";
  import { Events } from "@wailsio/runtime";
  import type {
    Course,
    DownloadProgress,
    Module,
    ModuleFile,
  } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";
  import { formatError } from "./errors";
  import { toast } from "./toast.svelte.ts";
  import { Checkbox } from "$lib/components/ui/checkbox/index.js";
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
    course: Course;
    onRefreshReady?: (
      refresh: (() => Promise<void>) | null,
      disabled: boolean,
    ) => void;
  } = $props();

  let modules = $state<Module[]>([]);
  let expandedModules = $state<Set<number>>(new Set());
  let loading = $state(true);
  let refreshing = $state(false);
  let hasLoaded = $state(false);
  let loadFailed = $state(false);
  let selectedIds = $state<Set<number>>(new Set());
  let downloading = $state(false);
  let choosingFolder = $state(false);
  let organizeByModule = $state(true);

  let downloadTotal = $state(0);
  let downloadDone = $state(0);
  let downloadPercent = $derived(
    downloadTotal > 0
      ? Math.min(100, Math.round((downloadDone / downloadTotal) * 100))
      : 0,
  );

  function cleanModules(data: (Module | null)[] | null): Module[] {
    return (data ?? [])
      .filter((module): module is Module => module !== null)
      .sort((a, b) => a.position - b.position);
  }

  function moduleFiles(module: Module): ModuleFile[] {
    return (module.files ?? []).filter(
      (file): file is ModuleFile => file !== null,
    );
  }

  async function load() {
    loading = true;
    loadFailed = false;
    try {
      modules = cleanModules(await ModulesService.GetModules(course.id));
      hasLoaded = true;
      selectedIds = new Set();
      expandedModules = new Set(modules.length > 0 ? [modules[0].id] : []);
    } catch (err) {
      loadFailed = true;
      toast.error(formatError(err, tr.courseFiles.loadFailed));
    } finally {
      loading = false;
    }
  }

  onMount(load);

  onMount(() => {
    const off = Events.On("modules:download-progress", (event) => {
      const p = event.data as DownloadProgress | undefined;
      if (!p || !downloading || choosingFolder) return;
      if (p.status === "completed" || p.status === "failed") {
        downloadDone += 1;
      }
    });
    return off;
  });

  async function handleRefresh() {
    refreshing = true;
    try {
      modules = cleanModules(await ModulesService.RefreshModules(course.id));
      hasLoaded = true;
      loadFailed = false;
      selectedIds = new Set();
      expandedModules = new Set(modules.length > 0 ? [modules[0].id] : []);
    } catch (err) {
      toast.error(formatError(err, tr.courseFiles.refreshFailed));
    } finally {
      refreshing = false;
    }
  }

  $effect(() => {
    onRefreshReady?.(handleRefresh, loading || refreshing || downloading);
  });

  onDestroy(() => onRefreshReady?.(null, true));

  function allFiles(): ModuleFile[] {
    return modules.flatMap(moduleFiles).filter((file) => file.downloadable);
  }

  let hasFiles = $derived(
    modules.some((module) => moduleFiles(module).length > 0),
  );

  let selectedFiles = $derived(
    allFiles().filter((file) => selectedIds.has(file.id)),
  );

  let selectedSize = $derived(
    selectedFiles.reduce((total, file) => total + (file.size ?? 0), 0),
  );

  let allSelected = $derived(
    allFiles().length > 0 &&
      allFiles().every((file) => selectedIds.has(file.id)),
  );

  function toggleFile(file: ModuleFile) {
    const next = new Set(selectedIds);
    if (next.has(file.id)) next.delete(file.id);
    else next.add(file.id);
    selectedIds = next;
  }

  function toggleModuleExpansion(module: Module) {
    const next = new Set(expandedModules);
    if (next.has(module.id)) next.delete(module.id);
    else next.add(module.id);
    expandedModules = next;
  }

  function toggleModule(module: Module) {
    const files = moduleFiles(module).filter((file) => file.downloadable);
    if (files.length === 0) return;

    const next = new Set(selectedIds);
    const everySelected = files.every((file) => next.has(file.id));
    for (const file of files) {
      if (everySelected) next.delete(file.id);
      else next.add(file.id);
    }
    selectedIds = next;
  }

  function moduleSelected(module: Module): boolean {
    const files = moduleFiles(module).filter((file) => file.downloadable);
    return files.length > 0 && files.every((file) => selectedIds.has(file.id));
  }

  function modulePartial(module: Module): boolean {
    const files = moduleFiles(module).filter((file) => file.downloadable);
    if (files.length === 0) return false;
    const count = files.filter((file) => selectedIds.has(file.id)).length;
    return count > 0 && count < files.length;
  }

  function toggleAll() {
    if (allSelected) {
      selectedIds = new Set();
    } else {
      selectedIds = new Set(allFiles().map((file) => file.id));
    }
  }

  async function download() {
    if (selectedFiles.length === 0 || downloading) return;

    const filesToDownload = [...selectedFiles];
    downloading = true;
    choosingFolder = true;

    try {
      const targetDir = await ModulesService.SelectDownloadDir();
      if (!targetDir) return;

      choosingFolder = false;
      downloadTotal = filesToDownload.length;
      downloadDone = 0;
      const progress = await ModulesService.DownloadFiles(
        filesToDownload,
        targetDir,
        organizeByModule,
      );
      const failed = (progress ?? []).filter(
        (item) => item?.status === "failed",
      ).length;
      const completed = (progress ?? []).filter(
        (item) => item?.status === "completed",
      ).length;

      if (failed > 0) {
        toast.error(
          failed === 1
            ? tr.courseFiles.fileFailed
            : interpolate(tr.courseFiles.filesFailed, { count: failed }),
        );
      } else {
        toast.success(
          completed === 1
            ? tr.courseFiles.fileDownloaded
            : interpolate(tr.courseFiles.filesDownloaded, {
                count: completed,
              }),
        );
      }
    } catch (err) {
      toast.error(
        formatError(
          err,
          choosingFolder
            ? tr.courseFiles.chooseFolderFailed
            : tr.courseFiles.downloadFailed,
        ),
      );
    } finally {
      choosingFolder = false;
      downloading = false;
      downloadTotal = 0;
      downloadDone = 0;
    }
  }

  function formatSize(bytes: number): string {
    if (!bytes) return "0 B";
    const units = ["B", "KB", "MB", "GB", "TB"];
    const index = Math.min(
      Math.floor(Math.log(bytes) / Math.log(1024)),
      units.length - 1,
    );
    const value = bytes / 1024 ** index;
    return `${value >= 10 || index === 0 ? value.toFixed(0) : value.toFixed(1)} ${units[index]}`;
  }

  type FileIconComponent = typeof FileLinear;

  function fileExtension(file: ModuleFile): string {
    const name = file.display_name || file.title;
    const dot = name.lastIndexOf(".");
    return dot > -1
      ? name
          .slice(dot + 1)
          .toUpperCase()
          .replace(/[^A-Z0-9]/g, "")
      : tr.courseFiles.defaultExtension;
  }

  function fileIcon(file: ModuleFile): FileIconComponent {
    const extension = fileExtension(file).toLowerCase();
    const mime = (file.content_type || "").toLowerCase();

    if (["ppt", "pptx", "pps", "ppsx"].includes(extension))
      return PresentationGraphLinear;
    if (["xls", "xlsx", "xlsm", "xlsb", "csv", "ods"].includes(extension))
      return FileSpreadsheetLinear;
    if (
      [
        "js",
        "jsx",
        "ts",
        "tsx",
        "html",
        "htm",
        "css",
        "scss",
        "json",
        "xml",
        "yaml",
        "yml",
        "py",
        "rb",
        "php",
        "java",
        "c",
        "cpp",
        "h",
        "hpp",
        "cs",
        "go",
        "rs",
        "swift",
        "kt",
        "kts",
        "sql",
        "sh",
        "bash",
        "zsh",
        "md",
        "txt",
      ].includes(extension) ||
      mime.includes("javascript") ||
      mime.includes("json") ||
      mime.includes("text/x-")
    )
      return FileCodeLinear;
    if (
      ["zip", "rar", "7z", "tar", "gz", "bz2", "tgz"].includes(extension) ||
      mime.includes("zip") ||
      mime.includes("compressed")
    )
      return FileZipLinear;
    if (
      ["doc", "docx", "odt", "rtf", "pdf"].includes(extension) ||
      mime === "application/pdf"
    )
      return FileTextLinear;
    if (
      [
        "jpg",
        "jpeg",
        "png",
        "gif",
        "webp",
        "bmp",
        "svg",
        "tiff",
        "tif",
        "heic",
      ].includes(extension) ||
      mime.startsWith("image/")
    )
      return FileImageLinear;
    if (
      [
        "mp4",
        "mov",
        "avi",
        "mkv",
        "webm",
        "m4v",
        "mp3",
        "wav",
        "m4a",
        "aac",
        "ogg",
        "flac",
      ].includes(extension) ||
      mime.startsWith("video/") ||
      mime.startsWith("audio/")
    )
      return FilePlayLinear;

    return FileLinear;
  }

  function fileCard(file: ModuleFile) {
    return {
      file,
      icon: fileIcon(file),
      extension: fileExtension(file),
    };
  }
</script>

<section class="files-panel">
  <div class="files-content">
    {#if loading}
      <div
        class="modules-list"
        aria-busy="true"
        role="status"
        aria-label={tr.courseFiles.loading}
      >
        {#each [0, 1, 2] as modIdx (modIdx)}
          <div class="module" aria-hidden="true">
            <div class="module-header">
              <div class="module-check">
                <Skeleton class="size-4 rounded-[4px]" />
                <Skeleton class="h-3.5 w-44" />
              </div>
              <Skeleton class="h-3 w-12" />
            </div>
            {#if modIdx === 0}
              <div class="file-list">
                {#each [0, 1, 2] as fileIdx (fileIdx)}
                  <div class="file-entry">
                    <div class="file-row">
                      <Skeleton class="size-4 rounded-[4px]" />
                      <Skeleton class="size-9 rounded-md" />
                      <Skeleton class="h-3.5 w-[55%]" />
                      <Skeleton class="h-3 w-12" />
                    </div>
                  </div>
                {/each}
              </div>
            {/if}
          </div>
        {/each}
      </div>
    {:else if loadFailed && !hasLoaded}
      <div class="content-state">
        <button class="retry-btn" onclick={load}>{tr.courseFiles.tryAgain}</button>
      </div>
    {:else if !hasFiles}
      <div class="empty-state">
        <div class="empty-icon" aria-hidden="true">
          <FolderDotOpenLinear size={44} />
        </div>
        <p class="empty-title">{tr.courseFiles.emptyTitle}</p>
        <p class="empty-subtitle">
          {tr.courseFiles.emptySubtitle}
        </p>
      </div>
    {:else}
      <ul class="modules-list">
        {#each modules as module (module.id)}
          <li class="module">
            <div class="module-header">
              <div class="module-check">
                <div class="module-select">
                  <Checkbox
                    checked={moduleSelected(module)}
                    indeterminate={modulePartial(module)}
                    onCheckedChange={() => toggleModule(module)}
                    disabled={moduleFiles(module).filter(
                      (file) => file.downloadable,
                    ).length === 0}
                    aria-label={interpolate(tr.courseFiles.selectAllInModule, { name: module.name })}
                  />
                </div>
                <button
                  class="module-toggle"
                  type="button"
                  onclick={() => toggleModuleExpansion(module)}
                  aria-expanded={expandedModules.has(module.id)}
                  aria-label={interpolate(
                    expandedModules.has(module.id)
                      ? tr.courseFiles.collapseModule
                      : tr.courseFiles.expandModule,
                    { name: module.name },
                  )}
                >
                  <span
                    class={expandedModules.has(module.id)
                      ? "module-chevron open"
                      : "module-chevron"}
                    aria-hidden="true"
                  >
                    <svg
                      width="14"
                      height="14"
                      viewBox="0 0 24 24"
                      fill="none"
                      stroke="currentColor"
                      stroke-width="1.7"
                      stroke-linecap="round"
                      stroke-linejoin="round"
                    >
                      <path d="M9 6l6 6-6 6" />
                    </svg>
                  </span>
                  <span class="module-name">{module.name}</span>
                </button>
              </div>
              <span class="module-count">
                {interpolate(
                  moduleFiles(module).length === 1
                    ? tr.courseFiles.fileCount
                    : tr.courseFiles.filesCount,
                  { count: moduleFiles(module).length },
                )}
              </span>
            </div>

            {#if expandedModules.has(module.id) && moduleFiles(module).length === 0}
              <p class="module-empty">{tr.courseFiles.noDownloadableFiles}</p>
            {:else if expandedModules.has(module.id)}
              <ul class="file-list">
                {#each moduleFiles(module).map(fileCard) as card (card.file.id)}
                  <li class="file-entry">
                    <label class="file-row">
                      <Checkbox
                        checked={selectedIds.has(card.file.id)}
                        onCheckedChange={() => toggleFile(card.file)}
                        disabled={!card.file.downloadable}
                      />
                      <span
                        class="file-kind"
                        title={card.file.content_type || card.extension}
                      >
                        <card.icon size={20} />
                        <span class="file-extension">{card.extension}</span>
                      </span>
                      <span class="file-info">
                        <span class="file-name">
                          {card.file.display_name || card.file.title}
                        </span>
                        {#if card.file.error}
                          <span class="file-error">{card.file.error}</span>
                        {/if}
                      </span>
                      <span class="file-size">
                        {formatSize(card.file.size)}
                      </span>
                    </label>
                  </li>
                {/each}
              </ul>
            {/if}
          </li>
        {/each}
      </ul>
    {/if}
  </div>

  {#if hasFiles}
    {#if downloading && !choosingFolder && downloadTotal > 0}
      <div class="download-progress" aria-live="polite">
        <div
          class="progress-track"
          role="progressbar"
          aria-valuemin="0"
          aria-valuemax={downloadTotal}
          aria-valuenow={downloadDone}
        >
          <div class="progress-fill" style="width: {downloadPercent}%"></div>
        </div>
        <span class="progress-label">{downloadDone / downloadTotal}</span>
      </div>
    {/if}
    <footer class="download-bar">
      <div class="selection-controls">
        <label class="select-all">
          <Checkbox
            checked={allSelected}
            indeterminate={selectedFiles.length > 0 && !allSelected}
            onCheckedChange={toggleAll}
            disabled={allFiles().length === 0}
          />
          <span>{tr.courseFiles.selectAll}</span>
        </label>
        <label class="organize-toggle">
          <Checkbox bind:checked={organizeByModule} />
          <span>{tr.courseFiles.byModule}</span>
        </label>
        <span class="selection-count">
          {interpolate(tr.courseFiles.selectionSummary, {
            count: selectedFiles.length,
            size: formatSize(selectedSize),
          })}
        </span>
      </div>

      <div class="download-actions">
        <button
          class={selectedFiles.length > 0
            ? "download-btn active"
            : "download-btn"}
          type="button"
          onclick={download}
          disabled={selectedFiles.length === 0 || downloading}
        >
          <DownloadMinimalisticLinear size={17} />
          <span>
            {choosingFolder
              ? tr.courseFiles.chooseFolder
              : downloading
                ? tr.courseFiles.downloading
                : tr.courseFiles.download}
          </span>
        </button>
      </div>
    </footer>
  {/if}
</section>

<style>
  .files-panel {
    position: relative;
    display: flex;
    flex-direction: column;
    height: 100%;
    min-height: 0;
  }

  .select-all,
  .module-check,
  .module-select,
  .file-row,
  .organize-toggle {
    display: flex;
    align-items: center;
    cursor: pointer;
  }

  .selection-controls {
    display: flex;
    align-items: center;
    gap: 0.875rem;
    min-width: 0;
  }

  .select-all,
  .organize-toggle {
    gap: 0.5rem;
    min-block-size: 44px;
    white-space: nowrap;
  }

  .module-select {
    align-self: stretch;
    justify-content: center;
    min-inline-size: 44px;
    min-block-size: 44px;
  }

  .selection-count {
    white-space: nowrap;
  }

  .selection-count,
  .module-count {
    color: var(--text-muted);
    font-size: 0.78rem;
    font-variant-numeric: tabular-nums;
  }

  .files-content {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    overflow: hidden;
  }

  .modules-list {
    flex: 1;
    min-height: 0;
    overflow: auto;
    margin: 0;
    padding: 0.5rem 1.5rem 1.75rem;
    list-style: none;
    scrollbar-width: none;
  }

  .modules-list::-webkit-scrollbar {
    display: none;
  }

  .module {
    padding-bottom: 0.25rem;
  }

  .module + .module {
    margin-top: 0.125rem;
  }

  .module-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    min-height: 4rem;
    border-bottom: 1px solid var(--border);
  }

  .module-check {
    gap: 0.625rem;
    min-width: 0;
  }

  .module-toggle {
    display: inline-flex;
    align-items: center;
    gap: 0.375rem;
    min-width: 0;
    padding: 0.375rem 0;
    border: none;
    background: transparent;
    color: var(--text);
    cursor: pointer;
  }

  .module-toggle:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .module-chevron {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    color: var(--text-muted);
    transition: transform 0.18s ease;
  }

  .module-chevron.open {
    transform: rotate(90deg);
  }

  .module-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 0.95rem;
    font-weight: 600;
  }

  .module-empty {
    margin: 0 0 0 1rem;
    padding: 0 0 0.875rem 0.75rem;
    border-inline-start: 1px solid var(--border);
    color: var(--text-muted);
    font-size: 0.78rem;
  }

  .file-list {
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
    margin-block: 0.5rem 0;
    margin-inline-start: 1rem;
    padding-inline-start: 0.75rem;
    border-inline-start: 1px solid var(--border);
    list-style: none;
  }

  .file-entry {
    min-width: 0;
  }

  .file-row {
    position: relative;
    display: grid;
    grid-template-columns: 16px 36px minmax(0, 1fr) auto;
    align-items: center;
    gap: 0.5rem;
    min-height: 4.25rem;
    margin-left: 0;
    padding: 0.625rem 0;
    border-bottom: 1px solid var(--border);
  }

  .file-row::before {
    position: absolute;
    inset-inline-start: -0.75rem;
    top: 50%;
    width: 0.75rem;
    border-block-start: 1px solid var(--border);
    content: "";
  }

  .file-row:hover {
    background: linear-gradient(
      90deg,
      rgba(255, 255, 255, 0.025),
      transparent 85%
    );
  }

  .file-row:focus-within {
    outline: 2px solid var(--accent);
    outline-offset: 4px;
  }

  .file-row:has([data-slot="checkbox"]:disabled) {
    opacity: 0.55;
  }

  .file-kind {
    display: inline-flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.125rem;
    min-width: 36px;
    min-height: 40px;
    color: var(--text-muted);
  }

  .file-extension {
    max-width: 36px;
    overflow: hidden;
    text-overflow: ellipsis;
    font-size: 0.56rem;
    font-weight: 700;
    letter-spacing: 0.03em;
    line-height: 1;
  }

  .file-info {
    display: flex;
    flex-direction: column;
    min-width: 0;
  }

  .file-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-size: 0.84rem;
    font-weight: 500;
  }

  .file-error {
    color: var(--error);
    font-size: 0.72rem;
  }

  .file-size {
    color: var(--text-muted);
    font-size: 0.78rem;
    font-variant-numeric: tabular-nums;
  }

  .content-state {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    color: var(--text-muted);
  }

  .empty-state {
    display: flex;
    flex: 1;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.625rem;
    padding: 2rem;
    text-align: center;
  }

  .empty-icon {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 44px;
    height: 44px;
    color: var(--text-muted);
    opacity: 0.55;
  }

  .empty-icon :global(svg) {
    width: 44px;
    height: 44px;
  }

  .empty-title {
    margin: 0;
    color: var(--text);
    font-size: 1rem;
    font-weight: 600;
  }

  .empty-subtitle {
    max-width: 28rem;
    margin: 0;
    color: var(--text-muted);
    font-size: 0.875rem;
    line-height: 1.5;
  }

  .retry-btn {
    border: 1px solid var(--border);
    background: var(--input);
    color: var(--text);
    border-radius: var(--radius);
    padding: 0.45rem 0.875rem;
  }

  .download-bar {
    position: relative;
    z-index: 11;
    display: flex;
    flex-shrink: 0;
    margin-top: auto;
    align-items: center;
    justify-content: space-between;
    gap: 0.875rem;
    min-height: 68px;
    padding: 0.75rem 1.5rem;
    border-top: 1px solid var(--border);
    background: var(--panel);
  }

  .download-actions {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .organize-toggle {
    color: var(--text-muted);
    font-size: 0.75rem;
  }

  .download-btn {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.45rem;
    min-width: 112px;
    min-height: 36px;
    padding: 0.5rem 0.875rem;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--input);
    color: var(--text);
    font-size: 0.82rem;
    font-weight: 500;
    cursor: pointer;
    white-space: nowrap;
  }

  .download-btn.active {
    border-color: var(--accent);
    background: rgba(227, 36, 52, 0.12);
    color: var(--accent-hover);
  }

  .download-btn:hover:not(:disabled) {
    border-color: var(--accent);
  }

  .download-btn:disabled {
    opacity: 0.45;
    cursor: default;
  }

  .download-btn:focus-visible,
  .retry-btn:focus-visible {
    outline: none;
    box-shadow: 0 0 0 3px rgba(227, 36, 52, 0.25);
  }

  .download-progress {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.5rem 1.5rem 0;
  }

  .progress-track {
    flex: 1;
    height: 4px;
    border-radius: 999px;
    background: var(--border);
    overflow: hidden;
  }

  .progress-fill {
    height: 100%;
    background: var(--accent);
    transition: width 0.18s ease;
  }

  .progress-label {
    color: var(--text-muted);
    font-size: 0.75rem;
    font-variant-numeric: tabular-nums;
    white-space: nowrap;
  }

  @media (prefers-reduced-motion: reduce) {
    .module-chevron {
      transition: none;
    }
  }

  @media (max-width: 640px) {
    .download-bar {
      gap: 0.5rem;
      padding-inline: 1rem;
    }

    .selection-controls {
      display: grid;
      grid-template-columns: auto auto;
      align-items: center;
      justify-content: start;
      gap: 0 0.75rem;
    }

    .selection-count {
      grid-column: 1 / -1;
      font-size: 0.68rem;
    }

    .download-actions {
      gap: 0.375rem;
    }

    .download-btn {
      min-width: 0;
      padding-inline: 0.625rem;
    }

    .modules-list {
      padding-inline: 1rem;
    }

    .file-row {
      grid-template-columns: 16px 36px minmax(0, 1fr) auto;
      min-height: 4rem;
      margin-left: 0;
      gap: 0.5rem;
    }

  }
</style>
