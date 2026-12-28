package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

var (
	filesCourseID       int64
	filesAll            bool
	filesOutDir         string
	filesOrganizeModule bool
)

var filesCmd = &cobra.Command{
	Use:   "files",
	Short: "Browse and batch-download course module files",
	Long: `Interactively select files from a course's modules and download them
in parallel, or pass flags for scriptable usage`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
		defer cancel()

		refresh := wantsRefresh(cmd)
		courseID := filesCourseID
		if courseID <= 0 {
			if wantsJSON(cmd) || filesAll {
				return fmt.Errorf("--course-id is required when using --json or --all")
			}
			courseID, err = promptSelectCourse(ctx, client, refresh)
			if err != nil {
				return err
			}
		}
		modules, err := client.GetModules(ctx, courseID, refresh)
		if err != nil {
			return err
		}
		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), modules)
		}

		var available []*canvas.ModuleFile
		for _, m := range modules {
			for _, f := range m.Files {
				if f != nil && f.Downloadable {
					available = append(available, f)
				}
			}
		}

		if len(available) == 0 {
			return printing.InfoMessage(cmd.OutOrStdout(), "No downloadable files found in this course's modules.")
		}

		var selected []*canvas.ModuleFile
		outDir := strings.TrimSpace(filesOutDir)
		byModule := filesOrganizeModule

		if filesAll {
			selected = available
			if outDir == "" {
				outDir = "./downloads"
			}
		} else {
			selected, outDir, byModule, err = promptDownloadOptions(cmd, available, outDir, byModule)
			if err != nil {
				return err
			}
		}

		if len(selected) == 0 {
			return printing.InfoMessage(cmd.OutOrStdout(), "No files selected.")
		}

		downloadCtx, downloadCancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer downloadCancel()

		out := cmd.OutOrStdout()
		var okCount, failCount int

		results := client.Client().DownloadFiles(downloadCtx, selected, outDir, byModule, func(p canvas.DownloadProgress) {
			switch p.Status {
			case "completed":
				_, _ = fmt.Fprintf(out, "  [ok]   %s -> %s\n", p.Filename, p.Path)
			case "failed":
				_, _ = fmt.Fprintf(out, "  [fail] %s: %s\n", p.Filename, p.Error)
			}
		})

		for _, r := range results {
			if r.Status == "completed" {
				okCount++
			} else {
				failCount++
			}
		}
		return printing.SuccessMessage(out, fmt.Sprintf("%d downloaded, %d failed", okCount, failCount))
	},
}

func promptSelectCourse(ctx context.Context, client *canvas.CachedClient, forceRefresh bool) (int64, error) {
	courses, err := client.GetCourses(ctx, forceRefresh)
	if err != nil {
		return 0, err
	}
	if len(courses) == 0 {
		return 0, fmt.Errorf("no courses found")
	}

	opts := make([]huh.Option[int64], 0, len(courses))
	for _, c := range courses {
		if c == nil {
			continue
		}
		label := c.Name
		if c.Code != "" && !strings.EqualFold(c.Code, c.Name) {
			label = fmt.Sprintf("%s (%s)", c.Name, c.Code)
		}
		opts = append(opts, huh.NewOption(label, c.ID))
	}

	var selectedID int64
	err = huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[int64]().
				Title("Select a course").
				Options(opts...).
				Value(&selectedID),
		),
	).Run()
	if err != nil {
		return 0, err
	}
	return selectedID, nil
}

func promptDownloadOptions(cmd *cobra.Command, files []*canvas.ModuleFile,
	outDir string, byModule bool,
) ([]*canvas.ModuleFile, string, bool, error) {
	opts := make([]huh.Option[*canvas.ModuleFile], 0, len(files))
	for _, f := range files {
		label := fmt.Sprintf("[%s] %s (%s)", f.ModuleName, f.DisplayName, formatBytes(f.Size))
		opts = append(opts, huh.NewOption(label, f))
	}

	if outDir == "" {
		outDir = "./downloads"
	}

	var selected []*canvas.ModuleFile
	fields := []huh.Field{
		huh.NewMultiSelect[*canvas.ModuleFile]().
			Title("Select files to download").
			Description("Space to toggle, Enter to confirm").
			Options(opts...).
			Filterable(true).
			Value(&selected),
	}

	if !cmd.Flags().Changed("out") {
		fields = append(fields, huh.NewInput().
			Title("Output directory").
			Value(&outDir),
		)
	}

	if !cmd.Flags().Changed("by-module") {
		fields = append(fields, huh.NewConfirm().
			Title("Organize into subfolders by module?").
			Value(&byModule),
		)
	}

	err := huh.NewForm(huh.NewGroup(fields...)).Run()
	if err != nil {
		return nil, "", false, err
	}
	return selected, strings.TrimSpace(outDir), byModule, nil
}

func formatBytes(b int64) string {
	if b <= 0 {
		return "unknown size"
	}
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMFTPE"[exp])
}

func init() {
	filesCmd.Flags().Int64VarP(&filesCourseID, "course-id", "c", 0, "Course ID (prompts interactively if ommited)")
	filesCmd.Flags().BoolVarP(&filesAll, "all", "a", false, "Download all available files without prompting")
	filesCmd.Flags().StringVarP(&filesOutDir, "out", "o", "", "Output directory (default: ./downloads)")
	filesCmd.Flags().BoolVarP(&filesOrganizeModule, "by-module", "m", false, "Organize downloads into subfolders by module")

	_ = filesCmd.RegisterFlagCompletionFunc("course-id", completeCourseIDs)
	_ = filesCmd.MarkFlagDirname("out")
	rootCmd.AddCommand(filesCmd)
}
