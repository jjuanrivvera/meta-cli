package commands

import (
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jjuanrivvera/meta-cli/internal/auth"
)

func messengerTest(t *testing.T, handler http.HandlerFunc) (*commandTest, []string) {
	t.Helper()
	test, serverURL := newCommandTest(t, func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, "Bearer page-token", request.Header.Get("Authorization"))
		handler(writer, request)
	})
	test.store.values["default"] = auth.Credential{Token: "user-token", PageToken: "page-token"}
	return test, []string{"--base-url", serverURL, "--page-id", "page-1", "-o", "json", "messenger"}
}

func TestMessengerConversationsListPaginates(t *testing.T) {
	test, prefix := messengerTest(t, func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodGet, request.Method)
		assert.Equal(t, "/v26.0/page-1/conversations", request.URL.Path)
		assert.Equal(t, "messenger", request.URL.Query().Get("platform"))
		assert.Equal(t, "id,updated_time,participants", request.URL.Query().Get("fields"))
		if request.URL.Query().Get("after") == "" {
			_, _ = io.WriteString(writer, `{"data":[{"id":"t_1","participants":{"data":[{"id":"person-1","name":"Example Person"}]}}],"paging":{"cursors":{"after":"next"},"next":"https://example.invalid"}}`)
			return
		}
		assert.Equal(t, "next", request.URL.Query().Get("after"))
		_, _ = io.WriteString(writer, `{"data":[{"id":"t_2"}]}`)
	})
	require.NoError(t, test.run(append(prefix, "conversations", "list", "--all")...))
	assert.Contains(t, test.output.String(), "person-1")
	assert.Contains(t, test.output.String(), "t_2")
}

func TestMessengerMessagesReadOnlyDetailedMessagesByDefault(t *testing.T) {
	test, prefix := messengerTest(t, func(writer http.ResponseWriter, request *http.Request) {
		assert.Equal(t, http.MethodGet, request.Method)
		switch request.URL.Path {
		case "/v26.0/t_1/messages":
			assert.Equal(t, "20", request.URL.Query().Get("limit"))
			assert.Equal(t, "cursor-1", request.URL.Query().Get("after"))
			_, _ = io.WriteString(writer, `{"data":[{"id":"m_1","message":"Hello","from":{"id":"person-1"}}]}`)
		case "/v26.0/m_1":
			assert.Contains(t, request.URL.Query().Get("fields"), "reply_to")
			_, _ = io.WriteString(writer, `{"id":"m_1","message":"Hello"}`)
		default:
			http.NotFound(writer, request)
		}
	})
	require.NoError(t, test.run(append(prefix, "messages", "list", "t_1", "--after", "cursor-1")...))
	assert.Contains(t, test.output.String(), "Hello")
	require.NoError(t, test.run(append(prefix, "messages", "get", "m_1")...))
	assert.Contains(t, test.output.String(), "Hello")
}

func TestMessengerReplySendsOneResponse(t *testing.T) {
	calls := 0
	test, prefix := messengerTest(t, func(writer http.ResponseWriter, request *http.Request) {
		calls++
		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, "/v26.0/page-1/messages", request.URL.Path)
		var body map[string]any
		assert.NoError(t, json.NewDecoder(request.Body).Decode(&body))
		assert.Equal(t, map[string]any{
			"recipient": map[string]any{"id": "person-1"}, "messaging_type": "RESPONSE",
			"message": map[string]any{"text": "Hej!"}, "reply_to": map[string]any{"mid": "m_1"},
		}, body)
		_, _ = io.WriteString(writer, `{"recipient_id":"person-1","message_id":"m_2"}`)
	})
	require.NoError(t, test.run(append(prefix, "reply", "person-1", "--message", "Hej!", "--reply-to", "m_1")...))
	assert.Contains(t, test.output.String(), "m_2")
	assert.Equal(t, 1, calls)
}

func TestMessengerReplyIsNotRetried(t *testing.T) {
	calls := 0
	test, prefix := messengerTest(t, func(writer http.ResponseWriter, _ *http.Request) {
		calls++
		writer.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(writer, `{"error":{"message":"temporary","code":2}}`)
	})
	require.Error(t, test.run(append(prefix, "reply", "person-1", "--message", "Hej!")...))
	assert.Equal(t, 1, calls, "a retried reply could reach the person twice")
}

func TestMessengerReplyFailsBeforeSending(t *testing.T) {
	calls := 0
	test, prefix := messengerTest(t, func(http.ResponseWriter, *http.Request) { calls++ })
	require.Error(t, test.run(append(prefix, "reply", "person-1", "--message", "  ")...))
	require.Error(t, test.run(append(prefix, "reply", "", "--message", "Hej!")...))
	require.NoError(t, test.run(append(prefix, "reply", "person-1", "--message", "Hej!", "--dry-run")...))
	assert.Contains(t, test.output.String(), "curl -X")
	assert.NotContains(t, test.output.String(), "page-token")

	test.store.values["default"] = auth.Credential{Token: "user-token"}
	require.ErrorContains(t, test.run(append(prefix, "reply", "person-1", "--message", "Hej!")...), "no Page access token")
	assert.Zero(t, calls)
}

func TestMessengerGuardClassification(t *testing.T) {
	root := NewRootCmd(Dependencies{Store: &memoryStore{values: map[string]auth.Credential{}}, ConfigPath: filepath.Join(t.TempDir(), "config.yaml")})
	kinds := map[string]string{}
	for _, command := range classifyCommands(root) {
		kinds[command.Path] = command.Kind
	}
	assert.Equal(t, guardRead, kinds["messenger conversations list"])
	assert.Equal(t, guardRead, kinds["messenger messages list"])
	assert.Equal(t, guardRead, kinds["messenger messages get"])
	assert.Equal(t, guardApproval, kinds["messenger reply"])
}
