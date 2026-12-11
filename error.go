package prawnwire

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Codes the SDK itself puts in [Error.Code]. Every other code comes from the
// API.
const (
	// CodeMissingAPIKey means no API key was passed to [New] and
	// PRAWNWIRE_API_KEY is empty. Status is 0.
	CodeMissingAPIKey = "missing_api_key"
	// CodeNetworkError means the request failed before a response arrived: DNS,
	// connection, TLS, a reset, or the caller's context ending. Status is 0.
	CodeNetworkError = "network_error"
	// CodeTimeout means the client timeout elapsed. Status is 0.
	CodeTimeout = "timeout"
	// CodeInvalidResponse means a 2xx answer whose body is not the JSON the
	// route returns. Status is the HTTP status.
	CodeInvalidResponse = "invalid_response"
	// CodeHTTPError means a non-2xx answer whose body is not one of the API's
	// two error shapes, such as a proxy's HTML page.
	CodeHTTPError = "http_error"
)

// Error is the one error type the client returns. Use [errors.As] to reach it:
//
//	var apiErr *prawnwire.Error
//	if errors.As(err, &apiErr) && apiErr.Status == http.StatusTooManyRequests {
//		time.Sleep(apiErr.RetryAfter)
//	}
type Error struct {
	// Status is the HTTP status, or 0 when no response was received or the
	// request was never sent.
	Status int
	// Code is the API's error code, or one of the SDK's own codes (see the
	// Code constants). Agent style errors carry a string such as "not_found"
	// or "daily_cap". Email style errors carry a number, here as its decimal
	// text, such as "405"; NumericCode returns it as an int. The code is not
	// the HTTP status: a refused send is HTTP 422 with code "405".
	Code string
	// Message is a human readable message.
	Message string
	// RetryAfter is the wait the API asked for with Retry-After on an HTTP 429.
	// It is zero when the answer carried none.
	RetryAfter time.Duration

	numericCode int
	numeric     bool
	cause       error
}

// Error implements the error interface. It never includes the API key.
func (e *Error) Error() string {
	if e.Status == 0 {
		return fmt.Sprintf("prawnwire: %s (code %s)", e.Message, e.Code)
	}
	return fmt.Sprintf("prawnwire: %s (status %d, code %s)", e.Message, e.Status, e.Code)
}

// Unwrap returns the underlying error for a network failure or a timeout, and
// nil otherwise.
func (e *Error) Unwrap() error { return e.cause }

// NumericCode returns the code as an integer when the API sent an email style
// error ({"ErrorCode": 405, ...}), and false for a string code.
func (e *Error) NumericCode() (int, bool) { return e.numericCode, e.numeric }

// newResponseError builds the error for a non-2xx answer. It reads the body by
// its shape and not by the route: email style {"ErrorCode", "Message"}, agent
// style {"error": {"code", "message"}}, or neither (a 413 body, a proxy page,
// an empty body), which keeps the generic error.
func newResponseError(status int, body []byte, retryAfter string) *Error {
	e := &Error{
		Status:  status,
		Code:    CodeHTTPError,
		Message: fmt.Sprintf("Request failed with status %d.", status),
	}
	var doc any
	if json.Unmarshal(body, &doc) == nil {
		if obj, ok := doc.(map[string]any); ok {
			if n, ok := obj["ErrorCode"].(float64); ok {
				e.numericCode, e.numeric = int(n), true
				e.Code = strconv.Itoa(e.numericCode)
				if m, ok := obj["Message"].(string); ok {
					e.Message = m
				}
			} else if inner, ok := obj["error"].(map[string]any); ok {
				if c, ok := inner["code"].(string); ok {
					e.Code = c
				}
				if m, ok := inner["message"].(string); ok {
					e.Message = m
				}
			}
		}
	}
	if status == http.StatusTooManyRequests {
		e.RetryAfter = parseRetryAfter(retryAfter)
	}
	return e
}

// parseRetryAfter reads a Retry-After value: whole seconds, or an HTTP date
// (the wait until then, rounded up to whole seconds, never negative). Anything
// else gives zero.
func parseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if isDigits(value) {
		seconds, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return 0
		}
		return time.Duration(seconds) * time.Second
	}
	date, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	wait := time.Until(date)
	if wait <= 0 {
		return 0
	}
	return time.Duration((wait+time.Second-1)/time.Second) * time.Second
}

func isDigits(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return s != ""
}
