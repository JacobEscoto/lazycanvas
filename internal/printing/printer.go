// Package printing is an utility that prints to the console
// in an organized and accessible manner.
package printing

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/olekukonko/tablewriter"
)

const (
	INFOMSG    = "INFO"
	WARNMSG    = "WARNING"
	SUCCESSMSG = "SUCCESS"
)

// CoursesTable prints the list of courses obtained in a table format.
func CoursesTable(writer io.Writer, courses ...*canvas.Course) error {
	table := tablewriter.NewWriter(writer)
	table.Header([]string{"ID", "Name", "Code", "State"})

	rows := make([][]string, 0, len(courses))
	for _, course := range courses {
		rows = append(rows, []string{
			fmt.Sprintf("%d", course.ID),
			course.Name,
			course.Code,
			course.WorkflowState,
		})
	}
	if err := table.Bulk(rows); err != nil {
		return err
	}
	return table.Render()
}

// AssignmentsTable prints the list of assignments of a given course in a table format.
func AssignmentsTable(writer io.Writer, assignments ...*canvas.Assignment) error {
	table := tablewriter.NewWriter(writer)
	table.Header([]string{"ID", "Name", "Due At", "Submission", "State"})

	rows := make([][]string, 0, len(assignments))
	for _, assignment := range assignments {
		if assignment == nil {
			continue
		}
		rows = append(rows, []string{
			fmt.Sprintf("%d", assignment.ID),
			assignment.Name,
			formatTime(assignment.DueAt),
			submissionStatus(assignment.Submission),
			assignment.WorkflowState,
		})
	}

	if err := table.Bulk(rows); err != nil {
		return err
	}
	return table.Render()
}

func InboxTable(writer io.Writer, items []*canvas.InboxItem) error {
	table := tablewriter.NewWriter(writer)
	table.Header("Type", "Date", "Course ID", "Title")
	for _, item := range items {
		dateStr := "N/A"
		if item.Timestamp != nil {
			dateStr = item.Timestamp.Local().Format("2006-01-02 15:04")
		}

		courseStr := "-"
		if item.CourseID > 0 {
			courseStr = fmt.Sprintf("%d", item.CourseID)
		}

		title := item.Title
		if len(title) > 60 {
			title = title[:57] + "..."
		}

		_ = table.Append(strings.ToUpper(item.Type), dateStr, courseStr, title)
	}
	return table.Render()
}

// JSON writes any value as formatted JSON to writer.
func JSON(writer io.Writer, data any) error {
	enc := json.NewEncoder(writer)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

// InfoMessage prints a message with the 'INFO' tag.
func InfoMessage(writer io.Writer, message string) error {
	return printMessageWithBrackets(writer, INFOMSG, message)
}

// WarnMessage prints a message with the 'WARNING' tag.
func WarnMessage(writer io.Writer, message string) error {
	return printMessageWithBrackets(writer, WARNMSG, message)
}

// SuccessMessage prints a message with the 'SUCCESS' tag.
func SuccessMessage(writer io.Writer, message string) error {
	return printMessageWithBrackets(writer, SUCCESSMSG, message)
}

func printMessageWithBrackets(writer io.Writer, messageType, message string) error {
	_, err := fmt.Fprintf(writer, "[%s] %s\n", messageType, message)
	return err
}

func formatTime(t *time.Time) string {
	if t == nil {
		return "-"
	}
	return t.Local().Format("2006-01-02 15:04")
}

func submissionStatus(s *canvas.Submission) string {
	if s == nil || s.WorkflowState == "" {
		return "unknown"
	}
	if s.Missing {
		return "missing"
	}
	if s.Late {
		return s.WorkflowState + " (late)"
	}
	return s.WorkflowState
}
