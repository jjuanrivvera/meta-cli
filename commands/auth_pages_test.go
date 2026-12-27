package commands

import (
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthPagesSaveReadsPortfolioOwnedPageDirectly(t *testing.T) {
	pageBody := `{"id":"page-1","name":"Owned Page","access_token":"direct-page-token"}`
	test, serverURL := newCommandTest(t, func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/v26.0/me/accounts":
			_, _ = io.WriteString(writer, `{"data":[]}`)
		case "/v26.0/page-1":
			assert.Contains(t, request.URL.Query().Get("fields"), "access_token")
			_, _ = io.WriteString(writer, pageBody)
		default:
			http.NotFound(writer, request)
		}
	})
	args := []string{"--base-url", serverURL, "--page-id", "page-1", "auth", "pages", "--save", "-o", "json"}
	require.NoError(t, test.run(args...))
	assert.Equal(t, "direct-page-token", test.store.values["default"].PageToken)
	assert.Contains(t, test.output.String(), "Owned Page")
	assert.NotContains(t, test.output.String(), "direct-page-token")

	pageBody = `{"id":"page-1","name":"Owned Page"}`
	require.ErrorContains(t, test.run(args...), "returned no access token")
	assert.Equal(t, "direct-page-token", test.store.values["default"].PageToken, "a failed lookup must keep the stored token")
}
