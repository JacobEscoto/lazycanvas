package cmd

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/JacobEscoto/lazycanvas/internal/canvas"
	"github.com/JacobEscoto/lazycanvas/internal/printing"
	"github.com/spf13/cobra"
)

var assignmentsCmd = &cobra.Command{
	Use:   "assignments",
	Short: "View and inspect Canvas LMS assignments",
	Long: `List assignments for a Canvas LMS course or fetch details for a specific 
assignment by ID using your local configuration.`,
}

var assignmentsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List assignments for a specific course",
	Long: `Fetch and display all assignments associated with the specified Canvas
LMS course, including due dates and submission status.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("failed to create the client: %w", err)
		}
		courseID, err := cmd.Flags().GetInt64("course-id")
		if err != nil {
			return fmt.Errorf("failed to get the course id flag: %w", err)
		}
		if courseID <= 0 {
			return errors.New("the course ID cannot be negative or equal to zero")
		}
		ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
		defer cancel()
		assignments, err := client.GetAssignments(ctx, courseID, wantsRefresh(cmd))
		if err != nil {
			return fmt.Errorf("failed to fetch the list of assignments for %d: %w", courseID, err)
		}
		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), assignments)
		}
		if len(assignments) == 0 {
			return printing.InfoMessage(cmd.OutOrStdout(), fmt.Sprintf("No assignments found for course %d.", courseID))
		}
		return printing.AssignmentsTable(cmd.OutOrStdout(), assignments...)
	},
}

var assignmentsGetCmd = &cobra.Command{
	Use:   "get <assignment-id>",
	Short: "Fetch details for a single assignment by ID",
	Long: `Retrieve information for a specific Canvas LMS assignment by its numeric
identifier and course ID, including due date and submission status.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		assignmentID, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("failed to parse the assignment ID: %w", err)
		}
		if assignmentID <= 0 {
			return errors.New("the assignment ID cannot be negative or equal to zero")
		}
		courseID, err := cmd.Flags().GetInt64("course-id")
		if err != nil {
			return fmt.Errorf("failed to get the course id flag: %w", err)
		}
		if courseID <= 0 {
			return errors.New("the course ID cannot be negative or equal to zero")
		}

		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("failed to create the client: %w", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), canvas.DefaultTimeout)
		defer cancel()

		assignment, err := client.GetAssignmentByID(ctx, courseID, assignmentID, wantsRefresh(cmd))
		if err != nil {
			return fmt.Errorf("failed to fetch assignment %d for course %d: %w", assignmentID, courseID, err)
		}
		if wantsJSON(cmd) {
			return printing.JSON(cmd.OutOrStdout(), assignment)
		}
		return printing.AssignmentsTable(cmd.OutOrStdout(), assignment)
	},
}

func init() {
	assignmentsCmd.PersistentFlags().Int64("course-id", 0, "Show assignment(s) from a specific course")
	_ = assignmentsCmd.MarkPersistentFlagRequired("course-id")
	_ = assignmentsCmd.RegisterFlagCompletionFunc("course-id", completeCourseIDs)
	assignmentsGetCmd.ValidArgsFunction = completeAssignmentIDs
	assignmentsCmd.AddCommand(assignmentsListCmd)
	assignmentsCmd.AddCommand(assignmentsGetCmd)
	rootCmd.AddCommand(assignmentsCmd)
}
