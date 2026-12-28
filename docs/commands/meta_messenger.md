## meta messenger

Read and answer Page conversations in Messenger

### Synopsis

Read and answer a Facebook Page's private Messenger conversations. Requires a Page access token with pages_messaging, pages_manage_metadata, and pages_read_engagement.

```
meta messenger [flags]
```

### Options

```
  -h, --help   help for messenger
```

### Options inherited from parent commands

```
      --account string         named account to use
      --app-id string          Meta app id override
      --base-url string        Graph API base URL
      --business-id string     Meta business id override
      --columns string         comma-separated table or CSV columns
      --dry-run                print equivalent curl requests without sending them
      --filter string          filter result rows with field=value
      --graph-version string   Graph API version
      --instagram-id string    Instagram professional account id override
      --jq string              gojq expression applied before rendering
      --no-color               disable terminal color
  -o, --output string          output format: table, json, yaml, csv, or id (default "table")
      --page-id string         Facebook Page id override
      --phone-id string        WhatsApp phone number id override
      --quiet                  suppress non-result messages
      --sort string            sort result rows by field
      --upload-url string      resumable upload base URL
  -v, --verbose                show request diagnostics
      --waba-id string         WhatsApp Business Account id override
```

### SEE ALSO

* [meta](meta.md)	 - Publish and manage Meta business content
* [meta messenger conversations](meta_messenger_conversations.md)	 - List Page conversations
* [meta messenger messages](meta_messenger_messages.md)	 - Read messages in Page conversations
* [meta messenger reply](meta_messenger_reply.md)	 - Send a Messenger text reply (remote side effect)

