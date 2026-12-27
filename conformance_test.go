package prawnwire_test

// This file runs the shared, language-neutral conformance suite
// (testdata/cases.json, a copy of conformance/cases.json of the contract)
// against httptest servers. Every case is run; none is skipped.

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode"

	"github.com/prawnwire/prawnwire-go"
)

// The 46 operations of the contract. Every one must have at least one case.
var contractOperations = []string{
	"me", "plans.list", "domains.list", "members.list",
	"emails.send", "emails.sendBatch", "emails.list", "emails.get",
	"suppressions.list", "suppressions.create", "suppressions.delete",
	"contacts.upsert", "contacts.list", "contacts.recent", "contacts.get", "contacts.addTag", "contacts.removeTag",
	"lists.list", "fields.list", "tags.list",
	"hooks.create", "hooks.delete",
	"agentMailboxes.create", "agentMailboxes.list", "agentMailboxes.get", "agentMailboxes.update",
	"agentMailboxes.delete", "agentMailboxes.createKey",
	"agentMailboxes.getPolicy", "agentMailboxes.updatePolicy", "agentMailboxes.replaceRules",
	"agentMailboxes.messages.list", "agentMailboxes.messages.get", "agentMailboxes.messages.send",
	"agentMailboxes.messages.downloadAttachment", "agentMailboxes.messages.move", "agentMailboxes.messages.setLabels",
	"agentMailboxes.threads.list", "agentMailboxes.threads.get",
	"agentWebhooks.create", "agentWebhooks.list", "agentWebhooks.get", "agentWebhooks.delete",
	"agentWebhooks.deliveries", "agentWebhooks.test", "agentWebhooks.resend",
}

type caseFile struct {
	Constants struct {
		APIKey string `json:"apiKey"`
	} `json:"constants"`
	Cases                 []conformanceCase `json:"cases"`
	WebhookSignatureCases []webhookCase     `json:"webhookSignatureCases"`
}

type conformanceCase struct {
	ID          string          `json:"id"`
	Description string          `json:"description"`
	Client      *clientSpec     `json:"client"`
	Operation   string          `json:"operation"`
	Input       json.RawMessage `json:"input"`
	Request     *requestSpec    `json:"request"`
	Response    *responseSpec   `json:"response"`
	Expect      expectSpec      `json:"expect"`
}

type clientSpec struct {
	APIKey    json.RawMessage   `json:"apiKey"` // absent: the default key; null: no key
	Env       map[string]string `json:"env"`
	BaseURL   *string           `json:"baseUrl"`
	TimeoutMs *int              `json:"timeoutMs"`
}

type requestSpec struct {
	Method       string            `json:"method"`
	Path         string            `json:"path"`
	Query        map[string]string `json:"query"`
	QueryMatches map[string]string `json:"queryMatches"`
	Headers      map[string]string `json:"headers"`
	HeadersMatch map[string]string `json:"headersMatch"`
	Body         json.RawMessage   `json:"body"`
}

type responseSpec struct {
	Status     int               `json:"status"`
	Headers    map[string]string `json:"headers"`
	Body       json.RawMessage   `json:"body"`
	BodyText   *string           `json:"bodyText"`
	BodyBase64 *string           `json:"bodyBase64"`
	Behavior   string            `json:"behavior"`
}

type expectSpec struct {
	Result       json.RawMessage `json:"result"`
	Error        *errorExpect    `json:"error"`
	RequestCount *int            `json:"requestCount"`
	AbsentKeys   []string        `json:"absentKeys"`
}

type errorExpect struct {
	Status       int             `json:"status"`
	Code         json.RawMessage `json:"code"`
	Message      string          `json:"message"`
	MessageExact *bool           `json:"messageExact"`
	RetryAfter   *int            `json:"retryAfter"`
}

type webhookCase struct {
	ID               string `json:"id"`
	Description      string `json:"description"`
	Secret           string `json:"secret"`
	Payload          string `json:"payload"`
	Header           string `json:"header"`
	Now              int64  `json:"now"`
	ToleranceSeconds int64  `json:"toleranceSeconds"`
	Valid            bool   `json:"valid"`
}

func loadCases(t *testing.T) *caseFile {
	t.Helper()
	data, err := os.ReadFile("testdata/cases.json")
	if err != nil {
		t.Fatal(err)
	}
	var f caseFile
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return &f
}

// TestConformanceCoversEveryOperation fails when the suite lacks an operation of
// the contract, or has a case for one this test does not know.
func TestConformanceCoversEveryOperation(t *testing.T) {
	f := loadCases(t)
	covered := map[string]int{}
	for _, c := range f.Cases {
		covered[c.Operation]++
	}
	known := map[string]bool{"client.construct": true, "emails.sendWithTemplate": true, "emails.sendBatchWithTemplates": true}
	for op := range genericOperations {
		known[op] = true
		if covered[op] == 0 {
			t.Errorf("no case for operation %s", op)
		}
	}
	for _, op := range []string{"emails.sendWithTemplate", "emails.sendBatchWithTemplates"} {
		if covered[op] == 0 {
			t.Errorf("no case for operation %s", op)
		}
	}
	for _, op := range contractOperations {
		known[op] = true
		if covered[op] == 0 {
			t.Errorf("no case for operation %s", op)
		}
	}
	if len(contractOperations) != 46 {
		t.Errorf("contractOperations has %d entries, want 46", len(contractOperations))
	}
	for op := range covered {
		if !known[op] {
			t.Errorf("cases use operation %s, which this test does not know", op)
		}
	}
}

func TestConformance(t *testing.T) {
	f := loadCases(t)
	executed := 0
	for _, c := range f.Cases {
		c := c
		t.Run(c.ID, func(t *testing.T) {
			defer func() {
				if !t.Skipped() {
					executed++
				}
			}()
			runCase(t, f.Constants.APIKey, c)
		})
	}
	if executed != len(f.Cases) {
		t.Errorf("executed %d cases, the file has %d", executed, len(f.Cases))
	}
	t.Logf("executed %d of %d cases", executed, len(f.Cases))
}

func TestWebhookSignatureVectors(t *testing.T) {
	f := loadCases(t)
	executed := 0
	for _, w := range f.WebhookSignatureCases {
		w := w
		t.Run(w.ID, func(t *testing.T) {
			defer func() {
				if !t.Skipped() {
					executed++
				}
			}()
			got := prawnwire.VerifyWebhookSignature(
				[]byte(w.Payload), w.Header, w.Secret,
				prawnwire.WithTolerance(time.Duration(w.ToleranceSeconds)*time.Second),
				prawnwire.WithNow(time.Unix(w.Now, 0)),
			)
			if got != w.Valid {
				t.Errorf("%s: got %v, want %v", w.Description, got, w.Valid)
			}
		})
	}
	if executed != len(f.WebhookSignatureCases) {
		t.Errorf("executed %d vectors, the file has %d", executed, len(f.WebhookSignatureCases))
	}
	t.Logf("executed %d of %d webhook vectors", executed, len(f.WebhookSignatureCases))
}

// ---- the mock server ----

type mock struct {
	c       conformanceCase
	release chan struct{}

	mu         sync.Mutex
	count      int
	mismatches []string
}

func (m *mock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	reason := m.check(r)
	m.mu.Lock()
	m.count++
	if reason != "" {
		m.mismatches = append(m.mismatches, reason)
	}
	m.mu.Unlock()

	if reason != "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(599)
		body, _ := json.Marshal(map[string]string{"mismatch": reason})
		_, _ = w.Write(body)
		return
	}
	resp := m.c.Response
	switch resp.Behavior {
	case "hang":
		select {
		case <-r.Context().Done():
		case <-m.release:
		}
		return
	case "closeConnection":
		conn, _, err := w.(http.Hijacker).Hijack()
		if err == nil {
			_ = conn.Close()
		}
		return
	}
	for k, v := range resp.Headers {
		w.Header().Set(k, v)
	}
	if _, ok := w.Header()["Content-Type"]; !ok {
		// A nil value stops net/http from guessing a Content-Type for the body.
		w.Header()["Content-Type"] = nil
	}
	var body []byte
	switch {
	case resp.Body != nil:
		body = resp.Body
	case resp.BodyText != nil:
		body = []byte(*resp.BodyText)
	case resp.BodyBase64 != nil:
		body, _ = base64.StdEncoding.DecodeString(*resp.BodyBase64)
	}
	w.WriteHeader(resp.Status)
	_, _ = w.Write(body)
}

// check returns why r is not the request the case expects, or "".
func (m *mock) check(r *http.Request) string {
	want := m.c.Request
	if r.Method != want.Method {
		return "method " + r.Method + ", want " + want.Method
	}
	rawPath, _, _ := strings.Cut(r.RequestURI, "?")
	if rawPath != "/v1"+want.Path {
		return "path " + rawPath + ", want /v1" + want.Path
	}
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		return "unreadable query " + r.URL.RawQuery
	}
	for k, v := range want.Query {
		if got := query[k]; len(got) != 1 || got[0] != v {
			return "query " + k + "=" + strings.Join(got, ",") + ", want " + v
		}
	}
	for k, pattern := range want.QueryMatches {
		got := query[k]
		if len(got) != 1 || !regexp.MustCompile(pattern).MatchString(got[0]) {
			return "query " + k + "=" + strings.Join(got, ",") + " does not match " + pattern
		}
	}
	for k := range query {
		_, a := want.Query[k]
		_, b := want.QueryMatches[k]
		if !a && !b {
			return "unexpected query parameter " + k
		}
	}
	for k, v := range want.Headers {
		got := r.Header.Get(k)
		if strings.EqualFold(k, "content-type") {
			if got != v && !strings.HasPrefix(got, v+";") {
				return "header " + k + " is " + got + ", want " + v
			}
		} else if got != v {
			return "header " + k + " is " + got + ", want " + v
		}
	}
	for k, pattern := range want.HeadersMatch {
		if got := r.Header.Get(k); !regexp.MustCompile(pattern).MatchString(got) {
			return "header " + k + " is " + got + ", does not match " + pattern
		}
	}
	body, _ := io.ReadAll(r.Body)
	if want.Body == nil {
		if len(body) != 0 {
			return "unexpected request body " + string(body)
		}
		if ct := r.Header.Get("Content-Type"); ct != "" {
			return "unexpected Content-Type " + ct + " on a request without a body"
		}
		return ""
	}
	var gotBody, wantBody any
	if err := json.Unmarshal(body, &gotBody); err != nil {
		return "request body is not JSON: " + string(body)
	}
	if err := json.Unmarshal(want.Body, &wantBody); err != nil {
		return "bad case body"
	}
	if !reflect.DeepEqual(gotBody, wantBody) {
		return "body " + string(body) + ", want " + string(want.Body)
	}
	return ""
}

// ---- running one case ----

const keyEnv = "PRAWNWIRE_API_KEY"

func runCase(t *testing.T, defaultKey string, c conformanceCase) {
	spec := c.Client
	if spec == nil {
		spec = &clientSpec{}
	}

	// The SDK sees exactly the environment of the case.
	t.Setenv(keyEnv, "")
	if err := os.Unsetenv(keyEnv); err != nil {
		t.Fatal(err)
	}
	for k, v := range spec.Env {
		t.Setenv(k, v)
	}

	apiKey := defaultKey
	if spec.APIKey != nil {
		var s *string
		if err := json.Unmarshal(spec.APIKey, &s); err != nil {
			t.Fatal(err)
		}
		apiKey = ""
		if s != nil {
			apiKey = *s
		}
	}

	m := &mock{c: c, release: make(chan struct{})}
	var base string
	if c.Request != nil {
		srv := httptest.NewServer(m)
		defer srv.Close()
		defer close(m.release)
		base = srv.URL + "/v1"
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DisableKeepAlives = true
	defer transport.CloseIdleConnections()
	opts := []prawnwire.Option{prawnwire.WithHTTPClient(&http.Client{Transport: transport})}
	baseURL := base
	if spec.BaseURL != nil {
		baseURL = strings.ReplaceAll(*spec.BaseURL, "{MOCK_BASE}", base)
	}
	if baseURL != "" {
		opts = append(opts, prawnwire.WithBaseURL(baseURL))
	}
	if spec.TimeoutMs != nil {
		opts = append(opts, prawnwire.WithTimeout(time.Duration(*spec.TimeoutMs)*time.Millisecond))
	}

	client, err := prawnwire.New(apiKey, opts...)
	var result any
	if err == nil && c.Operation != "client.construct" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		result, err = invoke(t, ctx, client, c.Operation, c.Input)
	}

	m.mu.Lock()
	count, mismatches := m.count, append([]string(nil), m.mismatches...)
	m.mu.Unlock()
	if len(mismatches) > 0 {
		t.Fatalf("%s\nthe mock saw an unexpected request: %s", c.Description, strings.Join(mismatches, "; "))
	}
	wantCount := 1
	switch {
	case c.Expect.RequestCount != nil:
		wantCount = *c.Expect.RequestCount
	case c.Request == nil:
		wantCount = 0
	}
	if count != wantCount {
		t.Errorf("the mock saw %d requests, want %d", count, wantCount)
	}

	if c.Expect.Error != nil {
		checkError(t, c, apiKey, err)
		return
	}
	if err != nil {
		t.Fatalf("%s\nunexpected error: %v", c.Description, err)
	}
	checkResult(t, c, result)
}

func checkError(t *testing.T, c conformanceCase, apiKey string, err error) {
	t.Helper()
	want := c.Expect.Error
	var apiErr *prawnwire.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("%s\nwant a *prawnwire.Error, got %v", c.Description, err)
	}
	if apiErr.Status != want.Status {
		t.Errorf("status %d, want %d", apiErr.Status, want.Status)
	}
	var wantNumber int
	if json.Unmarshal(want.Code, &wantNumber) == nil {
		if n, ok := apiErr.NumericCode(); !ok || n != wantNumber {
			t.Errorf("code %q (numeric %v), want the number %d", apiErr.Code, ok, wantNumber)
		}
	} else {
		var wantString string
		if err := json.Unmarshal(want.Code, &wantString); err != nil {
			t.Fatalf("bad code in the case: %s", want.Code)
		}
		if _, numeric := apiErr.NumericCode(); numeric || apiErr.Code != wantString {
			t.Errorf("code %q (numeric %v), want the string %q", apiErr.Code, numeric, wantString)
		}
	}
	wantMessage := want.Message
	if want.MessageExact != nil && !*want.MessageExact {
		// The contract's missing_api_key message names the Node call
		// ("new Prawnwire(apiKey)"). Only its shared first sentence can apply to
		// every language; this SDK names its own constructor after it.
		if strings.HasPrefix(wantMessage, "No API key.") {
			wantMessage = "No API key."
		}
		if !strings.HasPrefix(apiErr.Message, wantMessage) {
			t.Errorf("message %q does not start with %q", apiErr.Message, wantMessage)
		}
	} else if apiErr.Message != wantMessage {
		t.Errorf("message %q, want %q", apiErr.Message, wantMessage)
	}
	if want.RetryAfter == nil {
		if apiErr.RetryAfter != 0 {
			t.Errorf("RetryAfter %v, want none", apiErr.RetryAfter)
		}
	} else if apiErr.RetryAfter != time.Duration(*want.RetryAfter)*time.Second {
		t.Errorf("RetryAfter %v, want %ds", apiErr.RetryAfter, *want.RetryAfter)
	}
	if apiKey != "" && (strings.Contains(err.Error(), apiKey) || strings.Contains(apiErr.Message, apiKey)) {
		t.Errorf("the error text contains the API key: %v", err)
	}
}

func checkResult(t *testing.T, c conformanceCase, result any) {
	t.Helper()
	encoded, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	var actual any
	if err := json.Unmarshal(encoded, &actual); err != nil {
		t.Fatal(err)
	}
	actual = neutralize(actual)

	var want any
	if err := json.Unmarshal(c.Expect.Result, &want); err != nil {
		t.Fatalf("the case has no usable expect.result: %v", err)
	}
	for _, problem := range compare("result", want, actual) {
		t.Errorf("%s", problem)
	}
	if obj, ok := actual.(map[string]any); ok {
		for _, key := range c.Expect.AbsentKeys {
			if _, present := obj[key]; present {
				t.Errorf("result has the key %q, which must be absent", key)
			}
		}
	}
}

// neutralize renames the keys of a marshalled SDK result from the API's wire
// names to the contract's lowerCamelCase names. The contents of user data
// (metadata and contact fields) keep their keys.
func neutralize(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, child := range v {
			key := neutralKey(k)
			switch key {
			case "messageEvents":
				key = "events"
			case "metadata", "fields", "properties", "templateModel", "testRenderModel", "suggestedTemplateModel", "blocks", "trigger", "config", "scope", "criteria", "rule", "style", "listBlocks", "allBlocks", "goal", "lanes", "steps", "lists", "event", "email":
				out[key] = child
				continue
			}
			out[key] = neutralize(child)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, child := range v {
			out[i] = neutralize(child)
		}
		return out
	}
	return v
}

func neutralKey(k string) string {
	var key string
	if strings.Contains(k, "_") {
		parts := strings.Split(k, "_")
		key = parts[0]
		for _, p := range parts[1:] {
			key += strings.ToUpper(p[:1]) + p[1:]
		}
	} else {
		runes := []rune(k)
		runes[0] = unicode.ToLower(runes[0])
		key = string(runes)
	}
	if strings.HasSuffix(key, "ID") {
		key = strings.TrimSuffix(key, "ID") + "Id"
	}
	return key
}

// compare reports where actual differs from want. Every key of want must be in
// actual with an equal value. A key of actual that want lacks is allowed only
// when its value is empty (null, "", false, 0, [] or {}).
func compare(path string, want, actual any) []string {
	switch w := want.(type) {
	case map[string]any:
		a, ok := actual.(map[string]any)
		if !ok {
			return []string{path + ": want an object, got " + describe(actual)}
		}
		var problems []string
		keys := make([]string, 0, len(w))
		for k := range w {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			got, present := a[k]
			if !present {
				problems = append(problems, path+"."+k+": missing")
				continue
			}
			problems = append(problems, compare(path+"."+k, w[k], got)...)
		}
		for k, got := range a {
			if _, listed := w[k]; !listed && !isEmpty(got) {
				problems = append(problems, path+"."+k+": unexpected value "+describe(got))
			}
		}
		return problems
	case []any:
		a, ok := actual.([]any)
		if !ok {
			return []string{path + ": want an array, got " + describe(actual)}
		}
		if len(a) != len(w) {
			return []string{path + ": want " + describe(want) + ", got " + describe(actual)}
		}
		var problems []string
		for i := range w {
			problems = append(problems, compare(path+"[]", w[i], a[i])...)
		}
		return problems
	}
	if !reflect.DeepEqual(want, actual) {
		return []string{path + ": want " + describe(want) + ", got " + describe(actual)}
	}
	return nil
}

func isEmpty(v any) bool {
	switch v := v.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case bool:
		return !v
	case float64:
		return v == 0
	case []any:
		return len(v) == 0
	case map[string]any:
		return len(v) == 0
	}
	return false
}

func describe(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// ---- input mapping: the contract's neutral inputs to this SDK's calls ----

func decode[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("cannot map the input %s: %v", raw, err)
	}
	return v
}

func mustMarshal(t *testing.T, v any) json.RawMessage {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// asArray wraps a single JSON value in an array.
func asArray(raw json.RawMessage) json.RawMessage {
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '[' {
		return raw
	}
	return append(append([]byte("["), raw...), ']')
}

// orderedPairs turns the JSON object {"A": "1", "B": "2"} into the list
// [{"name": "A", "value": "1"}, {"name": "B", "value": "2"}] in document order,
// which a Go map cannot keep.
func orderedPairs(t *testing.T, raw json.RawMessage) json.RawMessage {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	if _, err := dec.Token(); err != nil {
		t.Fatal(err)
	}
	pairs := []map[string]string{}
	for dec.More() {
		name, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		var value string
		if err := dec.Decode(&value); err != nil {
			t.Fatal(err)
		}
		pairs = append(pairs, map[string]string{"name": name.(string), "value": value})
	}
	return mustMarshal(t, pairs)
}

func normalizeMessage(t *testing.T, raw json.RawMessage) json.RawMessage {
	t.Helper()
	m := decode[map[string]json.RawMessage](t, raw)
	for _, k := range []string{"to", "cc", "bcc", "replyTo"} {
		if v, ok := m[k]; ok {
			m[k] = asArray(v)
		}
	}
	if v, ok := m["headers"]; ok && bytes.HasPrefix(bytes.TrimSpace(v), []byte("{")) {
		m["headers"] = orderedPairs(t, v)
	}
	if v, ok := m["attachments"]; ok {
		attachments := decode[[]map[string]json.RawMessage](t, v)
		for _, a := range attachments {
			content := bytes.TrimSpace(a["content"])
			if bytes.HasPrefix(content, []byte(`"`)) {
				// A plain string is already base64.
				a["contentBase64"] = a["content"]
				delete(a, "content")
				continue
			}
			var bytesValue struct {
				Base64 string `json:"$bytesBase64"`
			}
			if err := json.Unmarshal(content, &bytesValue); err != nil {
				t.Fatalf("unknown attachment content %s", content)
			}
			a["content"] = mustMarshal(t, bytesValue.Base64)
		}
		m["attachments"] = mustMarshal(t, attachments)
	}
	return mustMarshal(t, m)
}

// replaceDates turns {"$datetime": "..."} into the text prawnwire.FormatTime
// writes for that time.
func replaceDates(t *testing.T, v any) any {
	t.Helper()
	switch v := v.(type) {
	case map[string]any:
		if s, ok := v["$datetime"].(string); ok && len(v) == 1 {
			parsed, err := time.Parse(time.RFC3339, s)
			if err != nil {
				t.Fatal(err)
			}
			return prawnwire.FormatTime(parsed)
		}
		for k, child := range v {
			v[k] = replaceDates(t, child)
		}
	case []any:
		for i, child := range v {
			v[i] = replaceDates(t, child)
		}
	}
	return v
}

func normalizeInput(t *testing.T, op string, raw json.RawMessage) []byte {
	t.Helper()
	m := decode[map[string]json.RawMessage](t, raw)
	switch op {
	case "emails.send":
		return normalizeDates(t, normalizeMessage(t, raw))
	case "emails.sendWithTemplate":
		return normalizeDates(t, normalizeMessage(t, raw))
	case "emails.sendBatch", "emails.sendBatchWithTemplates":
		messages := decode[[]json.RawMessage](t, m["messages"])
		for i := range messages {
			messages[i] = normalizeMessage(t, messages[i])
		}
		m["messages"] = mustMarshal(t, messages)
	case "suppressions.create", "suppressions.delete":
		m["addresses"] = asArray(m["addresses"])
	case "agentMailboxes.messages.send":
		for _, k := range []string{"to", "cc", "bcc"} {
			if v, ok := m[k]; ok {
				m[k] = asArray(v)
			}
		}
	}
	return normalizeDates(t, mustMarshal(t, m))
}

func normalizeDates(t *testing.T, raw []byte) []byte {
	t.Helper()
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		t.Fatal(err)
	}
	return mustMarshal(t, replaceDates(t, tree))
}

// invoke calls the SDK method that a neutral operation name stands for. It
// fails the test for a name it does not know, so no case is silently skipped.
func invoke(t *testing.T, ctx context.Context, c *prawnwire.Client, op string, raw json.RawMessage) (any, error) {
	t.Helper()
	in := normalizeInput(t, op, raw)
	switch op {
	case "me":
		return c.Me(ctx)
	case "plans.list":
		return c.Plans.List(ctx)
	case "domains.list":
		return c.Domains.List(ctx)
	case "members.list":
		return c.Members.List(ctx)

	case "emails.send":
		return c.Emails.Send(ctx, decode[prawnwire.SendEmailParams](t, in))
	case "emails.sendBatch":
		return c.Emails.SendBatch(ctx, decode[struct {
			Messages []prawnwire.SendEmailParams `json:"messages"`
		}](t, in).Messages)
	case "emails.list":
		p := decode[prawnwire.ListEmailsParams](t, in)
		return c.Emails.List(ctx, &p)
	case "emails.get":
		return c.Emails.Get(ctx, decode[struct {
			ID string `json:"id"`
		}](t, in).ID)

	case "suppressions.list":
		p := decode[prawnwire.ListSuppressionsParams](t, in)
		return c.Suppressions.List(ctx, &p)
	case "suppressions.create":
		return c.Suppressions.Create(ctx, decode[struct {
			Addresses []string `json:"addresses"`
		}](t, in).Addresses...)
	case "suppressions.delete":
		return c.Suppressions.Delete(ctx, decode[struct {
			Addresses []string `json:"addresses"`
		}](t, in).Addresses...)

	case "contacts.upsert":
		return c.Contacts.Upsert(ctx, decode[prawnwire.UpsertContactParams](t, in))
	case "contacts.list":
		p := decode[prawnwire.ListContactsParams](t, in)
		return c.Contacts.List(ctx, &p)
	case "contacts.recent":
		return c.Contacts.Recent(ctx, decode[prawnwire.RecentContactsParams](t, in))
	case "contacts.get":
		return c.Contacts.Get(ctx, decode[struct {
			ContactID string `json:"contactId"`
		}](t, in).ContactID)
	case "contacts.addTag":
		p := decode[struct{ Email, UserID, Tag string }](t, in)
		if p.UserID != "" {
			return c.Contacts.AddTagByUserID(ctx, p.UserID, p.Tag)
		}
		return c.Contacts.AddTag(ctx, p.Email, p.Tag)
	case "contacts.removeTag":
		p := decode[struct{ Email, UserID, Tag string }](t, in)
		if p.UserID != "" {
			return c.Contacts.RemoveTagByUserID(ctx, p.UserID, p.Tag)
		}
		return c.Contacts.RemoveTag(ctx, p.Email, p.Tag)

	case "emails.sendWithTemplate":
		return c.Emails.SendWithTemplate(ctx, decode[prawnwire.SendWithTemplateParams](t, in))
	case "emails.sendBatchWithTemplates":
		return c.Emails.SendBatchWithTemplates(ctx, decode[struct {
			Messages []prawnwire.SendWithTemplateParams `json:"messages"`
		}](t, in).Messages)

	case "lists.list":
		return c.Lists.List(ctx)
	case "fields.list":
		return c.Fields.List(ctx)
	case "tags.list":
		return c.Tags.List(ctx)

	case "hooks.create":
		return c.Hooks.Create(ctx, decode[prawnwire.CreateHookParams](t, in))
	case "hooks.delete":
		return nil, c.Hooks.Delete(ctx, decode[struct {
			HookID string `json:"hookId"`
		}](t, in).HookID)

	case "agentMailboxes.create":
		mailbox, err := c.AgentMailboxes.Create(ctx, decode[prawnwire.CreateAgentMailboxParams](t, in))
		if err != nil {
			return nil, err
		}
		// The contract tells three states apart: no mailboxKey member, an object,
		// and null.
		if !mailbox.MailboxKeyFailed {
			return mailbox, nil
		}
		var fields map[string]any
		if err := json.Unmarshal(mustMarshal(t, mailbox), &fields); err != nil {
			t.Fatal(err)
		}
		fields["mailbox_key"] = nil
		return fields, nil
	case "agentMailboxes.list":
		p := decode[prawnwire.ListAgentMailboxesParams](t, in)
		return c.AgentMailboxes.List(ctx, &p)
	case "agentMailboxes.get":
		return c.AgentMailboxes.Get(ctx, decode[addressInput](t, in).Address)
	case "agentMailboxes.delete":
		return c.AgentMailboxes.Delete(ctx, decode[addressInput](t, in).Address)
	case "agentMailboxes.update":
		p := decode[struct {
			addressInput
			Changes prawnwire.UpdateAgentMailboxParams `json:"changes"`
		}](t, in)
		return c.AgentMailboxes.Update(ctx, p.Address, p.Changes)
	case "agentMailboxes.createKey":
		p := decode[struct {
			addressInput
			Options *prawnwire.MailboxKeyOptions `json:"options"`
		}](t, in)
		return c.AgentMailboxes.CreateKey(ctx, p.Address, p.Options)
	case "agentMailboxes.getPolicy":
		return c.AgentMailboxes.GetPolicy(ctx, decode[addressInput](t, in).Address)
	case "agentMailboxes.updatePolicy":
		p := decode[struct {
			addressInput
			Changes prawnwire.UpdateAgentPolicyParams `json:"changes"`
		}](t, in)
		return c.AgentMailboxes.UpdatePolicy(ctx, p.Address, p.Changes)
	case "agentMailboxes.replaceRules":
		p := decode[struct {
			addressInput
			Rules prawnwire.ReplaceRulesParams `json:"rules"`
		}](t, in)
		return c.AgentMailboxes.ReplaceRules(ctx, p.Address, p.Rules)

	case "agentMailboxes.messages.list":
		p := decode[struct {
			addressInput
			prawnwire.ListAgentMessagesParams
		}](t, in)
		return c.AgentMailboxes.Messages.List(ctx, p.Address, &p.ListAgentMessagesParams)
	case "agentMailboxes.messages.get":
		p := decode[struct {
			addressInput
			ID string `json:"id"`
		}](t, in)
		return c.AgentMailboxes.Messages.Get(ctx, p.Address, p.ID)
	case "agentMailboxes.messages.send":
		p := decode[struct {
			addressInput
			prawnwire.SendAgentMessageParams
		}](t, in)
		return c.AgentMailboxes.Messages.Send(ctx, p.Address, p.SendAgentMessageParams)
	case "agentMailboxes.messages.downloadAttachment":
		p := decode[struct {
			addressInput
			ID           string `json:"id"`
			AttachmentID string `json:"attachmentId"`
		}](t, in)
		download, err := c.AgentMailboxes.Messages.DownloadAttachment(ctx, p.Address, p.ID, p.AttachmentID)
		if err != nil {
			return nil, err
		}
		var contentType, filename any
		if download.ContentType != "" {
			contentType = download.ContentType
		}
		if download.Filename != "" {
			filename = download.Filename
		}
		return map[string]any{
			"contentBase64": base64.StdEncoding.EncodeToString(download.Content),
			"contentType":   contentType,
			"filename":      filename,
		}, nil
	case "agentMailboxes.messages.move":
		p := decode[struct {
			addressInput
			ID     string `json:"id"`
			Folder string `json:"folder"`
		}](t, in)
		return c.AgentMailboxes.Messages.Move(ctx, p.Address, p.ID, p.Folder)
	case "agentMailboxes.messages.setLabels":
		p := decode[struct {
			addressInput
			ID      string                 `json:"id"`
			Changes prawnwire.LabelChanges `json:"changes"`
		}](t, in)
		return c.AgentMailboxes.Messages.SetLabels(ctx, p.Address, p.ID, p.Changes)
	case "agentMailboxes.threads.list":
		p := decode[struct {
			addressInput
			prawnwire.ListAgentThreadsParams
		}](t, in)
		return c.AgentMailboxes.Threads.List(ctx, p.Address, &p.ListAgentThreadsParams)
	case "agentMailboxes.threads.get":
		p := decode[struct {
			addressInput
			ThreadID string `json:"threadId"`
		}](t, in)
		return c.AgentMailboxes.Threads.Get(ctx, p.Address, p.ThreadID)

	case "agentWebhooks.create":
		return c.AgentWebhooks.Create(ctx, decode[prawnwire.CreateAgentWebhookParams](t, in))
	case "agentWebhooks.list":
		return c.AgentWebhooks.List(ctx)
	case "agentWebhooks.get":
		return c.AgentWebhooks.Get(ctx, decode[idInput](t, in).ID)
	case "agentWebhooks.delete":
		return nil, c.AgentWebhooks.Delete(ctx, decode[idInput](t, in).ID)
	case "agentWebhooks.deliveries":
		p := decode[struct {
			idInput
			prawnwire.ListDeliveriesParams
		}](t, in)
		return c.AgentWebhooks.Deliveries(ctx, p.ID, &p.ListDeliveriesParams)
	case "agentWebhooks.test":
		return c.AgentWebhooks.Test(ctx, decode[idInput](t, in).ID)
	case "agentWebhooks.resend":
		p := decode[struct {
			idInput
			DeliveryID string `json:"deliveryId"`
		}](t, in)
		return c.AgentWebhooks.Resend(ctx, p.ID, p.DeliveryID)
	}
	if g, ok := genericOperations[op]; ok {
		return invokeGeneric(t, ctx, c, g, raw)
	}
	t.Fatalf("the harness does not know the operation %q", op)
	return nil, nil
}

type addressInput struct {
	Address string `json:"address"`
}

type idInput struct {
	ID string `json:"id"`
}
