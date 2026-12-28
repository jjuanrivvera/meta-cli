## meta messenger conversations list

List Messenger conversations for a Page

### Synopsis

List Messenger conversations for a Page. The participants field holds the Page-scoped person ID that messenger reply expects.

```
meta messenger conversations list [flags]
```

### Examples

```
  meta messenger conversations list --limit 10 -o json
```

### Options

```
      --after string    start after this cursor
      --all             fetch every cursor page
      --fields string   comma-separated field projection
  -h, --help            help for list
      --limit int       items per page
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

* [meta messenger conversations](meta_messenger_conversations.md)	 - List Page conversations

