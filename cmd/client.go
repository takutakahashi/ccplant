package cmd

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/takutakahashi/ccplant/pkg/client"
)

var (
	endpoint      string
	sessionID     string
	confirmDelete bool
)

var (
	taskTitle         string
	taskDescription   string
	taskType          string
	taskScope         string
	taskTeamID        string
	taskGroupID       string
	taskStatus        string
	taskNewSessionID  string
	taskFilterStatus  string
	taskFilterType    string
	taskFilterScope   string
	taskFilterTeamID  string
	taskFilterGroupID string
	taskLinks         []string
)

var (
	memoryTitle       string
	memoryContent     string
	memoryContentFile string
	memoryScope       string
	memoryTeamID      string
	memoryTags        []string
	memoryExcludeTags []string
	memoryKeys        []string
	memoryFormat      string
	memoryUnion       bool
)

var (
	memorySaveSessionScope  string
	memorySaveSessionTeamID string
)

var (
	summarizeDraftsSourceSessionID string
	summarizeDraftsScope           string
	summarizeDraftsTeamID          string
	summarizeDraftsKeys            []string
)

var (
	clientNotifyTitle     string
	clientNotifyBody      string
	clientNotifySessionID string
	clientNotifyUserID    string
	clientNotifyURL       string
)

var cycleMaxCount int

func resolveClient() (*client.Client, string, error) {
	resolvedEndpoint := endpoint
	resolvedSessionID := sessionID

	if resolvedEndpoint == "" {
		envEndpoint, err := client.EndpointFromEnv()
		if err != nil {
			return nil, "", fmt.Errorf("--endpoint not specified and %w", err)
		}
		resolvedEndpoint = envEndpoint
	}

	if resolvedSessionID == "" {
		resolvedSessionID = os.Getenv("AGENTAPI_SESSION_ID")
		if resolvedSessionID == "" {
			return nil, "", fmt.Errorf("--session-id not specified and AGENTAPI_SESSION_ID is not set")
		}
	}

	apiKey := os.Getenv("AGENTAPI_KEY")
	c := client.NewClient(resolvedEndpoint, client.WithAPIKeyAuth(apiKey))
	return c, resolvedSessionID, nil
}

func resolveMemoryClient() (*client.Client, error) {
	resolvedEndpoint := endpoint
	if resolvedEndpoint == "" {
		envEndpoint, err := client.EndpointFromEnv()
		if err != nil {
			return nil, fmt.Errorf("--endpoint not specified and %w", err)
		}
		resolvedEndpoint = envEndpoint
	}

	apiKey := os.Getenv("AGENTAPI_KEY")
	return client.NewClient(resolvedEndpoint, client.WithAPIKeyAuth(apiKey)), nil
}

func resolveBaseClient() (*client.Client, error) {
	resolvedEndpoint := endpoint
	if resolvedEndpoint == "" {
		envEndpoint, err := client.EndpointFromEnv()
		if err != nil {
			return nil, fmt.Errorf("--endpoint not specified and %w", err)
		}
		resolvedEndpoint = envEndpoint
	}
	apiKey := os.Getenv("AGENTAPI_KEY")
	return client.NewClient(resolvedEndpoint, client.WithAPIKeyAuth(apiKey)), nil
}

func parseKeyValueFlags(flags []string) (map[string]string, error) {
	result := make(map[string]string, len(flags))
	for _, f := range flags {
		parts := strings.SplitN(f, "=", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid key=value format: %q", f)
		}
		result[parts[0]] = parts[1]
	}
	return result, nil
}

func readJSONInput(file string) ([]byte, error) {
	if file == "-" || file == "" {
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return nil, fmt.Errorf("failed to read from stdin: %w", err)
		}
		return data, nil
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %q: %w", file, err)
	}
	return data, nil
}

func prettyJSONOutput(data []byte) string {
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return string(data)
	}
	if err := enc.Encode(v); err != nil {
		return string(data)
	}
	return strings.TrimRight(buf.String(), "\n")
}

func readContentFlag(content, contentFile string) (string, error) {
	if contentFile != "" {
		data, err := os.ReadFile(contentFile)
		if err != nil {
			return "", fmt.Errorf("failed to read content file %q: %w", contentFile, err)
		}
		return string(data), nil
	}
	return content, nil
}

func formatMemoriesMarkdown(memories []*client.MemoryEntry) string {
	if len(memories) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, m := range memories {
		if i > 0 {
			sb.WriteString("\n---\n\n")
		}
		sb.WriteString("## ")
		sb.WriteString(m.Title)
		sb.WriteString("\n\n")
		sb.WriteString(m.Content)
		sb.WriteString("\n")
	}
	return sb.String()
}

func buildSessionMemoryContent(sessionID, repo, trigger string, messages []client.Message) string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "## Session: %s\n", sessionID)
	fmt.Fprintf(&sb, "**Date**: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	if repo != "" {
		fmt.Fprintf(&sb, "**Repository**: %s\n", repo)
	}
	fmt.Fprintf(&sb, "**Triggered by**: %s\n", trigger)
	fmt.Fprintf(&sb, "**Message count**: %d\n\n", len(messages))
	sb.WriteString("### Conversation\n\n")

	for _, msg := range messages {
		role := msg.Role
		if role == "" {
			role = msg.Type
		}
		if ts := msg.GetTimestamp(); ts != nil {
			fmt.Fprintf(&sb, "**[%s] %s**:\n", ts.Format("15:04:05"), role)
		} else {
			fmt.Fprintf(&sb, "**%s**:\n", role)
		}
		sb.WriteString(msg.Content)
		sb.WriteString("\n\n")
	}

	return sb.String()
}

func buildSummarizationMessage(sourceSessionID, today string) string {
	return fmt.Sprintf(
		"前のセッション（セッション ID: %s）のドラフトメモリをサマライズし、メモリを更新してください。\n\n"+
			"## 作業手順\n\n"+
			"1. `list_memories` ツールで以下の条件のメモリを取得してください\n"+
			"   - タグ: `session-id=%s` かつ `draft=true`\n"+
			"2. ドラフトの会話ログから重要な情報・決定事項・知見を抽出してください\n"+
			"3. 対応するメインメモリを探してください（同じ memory_key タグを持ち `draft` タグのないもの）\n"+
			"   - 存在しない場合は新規作成してください\n"+
			"4. メインメモリを次の方針で更新してください\n"+
			"   - 本日（%s）の日付スナップショットセクションを追加し、抽出した重要情報を記録\n"+
			"   - 重複・陳腐化した内容は削除\n"+
			"   - 将来的に参照価値の高い決定事項・知見を優先して残す\n"+
			"5. ドラフトメモリを `delete_memory` ツールで削除してください\n\n"+
			"ドラフトメモリが見つからない場合はその旨を確認して終了してください。",
		sourceSessionID, sourceSessionID, today,
	)
}

func waitForStable(ctx context.Context, c *client.Client, sID string) error {
	const (
		pollInterval = 2 * time.Second
		timeout      = 120 * time.Second
	)
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		statusResp, err := c.GetStatus(ctx, sID)
		if err == nil && statusResp.Status == "stable" {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pollInterval):
		}
	}
	return fmt.Errorf("session did not become stable within %s", timeout)
}

const endpointHint = `
Hint: configure the endpoint using one of the following methods:
  1. Flag:    --endpoint http://<host>:<port>
  2. Env vars: AGENTAPI_PROXY_SERVICE_HOST=<host> AGENTAPI_PROXY_SERVICE_PORT_HTTP=<port>

Optional authentication:
  AGENTAPI_KEY=<api-key>`

var ClientCmd = &cobra.Command{
	Use:   "client",
	Short: "AgentAPI Client CLI",
	Long:  "Command line client for interacting with AgentAPI endpoints",
}

var cycleCmd = &cobra.Command{
	Use:   "cycle",
	Short: "Send a cycle message read from CYCLE_ENABLED; no-op if the file is absent",
	Args:  cobra.NoArgs,
	RunE:  runCycle,
}

var sendCmd = &cobra.Command{
	Use:  "send [message]",
	Short: "Send a message to the agent",
	Args: cobra.MaximumNArgs(1),
	Run:  runSend,
}

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Get conversation history",
	Run:   runHistory,
}

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Get agent status",
	Run:   runStatus,
}

var eventsCmd = &cobra.Command{
	Use:   "events",
	Short: "Monitor agent events",
	Run:   runEvents,
}

var deleteSessionCmd = &cobra.Command{
	Use:   "delete-session",
	Short: "Delete the current session",
	Run:   runDeleteSession,
}

var memoryCmd = &cobra.Command{
	Use:   "memory",
	Short: "Manage memory entries",
}

var memoryListCmd = &cobra.Command{
	Use:   "list",
	Short: "List memory entries",
	Run:   runMemoryList,
}

var memoryGetCmd = &cobra.Command{
	Use:  "get <id>",
	Short: "Get a memory entry by ID",
	Args: cobra.ExactArgs(1),
	Run:  runMemoryGet,
}

var memoryCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new memory entry",
	Run:   runMemoryCreate,
}

var memoryUpdateCmd = &cobra.Command{
	Use:  "update <id>",
	Short: "Update a memory entry",
	Args: cobra.ExactArgs(1),
	Run:  runMemoryUpdate,
}

var memoryDeleteCmd = &cobra.Command{
	Use:  "delete <id>",
	Short: "Delete a memory entry",
	Args: cobra.ExactArgs(1),
	Run:  runMemoryDelete,
}

var memoryUpsertCmd = &cobra.Command{
	Use:   "upsert",
	Short: "Create or update a memory entry by key tags",
	Run:   runMemoryUpsert,
}

var memorySaveSessionCmd = &cobra.Command{
	Use:   "save-session",
	Short: "Save current session conversation to memory",
	Run:   runMemorySaveSession,
}

var summarizeDraftsCmd = &cobra.Command{
	Use:   "summarize-drafts",
	Short: "Create a one-shot session to summarize draft memories",
	Run:   runSummarizeDrafts,
}

var sendNotificationClientCmd = &cobra.Command{
	Use:   "send-notification",
	Short: "Send a push notification via API",
	RunE:  runClientSendNotification,
}

var taskCmd = &cobra.Command{
	Use:   "task",
	Short: "Manage tasks",
}

var taskCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new task",
	Run:   runTaskCreate,
}

var taskListCmd = &cobra.Command{
	Use:   "list",
	Short: "List tasks",
	Run:   runTaskList,
}

var taskGetCmd = &cobra.Command{
	Use:  "get <taskId>",
	Short: "Get a task by ID",
	Args: cobra.ExactArgs(1),
	Run:  runTaskGet,
}

var taskUpdateCmd = &cobra.Command{
	Use:  "update <taskId>",
	Short: "Update a task",
	Args: cobra.ExactArgs(1),
	Run:  runTaskUpdate,
}

var taskDeleteCmd = &cobra.Command{
	Use:  "delete <taskId>",
	Short: "Delete a task",
	Args: cobra.ExactArgs(1),
	Run:  runTaskDelete,
}

func init() {
	ClientCmd.PersistentFlags().StringVarP(&endpoint, "endpoint", "e", "", "AgentAPI endpoint URL")
	ClientCmd.PersistentFlags().StringVarP(&sessionID, "session-id", "s", "", "Session ID for the agent")

	deleteSessionCmd.Flags().BoolVar(&confirmDelete, "confirm", false, "Skip confirmation prompt")

	taskCreateCmd.Flags().StringVar(&taskTitle, "title", "", "Task title (required)")
	taskCreateCmd.Flags().StringVar(&taskDescription, "description", "", "Task description")
	taskCreateCmd.Flags().StringVar(&taskType, "task-type", "agent", `Task type: "user" or "agent"`)
	taskCreateCmd.Flags().StringVar(&taskScope, "scope", "user", `Task scope: "user" or "team"`)
	taskCreateCmd.Flags().StringVar(&taskTeamID, "team-id", "", "Team ID (required when scope is 'team')")
	taskCreateCmd.Flags().StringVar(&taskGroupID, "group-id", "", "Task group ID (optional)")
	taskCreateCmd.Flags().StringArrayVar(&taskLinks, "link", nil, `Link to associate. Format: "url" or "url|title". Repeatable.`)

	taskListCmd.Flags().StringVar(&taskFilterScope, "scope", "", `Filter by scope`)
	taskListCmd.Flags().StringVar(&taskFilterTeamID, "team-id", "", "Filter by team ID")
	taskListCmd.Flags().StringVar(&taskFilterGroupID, "group-id", "", "Filter by group ID")
	taskListCmd.Flags().StringVar(&taskFilterStatus, "status", "", `Filter by status`)
	taskListCmd.Flags().StringVar(&taskFilterType, "task-type", "", `Filter by type`)

	taskUpdateCmd.Flags().StringVar(&taskTitle, "title", "", "New title")
	taskUpdateCmd.Flags().StringVar(&taskDescription, "description", "", "New description")
	taskUpdateCmd.Flags().StringVar(&taskStatus, "status", "", `New status: "todo" or "done"`)
	taskUpdateCmd.Flags().StringVar(&taskGroupID, "group-id", "", "New group ID")
	taskUpdateCmd.Flags().StringVar(&taskNewSessionID, "session-id-new", "", "New session ID")

	taskCmd.AddCommand(taskCreateCmd, taskListCmd, taskGetCmd, taskUpdateCmd, taskDeleteCmd)

	memoryListCmd.Flags().StringVar(&memoryScope, "scope", "user", `Memory scope: "user" or "team"`)
	memoryListCmd.Flags().StringVar(&memoryTeamID, "team-id", "", "Team ID")
	memoryListCmd.Flags().StringArrayVar(&memoryTags, "tag", nil, "Tag filter in key=value format. Repeatable.")
	memoryListCmd.Flags().StringArrayVar(&memoryExcludeTags, "exclude-tag", nil, "Exclude tag filter in key=value format. Repeatable.")
	memoryListCmd.Flags().StringVar(&memoryFormat, "format", "json", `Output format: "json", "markdown", or "content"`)
	memoryListCmd.Flags().BoolVar(&memoryUnion, "union", false, "OR logic: return memories matching ANY specified tag")

	memoryCreateCmd.Flags().StringVar(&memoryTitle, "title", "", "Memory title (required)")
	memoryCreateCmd.Flags().StringVar(&memoryContent, "content", "", "Memory content")
	memoryCreateCmd.Flags().StringVar(&memoryContentFile, "content-file", "", "Path to file containing memory content")
	memoryCreateCmd.Flags().StringVar(&memoryScope, "scope", "user", `Memory scope`)
	memoryCreateCmd.Flags().StringVar(&memoryTeamID, "team-id", "", "Team ID")
	memoryCreateCmd.Flags().StringArrayVar(&memoryTags, "tag", nil, "Tag in key=value format. Repeatable.")

	memoryUpdateCmd.Flags().StringVar(&memoryTitle, "title", "", "New title")
	memoryUpdateCmd.Flags().StringVar(&memoryContent, "content", "", "New content")
	memoryUpdateCmd.Flags().StringVar(&memoryContentFile, "content-file", "", "Path to file with new content")
	memoryUpdateCmd.Flags().StringArrayVar(&memoryTags, "tag", nil, "New tags in key=value format. Repeatable.")

	memoryUpsertCmd.Flags().StringVar(&memoryTitle, "title", "", "Memory title (required)")
	memoryUpsertCmd.Flags().StringVar(&memoryContent, "content", "", "Memory content")
	memoryUpsertCmd.Flags().StringVar(&memoryContentFile, "content-file", "", "Path to file with content")
	memoryUpsertCmd.Flags().StringVar(&memoryScope, "scope", "user", `Memory scope`)
	memoryUpsertCmd.Flags().StringVar(&memoryTeamID, "team-id", "", "Team ID")
	memoryUpsertCmd.Flags().StringArrayVar(&memoryKeys, "key", nil, "Key tag in key=value format. Repeatable.")
	memoryUpsertCmd.Flags().StringArrayVar(&memoryTags, "tag", nil, "Additional tag in key=value format. Repeatable.")

	memorySaveSessionCmd.Flags().StringVar(&memorySaveSessionScope, "scope", "user", `Memory scope`)
	memorySaveSessionCmd.Flags().StringVar(&memorySaveSessionTeamID, "team-id", "", "Team ID")

	memoryCmd.AddCommand(memoryListCmd, memoryGetCmd, memoryCreateCmd, memoryUpdateCmd, memoryDeleteCmd, memoryUpsertCmd, memorySaveSessionCmd)

	summarizeDraftsCmd.Flags().StringVar(&summarizeDraftsSourceSessionID, "source-session-id", "", "Session ID whose draft memories should be summarized (required)")
	summarizeDraftsCmd.Flags().StringVar(&summarizeDraftsScope, "scope", "user", `Memory scope`)
	summarizeDraftsCmd.Flags().StringVar(&summarizeDraftsTeamID, "team-id", "", "Team ID")
	summarizeDraftsCmd.Flags().StringArrayVar(&summarizeDraftsKeys, "key", nil, "Memory key tag in key=value format. Repeatable.")

	sendNotificationClientCmd.Flags().StringVar(&clientNotifyTitle, "title", "", "Notification title (required)")
	sendNotificationClientCmd.Flags().StringVar(&clientNotifyBody, "body", "", "Notification body (required)")
	sendNotificationClientCmd.Flags().StringVar(&clientNotifySessionID, "notify-session-id", "", "Session ID whose subscribers will receive the notification")
	sendNotificationClientCmd.Flags().StringVar(&clientNotifyUserID, "notify-user-id", "", "User ID to send the notification to")
	sendNotificationClientCmd.Flags().StringVar(&clientNotifyURL, "url", "", "Notification click URL (optional, passed in body)")

	cycleCmd.Flags().IntVar(&cycleMaxCount, "max-count", 10, "Maximum number of cycles (0 = unlimited, default: 10)")

	ClientCmd.AddCommand(cycleCmd, sendCmd, historyCmd, statusCmd, eventsCmd, deleteSessionCmd, summarizeDraftsCmd, sendNotificationClientCmd, taskCmd, memoryCmd)
}

const (
	cycleEnabledPath = "/tmp/check/CYCLE_ENABLED"
	cycleCountPath   = "/tmp/check/CYCLE_COUNT"
)

const cycleConditionCheckSuffix = `

---
⚠️ [cycle セッション] このメッセージを受け取ったら、まず上記の達成条件を確認してください。
条件をすべて満たしている場合は、追加の作業は行わずに直ちに以下のコマンドを実行してサイクルを終了させてください:

` + "```" + `bash
rm -f /tmp/check/CYCLE_ENABLED
` + "```" + `

条件を満たしていない場合は、引き続き作業を行ってください。`

func readCycleCount() (int, error) {
	data, err := os.ReadFile(cycleCountPath)
	if os.IsNotExist(err) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("failed to read cycle count: %w", err)
	}
	var count int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(data)), "%d", &count); err != nil {
		return 0, fmt.Errorf("invalid cycle count in %s: %w", cycleCountPath, err)
	}
	return count, nil
}

func writeCycleCount(count int) error {
	if err := os.MkdirAll("/tmp/check", 0o755); err != nil {
		return fmt.Errorf("failed to create /tmp/check: %w", err)
	}
	if err := os.WriteFile(cycleCountPath, []byte(fmt.Sprintf("%d\n", count)), 0o644); err != nil {
		return fmt.Errorf("failed to write cycle count: %w", err)
	}
	return nil
}

func runCycle(cmd *cobra.Command, args []string) error {
	messageBytes, err := os.ReadFile(cycleEnabledPath)
	if os.IsNotExist(err) {
		fmt.Println("CYCLE_ENABLED not found, skipping cycle")
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to read %s: %w", cycleEnabledPath, err)
	}

	message := strings.TrimSpace(string(messageBytes))
	if message == "" {
		return fmt.Errorf("%s exists but is empty; write the cycle message into it", cycleEnabledPath)
	}

	if cycleMaxCount > 0 {
		count, err := readCycleCount()
		if err != nil {
			return err
		}
		if count >= cycleMaxCount {
			fmt.Printf("Cycle count limit reached (%d/%d), removing CYCLE_ENABLED\n", count, cycleMaxCount)
			_ = os.Remove(cycleEnabledPath)
			return nil
		}
		if err := writeCycleCount(count + 1); err != nil {
			return err
		}
		fmt.Printf("Cycle count: %d/%d\n", count+1, cycleMaxCount)
	}

	c, resolvedSessionID, err := resolveClient()
	if err != nil {
		return fmt.Errorf("failed to resolve client: %w", err)
	}

	ctx := context.Background()
	if err := waitForStable(ctx, c, resolvedSessionID); err != nil {
		return fmt.Errorf("timed out waiting for stable status: %w", err)
	}

	msg := &client.Message{
		Content: message + cycleConditionCheckSuffix,
		Type:    "user",
	}

	msgResp, err := c.SendMessage(ctx, resolvedSessionID, msg)
	if err != nil {
		return fmt.Errorf("error sending message: %w", err)
	}

	if msgResp.OK {
		fmt.Println("Message sent successfully")
	} else {
		return fmt.Errorf("message was not sent successfully")
	}

	return nil
}

func runSend(cmd *cobra.Command, args []string) {
	c, resolvedSessionID, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var message string
	if len(args) > 0 {
		message = args[0]
	} else {
		fmt.Print("Enter message: ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			message = scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
			return
		}
	}

	if message == "" {
		fmt.Fprintf(os.Stderr, "Message cannot be empty\n")
		return
	}

	ctx := context.Background()
	msg := &client.Message{Content: message, Type: "user"}
	msgResp, err := c.SendMessage(ctx, resolvedSessionID, msg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error sending message: %v\n", err)
		return
	}

	if msgResp.OK {
		fmt.Printf("Message sent successfully\n")
	} else {
		fmt.Fprintf(os.Stderr, "Message was not sent successfully\n")
	}
}

func runHistory(cmd *cobra.Command, args []string) {
	c, resolvedSessionID, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	messagesResp, err := c.GetMessages(ctx, resolvedSessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting history: %v\n", err)
		return
	}

	fmt.Printf("Conversation History (%d messages):\n", len(messagesResp.Messages))
	for _, msg := range messagesResp.Messages {
		ts := ""
		if msg.Timestamp != nil {
			ts = msg.Timestamp.Format("15:04:05")
		}
		fmt.Printf("[%s] %s: %s\n", ts, msg.Role, msg.Content)
	}
}

func runStatus(cmd *cobra.Command, args []string) {
	c, resolvedSessionID, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	statusResp, err := c.GetStatus(ctx, resolvedSessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting status: %v\n", err)
		return
	}

	fmt.Printf("Agent Status: %s\n", statusResp.Status)
}

func runEvents(cmd *cobra.Command, args []string) {
	c, resolvedSessionID, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	eventChan, errorChan := c.StreamEvents(ctx, resolvedSessionID)

	fmt.Println("Monitoring events... (Press Ctrl+C to stop)")

	for {
		select {
		case event, ok := <-eventChan:
			if !ok {
				return
			}
			if strings.HasPrefix(event, "data: ") {
				data := strings.TrimPrefix(event, "data: ")
				fmt.Printf("[EVENT] %s\n", data)
			}
		case err, ok := <-errorChan:
			if !ok {
				return
			}
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error reading events: %v\n", err)
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

func runTaskCreate(cmd *cobra.Command, args []string) {
	if taskTitle == "" {
		fmt.Fprintf(os.Stderr, "Error: --title flag is required\n")
		os.Exit(1)
	}

	c, resolvedSessionID, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	links := make([]client.TaskLink, 0, len(taskLinks))
	for _, l := range taskLinks {
		parts := strings.SplitN(l, "|", 2)
		link := client.TaskLink{URL: parts[0]}
		if len(parts) == 2 {
			link.Title = parts[1]
		}
		links = append(links, link)
	}

	req := &client.CreateTaskRequest{
		Title:       taskTitle,
		Description: taskDescription,
		TaskType:    taskType,
		Scope:       taskScope,
		TeamID:      taskTeamID,
		GroupID:     taskGroupID,
		Links:       links,
	}

	taskResp, err := c.CreateTask(ctx, resolvedSessionID, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating task: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(taskResp, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runTaskList(cmd *cobra.Command, args []string) {
	c, _, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	opts := &client.ListTasksOptions{
		Scope:    taskFilterScope,
		TeamID:   taskFilterTeamID,
		GroupID:  taskFilterGroupID,
		Status:   taskFilterStatus,
		TaskType: taskFilterType,
	}

	listResp, err := c.ListTasks(ctx, opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing tasks: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Tasks (%d total):\n", listResp.Total)
	for _, t := range listResp.Tasks {
		fmt.Printf("  [%s] %s (%s/%s) session=%s\n", t.Status, t.Title, t.TaskType, t.Scope, t.SessionID)
	}
}

func runTaskGet(cmd *cobra.Command, args []string) {
	c, _, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	taskResp, err := c.GetTask(ctx, args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting task: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(taskResp, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runTaskUpdate(cmd *cobra.Command, args []string) {
	c, _, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	req := &client.UpdateTaskRequest{}
	if cmd.Flags().Changed("title") {
		req.Title = &taskTitle
	}
	if cmd.Flags().Changed("description") {
		req.Description = &taskDescription
	}
	if cmd.Flags().Changed("status") {
		req.Status = &taskStatus
	}
	if cmd.Flags().Changed("group-id") {
		req.GroupID = &taskGroupID
	}
	if cmd.Flags().Changed("session-id-new") {
		req.SessionID = &taskNewSessionID
	}

	taskResp, err := c.UpdateTask(ctx, args[0], req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error updating task: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(taskResp, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runTaskDelete(cmd *cobra.Command, args []string) {
	c, _, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := c.DeleteTask(ctx, args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting task: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Task %s deleted successfully\n", args[0])
}

func runMemoryList(cmd *cobra.Command, args []string) {
	c, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	tags, err := parseKeyValueFlags(memoryTags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid --tag flag: %v\n", err)
		os.Exit(1)
	}

	excludeTags, err := parseKeyValueFlags(memoryExcludeTags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid --exclude-tag flag: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	var listResp *client.MemoryListResponse
	if memoryUnion && len(tags) > 0 {
		listResp, err = c.ListMemoriesUnion(ctx, memoryScope, memoryTeamID, tags)
	} else {
		listResp, err = c.ListMemories(ctx, memoryScope, memoryTeamID, tags, excludeTags)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing memories: %v\n", err)
		os.Exit(1)
	}

	switch memoryFormat {
	case "markdown":
		fmt.Print(formatMemoriesMarkdown(listResp.Memories))
	case "content":
		for _, m := range listResp.Memories {
			fmt.Println(m.Content)
		}
	default:
		out, err := json.MarshalIndent(listResp, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(out))
	}
}

func runMemoryGet(cmd *cobra.Command, args []string) {
	c, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	entry, err := c.GetMemory(ctx, args[0])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting memory: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runMemoryCreate(cmd *cobra.Command, args []string) {
	if memoryTitle == "" {
		fmt.Fprintf(os.Stderr, "Error: --title flag is required\n")
		os.Exit(1)
	}

	content, err := readContentFlag(memoryContent, memoryContentFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	tags, err := parseKeyValueFlags(memoryTags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid --tag flag: %v\n", err)
		os.Exit(1)
	}

	c, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	req := &client.CreateMemoryRequest{
		Title:   memoryTitle,
		Content: content,
		Scope:   memoryScope,
		TeamID:  memoryTeamID,
		Tags:    tags,
	}

	entry, err := c.CreateMemory(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating memory: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runMemoryUpdate(cmd *cobra.Command, args []string) {
	content, err := readContentFlag(memoryContent, memoryContentFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	c, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	req := &client.UpdateMemoryRequest{}

	if cmd.Flags().Changed("title") {
		req.Title = memoryTitle
	}
	if cmd.Flags().Changed("content") || cmd.Flags().Changed("content-file") {
		req.Content = content
	}
	if cmd.Flags().Changed("tag") {
		tags, err := parseKeyValueFlags(memoryTags)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --tag flag: %v\n", err)
			os.Exit(1)
		}
		req.Tags = tags
	}

	entry, err := c.UpdateMemory(ctx, args[0], req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error updating memory: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runMemoryDelete(cmd *cobra.Command, args []string) {
	c, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	if err := c.DeleteMemory(ctx, args[0]); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting memory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Memory %s deleted successfully\n", args[0])
}

func runMemoryUpsert(cmd *cobra.Command, args []string) {
	if memoryTitle == "" {
		fmt.Fprintf(os.Stderr, "Error: --title flag is required\n")
		os.Exit(1)
	}

	content, err := readContentFlag(memoryContent, memoryContentFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	keyTags, err := parseKeyValueFlags(memoryKeys)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid --key flag: %v\n", err)
		os.Exit(1)
	}

	if len(memoryTags) > 0 {
		extraTags, err := parseKeyValueFlags(memoryTags)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: invalid --tag flag: %v\n", err)
			os.Exit(1)
		}
		for k, v := range extraTags {
			if _, exists := keyTags[k]; !exists {
				keyTags[k] = v
			}
		}
	}

	c, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()
	entry, err := c.UpsertMemory(ctx, memoryScope, memoryTeamID, memoryTitle, content, keyTags)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error upserting memory: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runMemorySaveSession(cmd *cobra.Command, args []string) {
	if os.Getenv("AGENTAPI_MEMORY_SAVE_ON_SHUTDOWN") != "true" {
		fmt.Println("AGENTAPI_MEMORY_SAVE_ON_SHUTDOWN is not set to true, skipping memory save")
		return
	}

	ctx := context.Background()

	c, resolvedSessionID, err := resolveClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	messagesResp, err := c.GetMessages(ctx, resolvedSessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting messages: %v\n", err)
		os.Exit(1)
	}

	if len(messagesResp.Messages) == 0 {
		fmt.Println("No messages in session, skipping memory save")
		return
	}

	var sessionTags map[string]string
	sessionInfo, err := c.GetSessionByID(ctx, resolvedSessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not retrieve session info (tags will be omitted): %v\n", err)
		sessionTags = make(map[string]string)
	} else {
		if sessionInfo.Tags != nil {
			sessionTags = sessionInfo.Tags
		} else {
			sessionTags = make(map[string]string)
		}
	}

	repo := os.Getenv("AGENTAPI_REPO_FULLNAME")
	teamID := memorySaveSessionTeamID
	if teamID == "" {
		teamID = os.Getenv("AGENTAPI_TEAM_ID")
	}

	scope := memorySaveSessionScope
	if scope == "user" && teamID != "" {
		scope = "team"
	}

	tags := map[string]string{
		"session_id": resolvedSessionID,
		"date":       time.Now().Format("2006-01-02"),
	}
	if repo != "" {
		tags["repo"] = repo
	}
	for _, key := range []string{"schedule_id", "webhook_id", "slackbot_id"} {
		if v := sessionTags[key]; v != "" {
			tags[key] = v
		}
	}

	trigger := "manual"
	switch {
	case tags["schedule_id"] != "":
		trigger = "schedule:" + tags["schedule_id"]
	case tags["webhook_id"] != "":
		trigger = "webhook:" + tags["webhook_id"]
	case tags["slackbot_id"] != "":
		trigger = "slackbot:" + tags["slackbot_id"]
	}

	content := buildSessionMemoryContent(resolvedSessionID, repo, trigger, messagesResp.Messages)

	shortID := resolvedSessionID
	if len(shortID) > 8 {
		shortID = shortID[:8]
	}
	title := fmt.Sprintf("Session %s (%s)", shortID, time.Now().Format("2006-01-02"))

	mc, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	req := &client.CreateMemoryRequest{
		Title:   title,
		Content: content,
		Scope:   scope,
		TeamID:  teamID,
		Tags:    tags,
	}

	entry, err := mc.CreateMemory(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating memory: %v\n", err)
		os.Exit(1)
	}

	out, err := json.MarshalIndent(entry, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error formatting response: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(string(out))
}

func runSummarizeDrafts(cmd *cobra.Command, args []string) {
	if summarizeDraftsSourceSessionID == "" {
		fmt.Fprintf(os.Stderr, "Error: --source-session-id is required\n")
		os.Exit(1)
	}

	c, err := resolveMemoryClient()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	today := time.Now().Format("2006-01-02")
	initialMessage := buildSummarizationMessage(summarizeDraftsSourceSessionID, today)

	ctx := context.Background()
	req := &client.StartRequest{
		Scope:  summarizeDraftsScope,
		TeamID: summarizeDraftsTeamID,
		Params: &client.StartParams{
			Message: initialMessage,
			Oneshot: true,
		},
	}

	resp, err := c.Start(ctx, req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating summarization session: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Summarization session created: %s\n", resp.SessionID)
}

func runDeleteSession(cmd *cobra.Command, args []string) {
	c, config, err := client.NewClientFromEnv()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if !confirmDelete {
		fmt.Printf("Are you sure you want to delete session %s? [y/N]: ", config.SessionID)
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			response := strings.ToLower(strings.TrimSpace(scanner.Text()))
			if response != "y" && response != "yes" {
				fmt.Println("Deletion cancelled")
				return
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
			return
		}
	}

	ctx := context.Background()
	resp, err := c.DeleteSession(ctx, config.SessionID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting session: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Session deleted successfully: %s\n", resp.Message)
	fmt.Printf("Session ID: %s\n", resp.SessionID)
}

const notifyRateLimitFile = "/tmp/notify"
const notifyRateLimitCooldown = 3 * time.Minute

func checkNotifyRateLimit() bool {
	data, err := os.ReadFile(notifyRateLimitFile)
	if err != nil {
		return false
	}
	last, err := time.Parse(time.RFC3339, strings.TrimSpace(string(data)))
	if err != nil {
		return false
	}
	return time.Since(last) < notifyRateLimitCooldown
}

func recordNotifySent() {
	_ = os.WriteFile(notifyRateLimitFile, []byte(time.Now().Format(time.RFC3339)), 0o644)
}

func runClientSendNotification(cmd *cobra.Command, args []string) error {
	if clientNotifyTitle == "" {
		return fmt.Errorf("--title is required")
	}
	if clientNotifyBody == "" {
		return fmt.Errorf("--body is required")
	}
	if clientNotifySessionID == "" && clientNotifyUserID == "" {
		return fmt.Errorf("either --notify-session-id or --notify-user-id is required")
	}

	if checkNotifyRateLimit() {
		fmt.Println("Notification skipped (rate limited)")
		return nil
	}

	c, err := resolveMemoryClient()
	if err != nil {
		return fmt.Errorf("failed to resolve client: %w", err)
	}

	req := &client.SendNotificationRequest{
		Title:     clientNotifyTitle,
		Body:      clientNotifyBody,
		SessionID: clientNotifySessionID,
		UserID:    clientNotifyUserID,
	}

	resp, err := c.SendNotification(context.Background(), req)
	if err != nil {
		return fmt.Errorf("failed to send notification: %w", err)
	}

	if resp.Success {
		recordNotifySent()
		fmt.Println("Notification sent successfully")
	} else {
		fmt.Fprintf(os.Stderr, "Notification send failed: %s\n", resp.Message)
		os.Exit(1)
	}
	return nil
}
