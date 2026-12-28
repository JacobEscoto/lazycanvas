<script lang="ts">
  import { onMount } from "svelte";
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
  import type {
    Course,
    Module,
    ModuleFile,
  } from "../../bindings/github.com/JacobEscoto/lazycanvas/internal/canvas/models";
  import { formatError } from "./errors";
  import RefreshButton from "./RefreshButton.svelte";

  let { course }: { course: Course } = $props();

  let modules = $state<Module[]>([]);
  let expandedModules = $state<Set<number>>(new Set());
  let loading = $state(true);
  let errorMsg = $state("");
  let selectedIds = $state<Set<number>>(new Set());
  let downloading = $state(false);
  let choosingFolder = $state(false);
  let downloadError = $state("");
  let downloadMessage = $state("");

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
    errorMsg = "";
    downloadError = "";
    downloadMessage = "";
    try {
      modules = cleanModules(await ModulesService.GetModules(course.id));
      selectedIds = new Set();
      expandedModules = new Set(modules.length > 0 ? [modules[0].id] : []);
    } catch (err) {
      errorMsg = formatError(err, "Failed to load course files");
      modules = [];
    } finally {
      loading = false;
    }
  }

  onMount(load);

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
    downloadError = "";
    downloadMessage = "";

    try {
      const targetDir = await ModulesService.SelectDownloadDir();
      if (!targetDir) return;

      choosingFolder = false;
      const progress = await ModulesService.DownloadFiles(
        filesToDownload,
        targetDir,
        true,
      );
      const failed = (progress ?? []).filter(
        (item) => item?.status === "failed",
      ).length;
      const completed = (progress ?? []).filter(
        (item) => item?.status === "completed",
      ).length;

      if (failed > 0) {
        downloadError = `${failed} file${failed === 1 ? "" : "s"} could not be downloaded.`;
      } else {
        downloadMessage = `${completed} file${completed === 1 ? "" : "s"} downloaded.`;
      }
    } catch (err) {
      downloadError = formatError(
        err,
        choosingFolder
          ? "Could not choose a download folder"
          : "Download failed",
      );
    } finally {
      choosingFolder = false;
      downloading = false;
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
      : "FILE";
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
      <div class="content-state" aria-busy="true" role="status">
        Loading files…
      </div>
    {:else if errorMsg}
      <div class="content-state error">
        <p>{errorMsg}</p>
        <button class="retry-btn" onclick={load}>Try again</button>
      </div>
    {:else if !hasFiles}
      <div class="empty-state">
        <div class="empty-icon" aria-hidden="true">
          <FolderDotOpenLinear size={44} />
        </div>
        <p class="empty-title">No files available</p>
        <p class="empty-subtitle">
          This course does not have any downloadable files yet.
        </p>
      </div>
    {:else}
      <div class="modules-list">
        {#each modules as module (module.id)}
          <section class="module">
            <div class="module-header">
              <div class="module-check">
                <input
                  type="checkbox"
                  checked={moduleSelected(module)}
                  indeterminate={modulePartial(module)}
                  onchange={() => toggleModule(module)}
                  disabled={moduleFiles(module).filter(
                    (file) => file.downloadable,
                  ).length === 0}
                  aria-label={`Select all files in ${module.name}`}
                />
                <button
                  class="module-toggle"
                  type="button"
                  onclick={() => toggleModuleExpansion(module)}
                  aria-expanded={expandedModules.has(module.id)}
                  aria-label={`${expandedModules.has(module.id) ? "Collapse" : "Expand"} ${module.name}`}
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
                {moduleFiles(module).length}
                {moduleFiles(module).length === 1 ? "file" : "files"}
              </span>
            </div>

            {#if expandedModules.has(module.id) && moduleFiles(module).length === 0}
              <p class="module-empty">No downloadable files</p>
            {:else if expandedModules.has(module.id)}
              <div class="file-list">
                {#each moduleFiles(module).map(fileCard) as card (card.file.id)}
                  <label class="file-row">
                    <input
                      type="checkbox"
                      checked={selectedIds.has(card.file.id)}
                      onchange={() => toggleFile(card.file)}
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
                    <span class="file-size">{formatSize(card.file.size)}</span>
                  </label>
                {/each}
              </div>
            {/if}
          </section>
        {/each}
      </div>
    {/if}
  </div>

  {#if hasFiles}
    {#if downloadError}
      <p class="download-status error" role="alert">{downloadError}</p>
    {:else if downloadMessage}
      <p class="download-status" role="status">{downloadMessage}</p>
    {/if}

    <footer class="download-bar">
      <div class="selection-controls">
        <label class="select-all">
          <input
            type="checkbox"
            checked={allSelected}
            indeterminate={selectedFiles.length > 0 && !allSelected}
            onchange={toggleAll}
            disabled={allFiles().length === 0}
          />
          <span>Select all</span>
        </label>
        <span class="selection-count">
          {selectedFiles.length} selected · {formatSize(selectedSize)}
        </span>
      </div>

      <div class="download-actions">
        <RefreshButton onRefresh={load} inline />
        <button
          class="download-btn"
          type="button"
          onclick={download}
          disabled={selectedFiles.length === 0 || downloading}
        >
          <DownloadMinimalisticLinear size={17} />
          <span>
            {choosingFolder
              ? "Choose folder…"
              : downloading
                ? "Downloading…"
                : "Download"}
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
  .file-row {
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

  .select-all {
    gap: 0.5rem;
    white-space: nowrap;
  }

  .selection-count {
    white-space: nowrap;
  }

  input[type="checkbox"] {
    appearance: auto;
    width: 18px;
    height: 18px;
    flex: 0 0 18px;
    margin: 0;
    accent-color: var(--accent);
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
    padding: 0 1.5rem;
    scrollbar-width: none;
  }

  .modules-list::-webkit-scrollbar {
    display: none;
  }

  .module {
    padding-bottom: 0.5rem;
  }

  .module + .module {
    margin-top: 0.375rem;
  }

  .module-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    min-height: 52px;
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
    font-size: 0.9rem;
    font-weight: 600;
  }

  .module-empty {
    margin: 0;
    padding: 0 0 0.875rem 1.625rem;
    color: var(--text-muted);
    font-size: 0.78rem;
  }

  .file-list {
    display: flex;
    flex-direction: column;
    gap: 0.125rem;
  }

  .file-row {
    display: grid;
    grid-template-columns: 18px 36px minmax(0, 1fr) auto;
    align-items: center;
    gap: 0.625rem;
    min-height: 48px;
    margin-left: 1.625rem;
    padding: 0.25rem 0.5rem;
    border-radius: var(--radius);
    transition: background-color 0.15s ease;
  }

  .file-row:hover {
    background: #131823;
  }

  .file-row:focus-within {
    background: #131823;
  }

  .file-row:has(input:disabled) {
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
    font-size: 0.82rem;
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

  .content-state.error {
    color: var(--error);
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

  .download-status {
    align-self: flex-end;
    margin: 0;
    padding: 0.25rem 1.5rem;
    color: var(--success);
    font-size: 0.78rem;
  }

  .download-status.error {
    color: var(--error);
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

  @media (prefers-reduced-motion: reduce) {
    .module-chevron,
    .file-row {
      transition: none;
    }
  }

  @media (max-width: 640px) {
    .download-bar {
      gap: 0.5rem;
      padding-inline: 1rem;
    }

    .selection-controls {
      align-items: flex-start;
      flex-direction: column;
      gap: 0.2rem;
    }

    .selection-count {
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
      grid-template-columns: 18px 36px minmax(0, 1fr) auto;
      margin-left: 1.625rem;
    }

    .download-status {
      padding-inline: 1rem;
    }
  }
</style>
