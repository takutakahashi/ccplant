package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/takutakahashi/ccplant/pkg/client"
)

var (
	webhookFilterType   string
	webhookFilterStatus string
	webhookFilterScope  string
	webhookFilterTeamID string
	webhookFile         string
)

var webhookCmd = &cobra.Command{
	Use:   "webhook",
	Short: "Manage webhooks",
}

var webhookListCmd = &cobra.Command{
	Use:   "list",
	Short: "List webhooks",
	Run:   runWebhookList,
}

var webhookGetCmd = &cobra.Command{
	Use:  "get <id>",
	Short: "Get a webhook by ID",
	Args: cobra.ExactArgs(1),
	Run:  runWebhookGet,
}

var webhookCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a webhook from JSON",
	Run:   runWebhookCreate,
}

var webhookApplyCmd = &cobra.Command{
	Use:  "apply <id>",
	Short: "Apply (patch) a webhook from JSON",
	Args: cobra.ExactArgs(1),
	Run:  runWebhookApply,
}

var webhookDeleteCmd = &cobra.Command{
	Use:  "delete <id>",
	Short: "Delete a webhook by ID",
	Args: cobra.ExactArgs(1),
	Run:  runWebhookDelete,
}

var webhookRegenerateSecretCmd = &cobra.Command{
	Use:  "regenerate-secret <id>",
	Short: "Regenerate the secret for a webhook",
	Args: cobra.ExactArgs(1),
	Run:  runWebhookRegenerateSecret,
}

func init() {
	webhookListCmd.Flags().StringVar(&webhookFilterType, "type", "", `Filter by webhook type: "github" or "custom"`)
	webhookListCmd.Flags().StringVar(&webhookFilterStatus, "status", "", `Filter by status: "active" or "paused"`)
	webhookListCmd.Flags().StringVar(&webhookFilterScope, "scope", "", `Filter by scope: "user" or "team"`)
	webhookListCmd.Flags().StringVar(&webhookFilterTeamID, "team-id", "", "Filter by team ID")

	webhookCreateCmd.Flags().StringVarP(&webhookFile, "file", "f", "", `Path to JSON file, or "-" for stdin`)
	webhookApplyCmd.Flags().StringVarP(&webhookFile, "file", "f", "", `Path to JSON file, or "-" for stdin`)

	webhookCmd.AddCommand(webhookListCmd, webhookGetCmd, webhookCreateCmd, webhookApplyCmd, webhookDeleteCmd, webhookRegenerateSecretCmd)
	ClientCmd.AddCommand(webhookCmd)
}

func runWebhookList(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	opts := &client.ListWebhooksOptions{
		Type:   webhookFilterType,
		Status: webhookFilterStatus,
		Scope:  webhookFilterScope,
		TeamID: webhookFilterTeamID,
	}

	result, err := c.ListWebhooks(ctx, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing webhooks: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runWebhookGet(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	result, err := c.GetWebhook(ctx, args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting webhook %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runWebhookCreate(cmd *cobra.Command, args []string) {
	data, err := readJSONInput(webhookFile)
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
	result, err := c.CreateWebhook(ctx, data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating webhook: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runWebhookApply(cmd *cobra.Command, args []string) {
	data, err := readJSONInput(webhookFile)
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
	result, err := c.ApplyWebhook(ctx, args[0], data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error applying webhook %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}

func runWebhookDelete(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := c.DeleteWebhook(ctx, args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting webhook %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Printf("Webhook %s deleted successfully\n", args[0])
}

func runWebhookRegenerateSecret(cmd *cobra.Command, args []string) {
	c, err := resolveBaseClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n%s\n", err, endpointHint)
		os.Exit(1)
	}

	ctx := context.Background()
	result, err := c.RegenerateWebhookSecret(ctx, args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error regenerating secret for webhook %q: %v\n", args[0], err)
		os.Exit(1)
	}

	fmt.Println(prettyJSONOutput(result))
}
