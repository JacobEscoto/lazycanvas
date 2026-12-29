package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/export"
	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/spf13/cobra"
)

var (
	exportGradesCourseID int64
	exportGradesOut      string
)

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export Canvas LMS data to external files",
	Long:  `Export course resources such as gradebooks to spreadsheet files.`,
}

var exportGradesCmd = &cobra.Command{
	Use:   "grades",
	Short: "Export course grades to Excel",
	Long: `Export assignments, due dates, submission statuses, and scores for a
course into an Excel spreadsheet. Uses the local cache unless --refresh is set.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if exportGradesCourseID <= 0 {
			return errors.New("--course-id must be greater than zero")
		}

		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
		defer cancel()

		outPath := strings.TrimSpace(exportGradesOut)
		if outPath == "" {
			outPath = fmt.Sprintf("./grades_%d.xlsx", exportGradesCourseID)
		}

		result, err := export.ExportCourseGrades(ctx, client, export.GradeExportOptions{
			CourseID:     exportGradesCourseID,
			OutputPath:   outPath,
			Format:       export.FormatXLSX,
			ForceRefresh: wantsRefresh(cmd),
		})
		if err != nil {
			return err
		}

		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), result)
		}

		return printing.SuccessMessage(
			cmd.OutOrStdout(),
			fmt.Sprintf("Exported %d assignments to %s", result.Assignments, result.OutputPath),
		)
	},
}

func init() {
	exportGradesCmd.Flags().Int64VarP(&exportGradesCourseID, "course-id", "c", 0, "Course ID to export")
	exportGradesCmd.Flags().StringVarP(&exportGradesOut, "out", "o", "", "Output .xlsx path (default: ./grades_<courseID>.xlsx)")
	_ = exportGradesCmd.MarkFlagRequired("course-id")
	_ = exportGradesCmd.RegisterFlagCompletionFunc("course-id", completeCourseIDs)
	_ = exportGradesCmd.MarkFlagFilename("out", "xlsx")

	exportCmd.AddCommand(exportGradesCmd)
	rootCmd.AddCommand(exportCmd)
}
