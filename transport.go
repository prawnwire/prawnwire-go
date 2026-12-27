package prawnwire

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// transport sends requests and turns answers into results and errors. It is
// shared by every service and holds no per-request state.
type transport struct {
	apiKey     string
	baseURL    string
	timeout    time.Duration
	httpClient *http.Client
}

// String and GoString keep the API key out of anything that prints a transport.
func (t *transport) String() string   { return "prawnwire.transport{baseURL: " + t.baseURL + "}" }
func (t *transport) GoString() string { return t.String() }

// request describes one call. path is already percent-encoded.
type request struct {
	method string
	path   string
	query  url.Values
	body   any // nil means no body and no Content-Type
	accept string
	// headers are sent besides the standard ones.
	headers map[string]string
}

type response struct {
	status int
	header http.Header
	body   []byte
}

const unreserved = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.~"

// escape percent-encodes s as one path segment: every byte of its UTF-8 text
// except A-Z a-z 0-9 - _ . ~ becomes %XX with uppercase hex.
func escape(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if strings.IndexByte(unreserved, c) >= 0 {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// exchange performs one round trip and reads the whole body, all inside the
// timeout. A timeout or a network failure becomes an *Error.
func (t *transport) exchange(ctx context.Context, r request) (*response, error) {
	reqCtx := ctx
	if t.timeout > 0 {
		var cancel context.CancelFunc
		reqCtx, cancel = context.WithTimeout(ctx, t.timeout)
		defer cancel()
	}

	var body io.Reader
	if r.body != nil {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(r.body); err != nil {
			return nil, &Error{Code: CodeNetworkError, Message: "Could not encode the request body: " + err.Error(), cause: err}
		}
		body = bytes.NewReader(bytes.TrimRight(buf.Bytes(), "\n"))
	}

	target := t.baseURL + r.path
	if len(r.query) > 0 {
		target += "?" + r.query.Encode()
	}
	req, err := http.NewRequestWithContext(reqCtx, r.method, target, body)
	if err != nil {
		return nil, t.failure(ctx, reqCtx, err)
	}
	req.Header.Set("Authorization", "Bearer "+t.apiKey)
	req.Header.Set("User-Agent", "prawnwire-go/"+Version)
	if r.accept != "" {
		req.Header.Set("Accept", r.accept)
	} else {
		req.Header.Set("Accept", "application/json")
	}
	for name, value := range r.headers {
		req.Header.Set(name, value)
	}
	if r.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return nil, t.failure(ctx, reqCtx, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, t.failure(ctx, reqCtx, err)
	}
	return &response{status: resp.StatusCode, header: resp.Header, body: data}, nil
}

// failure classifies an error from the HTTP library: the client timeout, or
// anything else that stopped a response from arriving.
func (t *transport) failure(ctx, reqCtx context.Context, cause error) *Error {
	if ctx.Err() == nil && errors.Is(reqCtx.Err(), context.DeadlineExceeded) {
		return &Error{
			Code:    CodeTimeout,
			Message: fmt.Sprintf("The request timed out after %d ms.", t.timeout.Milliseconds()),
			cause:   cause,
		}
	}
	return &Error{
		Code:    CodeNetworkError,
		Message: "Could not reach the Prawnwire API: " + cause.Error(),
		cause:   cause,
	}
}

// callJSON sends r and returns the response when it is a 2xx with a JSON body.
func (t *transport) callJSON(ctx context.Context, r request) (*response, error) {
	resp, err := t.exchange(ctx, r)
	if err != nil {
		return nil, err
	}
	if resp.status < 200 || resp.status > 299 {
		return nil, newResponseError(resp.status, resp.body, resp.header.Get("Retry-After"))
	}
	if !json.Valid(resp.body) {
		return nil, &Error{
			Status:  resp.status,
			Code:    CodeInvalidResponse,
			Message: "The API answered with a body that is not valid JSON.",
		}
	}
	return resp, nil
}

// call sends r and decodes a 2xx JSON body into out. A nil out checks only
// that the body is JSON, for routes whose answer is discarded.
func (t *transport) call(ctx context.Context, r request, out any) error {
	resp, err := t.callJSON(ctx, r)
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(resp.body, out); err != nil {
		return &Error{
			Status:  resp.status,
			Code:    CodeInvalidResponse,
			Message: "The API answered with JSON that does not have the expected shape: " + err.Error(),
			cause:   err,
		}
	}
	return nil
}

// callInto is call for a result type T.
func callInto[T any](ctx context.Context, t *transport, r request) (*T, error) {
	out := new(T)
	if err := t.call(ctx, r, out); err != nil {
		return nil, err
	}
	return out, nil
}

// callGeneric is call for the services that take and return JSON objects as maps. A body with "data" and nothing
// else is that data.
func callGeneric[T any](ctx context.Context, t *transport, r request) (T, error) {
	var out T
	resp, err := t.callJSON(ctx, r)
	if err != nil {
		return out, err
	}
	raw := json.RawMessage(resp.body)
	var envelope map[string]json.RawMessage
	if json.Unmarshal(raw, &envelope) == nil && len(envelope) == 1 {
		if data, ok := envelope["data"]; ok {
			raw = data
		}
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, &Error{
			Status:  resp.status,
			Code:    CodeInvalidResponse,
			Message: "The API answered with JSON that does not have the expected shape: " + err.Error(),
			cause:   err,
		}
	}
	return out, nil
}

// requiredBody is the body of a call that always sends one: an empty one when params is nil.
func requiredBody(params map[string]any) any {
	if params == nil {
		return wire{}
	}
	return params
}

// optionalBody is the body of a call that sends none when params is nil.
func optionalBody(params map[string]any) any {
	if params == nil {
		return nil
	}
	return params
}

// queryOf turns the query parameters a caller gave into a query string. A nil value is left out.
func queryOf(query map[string]any) url.Values {
	q := url.Values{}
	for name, value := range query {
		switch v := value.(type) {
		case nil:
		case string:
			q.Set(name, v)
		default:
			q.Set(name, fmt.Sprint(v))
		}
	}
	return q
}

// idempotencyHeader splits the idempotency_key of an event from its body: it travels as a header.
func idempotencyHeader(params map[string]any) (any, map[string]string) {
	body := wire{}
	var headers map[string]string
	for name, value := range params {
		if key, ok := value.(string); ok && name == "idempotency_key" {
			headers = map[string]string{"Idempotency-Key": key}
			continue
		}
		body[name] = value
	}
	return body, headers
}

// download fetches a binary body. A refusal is still the API's JSON error.
func (t *transport) download(ctx context.Context, path string) (*AttachmentDownload, error) {
	resp, err := t.exchange(ctx, request{method: http.MethodGet, path: path, accept: "*/*"})
	if err != nil {
		return nil, err
	}
	if resp.status < 200 || resp.status > 299 {
		return nil, newResponseError(resp.status, resp.body, resp.header.Get("Retry-After"))
	}
	return &AttachmentDownload{
		Content:     resp.body,
		ContentType: resp.header.Get("Content-Type"),
		Filename:    filenameFromDisposition(resp.header.Get("Content-Disposition")),
	}, nil
}

var (
	extendedFilename = regexp.MustCompile(`(?i)filename\*\s*=\s*([A-Za-z0-9._-]*)'[^']*'([^;\s]*)`)
	quotedFilename   = regexp.MustCompile(`(?i)filename\s*=\s*"((?:[^"\\]|\\.)*)"`)
	bareFilename     = regexp.MustCompile(`(?i)filename\s*=\s*([^";\s]+)`)
)

// filenameFromDisposition reads the file name from a Content-Disposition
// header: the percent-decoded UTF-8 filename* parameter (RFC 8187) when
// present, else the quoted filename, else the bare filename, else "".
func filenameFromDisposition(header string) string {
	if m := extendedFilename.FindStringSubmatch(header); m != nil && strings.EqualFold(m[1], "utf-8") {
		if name, err := url.PathUnescape(m[2]); err == nil {
			return name
		}
	}
	if m := quotedFilename.FindStringSubmatch(header); m != nil {
		return strings.NewReplacer(`\"`, `"`, `\\`, `\`).Replace(m[1])
	}
	if m := bareFilename.FindStringSubmatch(header); m != nil {
		return m[1]
	}
	return ""
}

// addString sets a query parameter when s is not empty.
func addString(q url.Values, key, s string) {
	if s != "" {
		q.Set(key, s)
	}
}

// addInt sets a query parameter when n is not nil.
func addInt(q url.Values, key string, n *int) {
	if n != nil {
		q.Set(key, fmt.Sprint(*n))
	}
}
