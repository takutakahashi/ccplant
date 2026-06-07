package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/takutakahashi/ccplant/pkg/client"
)

var (
	scheduleFilterStatus string
	scheduleFilterScope  string
	scheduleFilterTeamID string
	scheduleFile         string
)

var scheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "Manage schedules",
}

var scheduleListCmd = &cobra.Command{
	Use:   "list",
	Short: "List schedules",
	Run:   runScheduleList,
}

var scheduleGetCmd = &cobra.Command{
	Use:  "get <id>",
	Short: "Get a schedule by ID",
	Args: cobra.ExactArgs(1),
	Run:  runScheduleGet,
}

var scheduleCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a schedule from JSON",
	Run:   runScheduleCreate,
}

var scheduleApplyCmd = &cobra.Command{
	Use:  "apply <id>",
	Short: "Apply (patch) a schedule from JSON",
	Args: cobra.ExactArgs(1),
	Run:  runScheduleApply,
}

var scheduleDeleteCmd = &cobra.Command{
	Use:  "delete <id>",
	Short: "Delete a schedule by ID",
	Args: cobra.ExactArgs(1),
	Run:  runScheduleDelete,
}

func init() {
	scheduleListCmd.Flags().StringVar(&scheduleFilterStatus, "status", "", `Filter by status: "active", "paused", or "completed"`)
	scheduleListCmd.Flags().StringVar(&scheduleFilterScope, "scope", "", `Filter by scope: "user" or "team"`)
	scheduleListCmd.Flags().StringVar(&scheduleFilterTeamID, "team-id", "", "Filter by team ID")

	scheduleCreateCmd.Flags().StringVarP(&scheduleFile, "file", "f", "", `Path to JSON file, or "-" for stdin`)
	scheduleApplyCmd.Flags().StringVarP(&scheduleFile, "file", "f", "", `Path to JSON file, or "-" for stdin`)

	scheduleCmd.AddCommand(scheduleListCmd, scheduleGetCmd, scheduleCreateCmd, scheduleApplyCmd, scheduleDeleteCmd)
	ClientCmd.AddCommand(scheduleCmd)
}

func runScheduleList(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	opts := &client.ListSchedulesOptions{
		Status: scheduleFilterStatus,
		Scope:  scheduleFilterScope,
		TeamID: scheduleFilterTeamID,
	}

	result, err := c.ListSchedules(ctx, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing schedules: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runScheduleGet(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	result, err := c.GetSchedule(ctx, args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting schedule %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runScheduleCreate(cmd *cobra.Command, args []string) {
	data, err := readJSONInput(scheduleFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	result, err := c.CreateSchedule(ctx, data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating schedule: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runScheduleApply(cmd *cobra.Command, args []string) {
	data, err := readJSONInput(scheduleFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	result, err := c.ApplySchedule(ctx, args[0], data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error applying schedule %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runScheduleDelete(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := c.DeleteSchedule(ctx, args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting schedule %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Printf("Schedule %s deleted successfully\n", args[0])
}
