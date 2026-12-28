package commands

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jjuanrivvera/meta-cli/internal/api"
	"github.com/jjuanrivvera/meta-cli/internal/config"
)

// Graph only returns details for the most recent messages in a conversation; asking for
// older ones fails as if they had been deleted.
const messengerDetailLimit = 20

func init() {
	registerAPI(func(root *cobra.Command, options *globalOptions) {
		messenger := &cobra.Command{
			Use: "messenger", Short: "Read and answer Page conversations in Messenger",
			Long: "Read and answer a Facebook Page's private Messenger conversations. Requires a Page access token with pages_messaging, pages_manage_metadata, and pages_read_engagement.",
		}
		messenger.AddCommand(messengerConversations(options), messengerMessages(options), newOperationCommand(options, messengerReply()))
		root.AddCommand(messenger)
	})
}

func messengerConversations(options *globalOptions) *cobra.Command {
	return newGroup("conversations", "List Page conversations", nil, options, operationSpec{
		Use: "list", Short: "List Messenger conversations for a Page", Kind: kindRead, Args: cobra.NoArgs,
		Long:    "List Messenger conversations for a Page. The participants field holds the Page-scoped person ID that messenger reply expects.",
		Example: "  meta messenger conversations list --limit 10 -o json", Flags: listFlags,
		Columns: []string{"id", "updated_time", "participants"},
		Run: func(command *cobra.Command, _ *globalOptions, client *api.Client, account config.Account, _ []string) (any, error) {
			pageID, err := requireID(account.PageID, "page-id")
			if err != nil {
				return nil, err
			}
			all, limit, after, fields := listValues(command)
			if fields == "" {
				fields = "id,updated_time,participants"
			}
			query := url.Values{"platform": {"messenger"}, "fields": {fields}}
			if after != "" {
				query.Set("after", after)
			}
			return client.List(command.Context(), pageID+"/conversations", query, all, limit)
		},
	})
}

func messengerMessages(options *globalOptions) *cobra.Command {
	const defaultFields = "id,created_time,from,to,message"
	columns := []string{"created_time", "from.name", "message", "id"}
	list := operationSpec{
		Use: "list CONVERSATION_ID", Short: "List messages in a conversation", Kind: kindRead, Args: cobra.ExactArgs(1),
		Long:    "List messages in a conversation. Graph only returns details for the 20 most recent messages, which is the default limit; use --fields id,created_time with --all to enumerate older ones.",
		Example: "  meta messenger messages list t_1234567890", Flags: listFlags, Columns: columns,
		Run: func(command *cobra.Command, _ *globalOptions, client *api.Client, _ config.Account, args []string) (any, error) {
			all, limit, after, fields := listValues(command)
			if fields == "" {
				fields = defaultFields
			}
			if limit == 0 {
				limit = messengerDetailLimit
			}
			query := url.Values{"fields": {fields}}
			if after != "" {
				query.Set("after", after)
			}
			return client.List(command.Context(), args[0]+"/messages", query, all, limit)
		},
	}
	var fields string
	get := operationSpec{
		Use: "get MESSAGE_ID", Short: "Get one message", Kind: kindRead, Args: cobra.ExactArgs(1), Columns: columns,
		Flags: func(command *cobra.Command) {
			command.Flags().StringVar(&fields, "fields", defaultFields+",reply_to", "comma-separated field projection")
		},
		Run: func(command *cobra.Command, _ *globalOptions, client *api.Client, _ config.Account, args []string) (any, error) {
			return client.Read(command.Context(), args[0], url.Values{"fields": {fields}})
		},
	}
	return newGroup("messages", "Read messages in Page conversations", nil, options, list, get)
}

func messengerReply() operationSpec {
	var message, replyTo string
	return operationSpec{
		Use: "reply PERSON_ID", Short: "Send a Messenger text reply (remote side effect)", Kind: kindWrite, Args: cobra.ExactArgs(1),
		Long:    "Send a text reply to a Page-scoped person ID, not a conversation ID. Meta normally accepts replies only within 24 hours of the person's latest message.",
		Example: "  meta messenger reply 1234567890 --message 'Thanks for writing!' --dry-run",
		Columns: []string{"recipient_id", "message_id"},
		Flags: func(command *cobra.Command) {
			command.Flags().StringVar(&message, "message", "", "reply text")
			command.Flags().StringVar(&replyTo, "reply-to", "", "message ID to quote in the reply")
			_ = command.MarkFlagRequired("message")
		},
		Run: func(command *cobra.Command, _ *globalOptions, client *api.Client, account config.Account, args []string) (any, error) {
			pageID, err := requireID(account.PageID, "page-id")
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(args[0]) == "" {
				return nil, fmt.Errorf("person ID must not be empty")
			}
			if strings.TrimSpace(message) == "" {
				return nil, fmt.Errorf("--message must not be empty")
			}
			payload := map[string]any{
				"recipient":      map[string]any{"id": args[0]},
				"messaging_type": "RESPONSE",
				"message":        map[string]any{"text": message},
			}
			if replyTo != "" {
				payload["reply_to"] = map[string]any{"mid": replyTo}
			}
			body, err := json.Marshal(payload)
			if err != nil {
				return nil, err
			}
			return client.Write(command.Context(), pageID+"/messages", nil, body)
		},
	}
}
