## meta messenger reply

Send a Messenger text reply (remote side effect)

### Synopsis

Send a text reply to a Page-scoped person ID, not a conversation ID. Meta normally accepts replies only within 24 hours of the person's latest message.

```
meta messenger reply PERSON_ID [flags]
```

### Examples

```
  meta messenger reply 1234567890 --message 'Thanks for writing!' --dry-run
```

### Options

```
  -h, --help              help for reply
      --message string    reply text
      --reply-to string   message ID to quote in the reply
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

* [meta messenger](meta_messenger.md)	 - Read and answer Page conversations in Messenger

