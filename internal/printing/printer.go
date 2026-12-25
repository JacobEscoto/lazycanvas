// Package printing is an utility that prints to the console
// in an organized and accessible manner.
package printing

import (
	"fmt"
	"io"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/olekukonko/tablewriter"
)

const (
	INFOMSG    = "INFO"
	WARNMSG    = "WARNING"
	ERRMSG     = "ERROR"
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

// InfoMessage prints a message with the 'INFO' tag.
func InfoMessage(writer io.Writer, message string) error {
	return printMessageWithBrackets(writer, INFOMSG, message)
}

// WarnMessage prints a message with the 'WARNING' tag.
func WarnMessage(writer io.Writer, message string) error {
	return printMessageWithBrackets(writer, WARNMSG, message)
}

// ErrorMessage prints a message with the 'ERROR' tag.
func ErrorMessage(writer io.Writer, message string) error {
	return printMessageWithBrackets(writer, ERRMSG, message)
}

// SuccessMessage prints a message with the 'SUCCESS' tag.
func SuccessMessage(writer io.Writer, message string) error {
	return printMessageWithBrackets(writer, SUCCESSMSG, message)
}

func printMessageWithBrackets(writer io.Writer, messageType, message string) error {
	_, err := fmt.Fprintf(writer, "[%s] %s", messageType, message)
	return err
}
