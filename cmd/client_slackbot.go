package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/takutakahashi/ccplant/pkg/client"
)

var (
	slackbotFilterStatus string
	slackbotFilterScope  string
	slackbotFilterTeamID string
	slackbotFile         string
)

var slackbotCmd = &cobra.Command{
	Use:   "slackbot",
	Short: "Manage SlackBots",
}

var slackbotListCmd = &cobra.Command{
	Use:   "list",
	Short: "List SlackBots",
	Run:   runSlackBotList,
}

var slackbotGetCmd = &cobra.Command{
	Use:  "get <id>",
	Short: "Get a SlackBot by ID",
	Args: cobra.ExactArgs(1),
	Run:  runSlackBotGet,
}

var slackbotCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a SlackBot from JSON",
	Run:   runSlackBotCreate,
}

var slackbotApplyCmd = &cobra.Command{
	Use:  "apply <id>",
	Short: "Apply (patch) a SlackBot from JSON",
	Args: cobra.ExactArgs(1),
	Run:  runSlackBotApply,
}

var slackbotDeleteCmd = &cobra.Command{
	Use:  "delete <id>",
	Short: "Delete a SlackBot by ID",
	Args: cobra.ExactArgs(1),
	Run:  runSlackBotDelete,
}

func init() {
	slackbotListCmd.Flags().StringVar(&slackbotFilterStatus, "status", "", `Filter by status: "active" or "paused"`)
	slackbotListCmd.Flags().StringVar(&slackbotFilterScope, "scope", "", `Filter by scope: "user" or "team"`)
	slackbotListCmd.Flags().StringVar(&slackbotFilterTeamID, "team-id", "", "Filter by team ID")

	slackbotCreateCmd.Flags().StringVarP(&slackbotFile, "file", "f", "", `Path to JSON file, or "-" for stdin`)
	slackbotApplyCmd.Flags().StringVarP(&slackbotFile, "file", "f", "", `Path to JSON file, or "-" for stdin`)

	slackbotCmd.AddCommand(slackbotListCmd, slackbotGetCmd, slackbotCreateCmd, slackbotApplyCmd, slackbotDeleteCmd)
	ClientCmd.AddCommand(slackbotCmd)
}

func runSlackBotList(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	opts := &client.ListSlackBotsOptions{
		Status: slackbotFilterStatus,
		Scope:  slackbotFilterScope,
		TeamID: slackbotFilterTeamID,
	}

	result, err := c.ListSlackBots(ctx, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing SlackBots: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runSlackBotGet(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	result, err := c.GetSlackBot(ctx, args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting SlackBot %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runSlackBotCreate(cmd *cobra.Command, args []string) {
	data, err := readJSONInput(slackbotFile)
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
	result, err := c.CreateSlackBot(ctx, data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating SlackBot: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runSlackBotApply(cmd *cobra.Command, args []string) {
	data, err := readJSONInput(slackbotFile)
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
	result, err := c.ApplySlackBot(ctx, args[0], data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error applying SlackBot %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runSlackBotDelete(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := c.DeleteSlackBot(ctx, args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting SlackBot %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Printf("SlackBot %s deleted successfully\n", args[0])
}
