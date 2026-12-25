package cmd

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

var coursesCmd = &cobra.Command{
	Use:   "courses",
	Short: "View and inspect Canvas LMS courses",
	Long: `List enrolled Canvas LMS courses or fetch metadata for a specific course 
by ID using your local configuration.`,
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List active Canvas LMS courses",
	Long: `Fetch and display the courses associated with your account, using the 
active enrollment filter configured in the client.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		courses, err := client.GetCourses(ctx)
		if err != nil {
			return fmt.Errorf("error getting the list of courses: %w", err)
		}
		for _, course := range courses {
			fmt.Printf("- Course ID: %d | Name: %s | Code: %s", course.ID, course.Name, course.Code)
			fmt.Println()
		}
		return nil
	},
}

var getCourseCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Fetch details for a single course by ID",
	Long: `Retrieve information for a specific Canvas LMS course by its numeric 
identifier.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		idStr := args[0]
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			return fmt.Errorf("error parsing the id: %w", err)
		}
		if id <= 0 {
			return errors.New("the id cannot be negative or a zero value")
		}
		client, err := newCanvasClient()
		if err != nil {
			return fmt.Errorf("error creating the client: %w", err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		course, err := client.GetCourseByID(ctx, id)
		if err != nil {
			return fmt.Errorf("error getting the course by its ID: %w", err)
		}
		fmt.Printf("ID: %d | Name: %s | Code: %s", course.ID, course.Name, course.Code)
		return nil
	},
}

func init() {
	coursesCmd.AddCommand(listCmd)
	coursesCmd.AddCommand(getCourseCmd)
	rootCmd.AddCommand(coursesCmd)
}
