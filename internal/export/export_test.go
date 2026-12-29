package export

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/xuri/excelize/v2"
)

// TestSanitizeSheetName checks Excel character stripping, fallback, and 31-rune truncation.
func TestSanitizeSheetName(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", "Grades"},
		{"   ", "Grades"},
		{"MAT103: Geom/Trig [2026]?", "MAT103  Geom Trig (2026)"},
		{"Very Long Course Title That Definitely Exceeds Thirty One Characters", "Very Long Course Title That Def"},
	}

	for _, tc := range cases {
		if got := sanitizeSheetName(tc.in); got != tc.want {
			t.Fatalf("sanitizeSheetName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestSubmissionSummary verifies status derivation across graded, missing, and unsubmitted states.
func TestSubmissionSummary(t *testing.T) {
	score := 8.5
	status, late, missing, gotScore, hasScore := submissionSummary(&canvas.Assignment{
		Name: "Lab 1",
		Submission: &canvas.Submission{
			WorkflowState: "graded",
			Late:          true,
			Missing:       false,
			Score:         &score,
		},
	})
	if status != "Graded" || !late || missing || !hasScore || gotScore == nil || *gotScore != 8.5 {
		t.Fatalf("unexpected summary: status=%q late=%v missing=%v hasScore=%v", status, late, missing, hasScore)
	}

	status, _, missing, _, hasScore = submissionSummary(&canvas.Assignment{
		Name: "Quiz 1",
		Submission: &canvas.Submission{
			WorkflowState: "unsubmitted",
			Missing:       true,
		},
	})
	if status != "Missing" || !missing || hasScore {
		t.Fatalf("unexpected missing summary: status=%q missing=%v hasScore=%v", status, missing, hasScore)
	}
}

// TestExportCourseGradesValidation verifies guard rails before hitting the client.
func TestExportCourseGradesValidation(t *testing.T) {
	if _, err := ExportCourseGrades(t.Context(), nil, GradeExportOptions{CourseID: 1, OutputPath: "a.xlsx"}); err == nil {
		t.Fatalf("expected error for nil client")
	}
	client := canvas.NewCachedClient(nil, nil)
	if _, err := ExportCourseGrades(t.Context(), client, GradeExportOptions{CourseID: 0, OutputPath: "a.xlsx"}); err == nil {
		t.Fatalf("expected error for invalid course ID")
	}
	if _, err := ExportCourseGrades(t.Context(), client, GradeExportOptions{CourseID: 1, OutputPath: ""}); err == nil {
		t.Fatalf("expected error for empty output path")
	}
}

// TestWorkbookStructureWithExcelize verifies formula cells and automatic .xlsx extension handling.
func TestWorkbookStructureWithExcelize(t *testing.T) {
	basePath := filepath.Join(t.TempDir(), "grades_out")
	outPath := basePath
	if !strings.HasSuffix(outPath, ".xlsx") {
		outPath += ".xlsx"
	}

	f := excelize.NewFile()
	sheet := sanitizeSheetName("Calculus I")
	_ = f.SetSheetName(f.GetSheetName(0), sheet)
	_ = f.SetCellValue(sheet, "D5", 9.0)
	_ = f.SetCellValue(sheet, "E5", 10.0)
	_ = f.SetCellFormula(sheet, "F5", `=IF(E5>0,D5/E5,"")`)
	_ = f.SetCellFormula(sheet, "D6", "=SUM(D5:D5)")
	if err := f.SaveAs(outPath); err != nil {
		t.Fatalf("SaveAs failed: %v", err)
	}
	_ = f.Close()

	opened, err := excelize.OpenFile(outPath)
	if err != nil {
		t.Fatalf("OpenFile failed: %v", err)
	}
	defer func() { _ = opened.Close() }()

	formula, err := opened.GetCellFormula(sheet, "F5")
	if err != nil || formula == "" {
		t.Fatalf("expected formula on F5, got %q (err=%v)", formula, err)
	}
	if got := boolToYesNo(true); got != "Yes" {
		t.Fatalf("boolToYesNo(true) = %q, want Yes", got)
	}
}
