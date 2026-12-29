// Package export provides document exporters for Canvas LMS data.
package export

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/xuri/excelize/v2"
)

// Format identifies an export output format.
type Format string

const (
	FormatXLSX Format = "xlsx"
)

// GradeExportOptions configures a course grades export operation.
type GradeExportOptions struct {
	CourseID     int64
	OutputPath   string
	Format       Format
	ForceRefresh bool
}

// GradeExportResult summarizes a completed grade export.
type GradeExportResult struct {
	CourseID    int64   `json:"course_id"`
	CourseName  string  `json:"course_name"`
	OutputPath  string  `json:"output_path"`
	Assignments int     `json:"assignments"`
	GradedCount int     `json:"graded_count"`
	TotalScore  float64 `json:"total_score"`
	PointsTotal float64 `json:"points_total"`
}

func ExportCourseGrades(
	ctx context.Context,
	client *canvas.CachedClient,
	opts GradeExportOptions,
) (*GradeExportResult, error) {
	if client == nil {
		return nil, errors.New("canvas client is required")
	}
	if opts.CourseID <= 0 {
		return nil, errors.New("course ID must be greater than zero")
	}
	format := opts.Format
	if format == "" {
		format = FormatXLSX
	}
	if format != FormatXLSX {
		return nil, fmt.Errorf("unsupported export format %q", format)
	}

	outPath := strings.TrimSpace(opts.OutputPath)
	if outPath == "" {
		return nil, errors.New("output path is required")
	}
	if !strings.HasSuffix(strings.ToLower(outPath), ".xlsx") {
		outPath += ".xlsx"
	}

	course, err := client.GetCourseByID(ctx, opts.CourseID, opts.ForceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch course %d: %w", opts.CourseID, err)
	}

	assignments, err := client.GetAssignments(ctx, opts.CourseID, opts.ForceRefresh)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch assignments for course %d: %w", opts.CourseID, err)
	}

	courseName := fmt.Sprintf("Course %d", opts.CourseID)
	courseCode := ""
	if course != nil {
		if strings.TrimSpace(course.Name) != "" {
			courseName = strings.TrimSpace(course.Name)
		}
		courseCode = strings.TrimSpace(course.Code)
	}

	f := excelize.NewFile()
	defer func() {
		_ = f.Close()
	}()

	sheetName := sanitizeSheetName(courseName)
	defaultSheet := f.GetSheetName(0)
	if defaultSheet != sheetName {
		if err := f.SetSheetName(defaultSheet, sheetName); err != nil {
			return nil, fmt.Errorf("failed to rename worksheet: %w", err)
		}
	}

	// metadata block
	_ = f.SetCellValue(sheetName, "A1", courseName)
	if courseCode != "" {
		_ = f.SetCellValue(sheetName, "B1", courseCode)
	}

	_ = f.SetCellValue(sheetName, "A2", "Exported (UTC)")
	_ = f.SetCellValue(sheetName, "B2", time.Now().UTC().Format(time.RFC3339))

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#E5E7EB"}, Pattern: 1},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create header style: %w", err)
	}

	headers := []string{
		"Assignment",
		"Due Date",
		"Status",
		"Score",
		"Points Possible",
		"Percentage",
		"Late",
		"Missing",
	}
	headerRow := 4
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, headerRow)
		_ = f.SetCellValue(sheetName, cell, h)
	}

	_ = f.SetRowStyle(sheetName, headerRow, headerRow, headerStyle)

	var (
		gradedCount int
		totalScore  float64
		pointsTotal float64
		row         = headerRow + 1
		validCount  int
	)

	for _, a := range assignments {
		if a == nil {
			continue
		}
		validCount++

		status, isLate, isMissing, scorePtr, hasScore := submissionSummary(a)
		if hasScore {
			gradedCount++
			totalScore += *scorePtr
		}
		if a.PointsPossible != nil {
			pointsTotal += *a.PointsPossible
		}

		_ = f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), a.Name)
		if a.DueAt != nil && !a.DueAt.IsZero() {
			_ = f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), a.DueAt.Local().Format("2006-01-02 15:04"))
		} else {
			_ = f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), "")
		}

		_ = f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), status)

		if hasScore {
			_ = f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), *scorePtr)
		}

		if a.PointsPossible != nil {
			_ = f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), *a.PointsPossible)
		}

		// percentage of points possible when > 0
		formula := fmt.Sprintf(`IF(E%d>0,D%d/E%d,"")*100`, row, row, row)
		_ = f.SetCellFormula(sheetName, fmt.Sprintf("F%d", row), formula)

		_ = f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), boolToYesNo(isLate))
		_ = f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), boolToYesNo(isMissing))
		row++
	}

	// totals row when at least one assignment was written
	if validCount > 0 {
		firstDataRow := headerRow + 1
		lastDataRow := row - 1
		_ = f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), "Total")
		_ = f.SetCellFormula(sheetName, fmt.Sprintf("D%d", row), fmt.Sprintf("SUM(D%d:D%d)", firstDataRow, lastDataRow))
		_ = f.SetCellFormula(sheetName, fmt.Sprintf("E%d", row), fmt.Sprintf("SUM(E%d:E%d)", firstDataRow, lastDataRow))
		_ = f.SetCellFormula(sheetName, fmt.Sprintf("F%d", row), fmt.Sprintf(`IF(E%d>0,D%d/E%d,"")*100`, row, row, row))
		_ = f.SetRowStyle(sheetName, row, row, headerStyle)
	}

	widths := map[string]float64{
		"A": 42,
		"B": 20,
		"C": 18,
		"D": 12,
		"E": 16,
		"F": 14,
		"G": 8,
		"H": 10,
	}

	for col, w := range widths {
		_ = f.SetColWidth(sheetName, col, col, w)
	}

	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("failed to create output directory: %w", err)
		}
	}
	if err := f.SaveAs(outPath); err != nil {
		return nil, fmt.Errorf("failed to write xlsx file: %w", err)
	}

	return &GradeExportResult{
		CourseID:    opts.CourseID,
		CourseName:  courseName,
		OutputPath:  outPath,
		Assignments: validCount,
		GradedCount: gradedCount,
		TotalScore:  totalScore,
		PointsTotal: pointsTotal,
	}, nil
}

// submissionSummary extracts display status, flags, and score from an assignment.
func submissionSummary(a *canvas.Assignment) (status string, late bool, missing bool, score *float64, hasScore bool) {
	if a == nil || a.Submission == nil {
		return "Not submitted", false, false, nil, false
	}
	sub := a.Submission
	late = sub.Late
	missing = sub.Missing
	if sub.Score != nil {
		score = sub.Score
		hasScore = true
	}
	switch {
	case sub.WorkflowState == "graded" || hasScore:
		status = "Graded"
	case missing:
		status = "Missing"
	case sub.WorkflowState == "submitted":
		status = "Submitted"
	case strings.TrimSpace(sub.WorkflowState) != "":
		status = sub.WorkflowState
	default:
		status = "Not submitted"
	}
	return status, late, missing, score, hasScore
}

// boolToYesNo formats a boolean flag for spreadsheet cells.
func boolToYesNo(v bool) string {
	if v {
		return "Yes"
	}
	return "No"
}

// sanitizeSheetName adapts a course title to Excel's worksheet naming rules.
func sanitizeSheetName(name string) string {
	replacer := strings.NewReplacer(
		":", " ",
		"\\", " ",
		"/", " ",
		"?", "",
		"*", "",
		"[", "(",
		"]", ")",
	)
	clean := strings.TrimSpace(replacer.Replace(name))
	if clean == "" {
		clean = "Grades"
	}
	runes := []rune(clean)
	if len(runes) > 31 {
		clean = strings.TrimSpace(string(runes[:31]))
	}
	return clean
}
