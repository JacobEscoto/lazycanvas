// Package printing is an utility that prints to the console
// in an organized and accessible manner.
package printing

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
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

// CalendarTable prints the upcoming calendar events as a table with due date,
// type, and title. Events without a due date are shown as "No due date",
// and nil events are skipped. When there are no events, it prints
// "No upcoming events." instead of a table.
func CalendarTable(writer io.Writer, events []*canvas.CalendarEvent) error {
	if len(events) == 0 {
		_, err := fmt.Fprintln(writer, "No upcoming events.")
		return err
	}

	tw := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "DUE\tTYPE\tTITLE"); err != nil {
		return err
	}
	for _, ev := range events {
		if ev == nil {
			continue
		}
		due := "No due date"
		if ev.DueAt != nil && !ev.DueAt.IsZero() {
			due = ev.DueAt.Local().Format("2006-01-02 15:04")
		}
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", due, ev.Type, ev.Title); err != nil {
			return err
		}
	}
	return tw.Flush()
}

// InboxTable prints the list of inbox items as a table with type, date,
// course ID, and title. Titles longer than 60 characters are truncated.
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

// NextActionsTable prints prioritized action items ordered by score descending.
func NextActionsTable(writer io.Writer, items []*canvas.ActionItem) error {
	if len(items) == 0 {
		_, err := fmt.Fprintln(writer, "No pending actions.")
		return err
	}

	tw := tabwriter.NewWriter(writer, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "SCORE\tSTATUS\tDUE\tCOURSE\tTITLE"); err != nil {
		return err
	}
	for _, item := range items {
		if item == nil {
			continue
		}

		due := "No due date"
		if item.DueAt != nil && !item.DueAt.IsZero() {
			due = formatTime(item.DueAt)
		}

		course := item.CourseName
		if course == "" && item.CourseID > 0 {
			course = fmt.Sprintf("%d", item.CourseID)
		}
		if len(course) > 22 {
			course = course[:19] + "..."
		}

		title := item.Title
		if len(title) > 50 {
			title = title[:47] + "..."
		}

		if _, err := fmt.Fprintf(tw, "%.1f\t%s\t%s\t%s\t%s\n",
			item.Score,
			strings.ToUpper(item.Status),
			due,
			course,
			title,
		); err != nil {
			return err
		}
	}
	return tw.Flush()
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
