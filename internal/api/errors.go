package api

import (
	"encoding/json"
	"fmt"
	"strings"
)

// APIError is a failed Graph API response. When the body carries a Graph error
// code, that code takes priority over the HTTP status for choosing the hint,
// because Meta reuses a few statuses for unrelated failures.
type APIError struct {
	StatusCode int
	Code       int
	Subcode    int
	Message    string
	Type       string
	Details    string
	TraceID    string
	Body       string
}

func (err *APIError) Error() string {
	message := err.Message
	if message == "" {
		message = strings.TrimSpace(err.Body)
	}
	if message == "" {
		message = "request failed"
	}
	trace := ""
	if err.TraceID != "" {
		trace = "; fbtrace_id: " + err.TraceID
	}
	// Meta's user-facing title/message (error_user_title/error_user_msg) is often the
	// most actionable text in the response, e.g. which permission App Review is missing.
	details := ""
	if err.Details != "" {
		details = "; details: " + err.Details
	}
	return fmt.Sprintf("Graph API error (%d/%d): %s%s%s; hint: %s", err.StatusCode, err.Code, message, details, trace, err.Hint())
}

// Hint returns the next step for the operator, keyed by Graph error code first and
// HTTP status second.
func (err *APIError) Hint() string {
	// Graph codes are matched before HTTP statuses: Meta reports throttling as HTTP 403 with
	// code 4/17/32/613, and a status-first switch would send a rate-limited user to App Review.
	switch {
	case err.Code == 190:
		return "run meta auth login and verify the token has not expired"
	case isThrottleCode(err.Code):
		return "rate limited; reduce request volume and wait before retrying"
	case err.Code == 10 || err.Code == 200:
		return "check the app review status and permissions for this account"
	case err.StatusCode == 401:
		return "run meta auth login and verify the token has not expired"
	case err.StatusCode == 403:
		return "check the app review status and permissions for this account"
	case err.StatusCode == 404:
		return "verify the object id with the corresponding list command"
	case err.StatusCode == 429:
		return "rate limited; reduce request volume and wait before retrying"
	case err.StatusCode >= 500:
		return "server error; the failure is usually transient, so retry later"
	default:
		return "rerun with --verbose and inspect permissions and request fields"
	}
}

type graphErrorEnvelope struct {
	Error struct {
		Message     string `json:"message"`
		Type        string `json:"type"`
		Code        int    `json:"code"`
		Subcode     int    `json:"error_subcode"`
		UserTitle   string `json:"error_user_title"`
		UserMessage string `json:"error_user_msg"`
		TraceID     string `json:"fbtrace_id"`
	} `json:"error"`
}

func decodeAPIError(status int, body []byte) error {
	var envelope graphErrorEnvelope
	_ = json.Unmarshal(body, &envelope)
	details := strings.TrimSpace(strings.Join([]string{envelope.Error.UserTitle, envelope.Error.UserMessage}, ": "))
	details = strings.Trim(details, ": ")
	return &APIError{
		StatusCode: status,
		Code:       envelope.Error.Code,
		Subcode:    envelope.Error.Subcode,
		Message:    envelope.Error.Message,
		Type:       envelope.Error.Type,
		Details:    details,
		TraceID:    envelope.Error.TraceID,
		Body:       truncate(string(body), 4096),
	}
}

// isThrottleCode reports the Graph API rate-limiting error codes: 4, 17, 32 and 613
// (app, user, page and custom limits) and the 80000-series business-use-case limits.
// Meta documents these on its rate-limiting reference page; extend the list there first.
func isThrottleCode(code int) bool {
	return code == 4 || code == 17 || code == 32 || code == 613 ||
		(code >= 80000 && code <= 80009) || code == 80014
}

func truncate(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max] + "…"
}
