package prawnwire_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prawnwire/prawnwire-go"
)

const testKey = "pw_live_abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQ"

func newTestClient(t *testing.T, handler http.HandlerFunc, opts ...prawnwire.Option) *prawnwire.Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	client, err := prawnwire.New(testKey, append([]prawnwire.Option{prawnwire.WithBaseURL(srv.URL + "/v1")}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestErrorIsUsableWithErrorsAs(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = w.Write([]byte(`{"error":{"code":"rate_limited","message":"Slow down."}}`))
	})
	_, err := client.Domains.List(context.Background())
	wrapped := fmt.Errorf("listing domains: %w", err)

	var apiErr *prawnwire.Error
	if !errors.As(wrapped, &apiErr) {
		t.Fatalf("errors.As failed for %v", wrapped)
	}
	if apiErr.Status != 429 || apiErr.Code != "rate_limited" || apiErr.Message != "Slow down." || apiErr.RetryAfter != time.Minute {
		t.Errorf("unexpected error: %+v", apiErr)
	}
	if _, numeric := apiErr.NumericCode(); numeric {
		t.Error("an agent style code is not numeric")
	}
}

func TestCallerContextEndsTheRequest(t *testing.T) {
	started := make(chan struct{})
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		<-started
		cancel()
	}()

	_, err := client.Me(ctx)
	var apiErr *prawnwire.Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("want a *prawnwire.Error, got %v", err)
	}
	if apiErr.Status != 0 || apiErr.Code != prawnwire.CodeNetworkError {
		t.Errorf("want status 0 and network_error, got %d %s", apiErr.Status, apiErr.Code)
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("the error does not wrap context.Canceled: %v", err)
	}
}

func TestTimeoutCanBeTurnedOff(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[]}`))
	}, prawnwire.WithTimeout(0))
	if _, err := client.Domains.List(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestTheAPIKeyIsNeverPrinted(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	_, err := client.Me(context.Background())
	if err == nil {
		t.Fatal("want an error")
	}
	for name, text := range map[string]string{
		"%v client":  fmt.Sprintf("%v", client),
		"%+v client": fmt.Sprintf("%+v", client),
		"%#v client": fmt.Sprintf("%#v", client),
		"%+v emails": fmt.Sprintf("%+v", client.Emails),
		"%#v emails": fmt.Sprintf("%#v", client.Emails),
		"%v error":   fmt.Sprintf("%v", err),
		"%+v error":  fmt.Sprintf("%+v", err),
		"%#v error":  fmt.Sprintf("%#v", err),
	} {
		if strings.Contains(text, testKey) {
			t.Errorf("%s contains the API key: %s", name, text)
		}
	}
}

func TestMissingKeyIsAnError(t *testing.T) {
	t.Setenv(prawnwire.EnvAPIKey, "")
	_, err := prawnwire.New("")
	var apiErr *prawnwire.Error
	if !errors.As(err, &apiErr) || apiErr.Code != prawnwire.CodeMissingAPIKey || apiErr.Status != 0 {
		t.Fatalf("want a missing_api_key error, got %v", err)
	}
}

func TestClientIsSafeForConcurrentUse(t *testing.T) {
	var mu sync.Mutex
	seen := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		seen++
		mu.Unlock()
		_, _ = w.Write([]byte(`{"data":[{"domain":"example.com","status":"verified","verified_at":null,"created_at":"2026-11-02T10:00:00.000Z"}]}`))
	})
	const calls = 24
	var wg sync.WaitGroup
	errs := make(chan error, calls)
	for i := 0; i < calls; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			domains, err := client.Domains.List(context.Background())
			if err == nil && (len(domains) != 1 || domains[0].Domain != "example.com") {
				err = fmt.Errorf("unexpected domains %+v", domains)
			}
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Error(err)
		}
	}
	if seen != calls {
		t.Errorf("the server saw %d requests, want %d", seen, calls)
	}
}

func TestUnknownResponseFieldsAndValuesAreAccepted(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"domain":"example.com","status":"a-status-added-later","verified_at":null,"created_at":"x","new_field":{"a":1}}],"extra":true}`))
	})
	domains, err := client.Domains.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(domains) != 1 || domains[0].Status != "a-status-added-later" {
		t.Errorf("unexpected domains %+v", domains)
	}
}

func TestOmittedAndZeroRequestFieldsDiffer(t *testing.T) {
	var query string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"TotalCount":0,"Messages":[]}`))
	})
	if _, err := client.Emails.List(context.Background(), &prawnwire.ListEmailsParams{}); err != nil {
		t.Fatal(err)
	}
	if query != "" {
		t.Errorf("an unset filter was sent: %q", query)
	}
	if _, err := client.Emails.List(context.Background(), &prawnwire.ListEmailsParams{Offset: prawnwire.Int(0)}); err != nil {
		t.Fatal(err)
	}
	if query != "offset=0" {
		t.Errorf("an explicit zero was not sent: %q", query)
	}
}

func TestOptionalJSON(t *testing.T) {
	type holder struct {
		Name prawnwire.Optional[string] `json:"name"`
	}
	for input, check := range map[string]func(prawnwire.Optional[string]) bool{
		`{}`:            func(o prawnwire.Optional[string]) bool { return !o.IsSet() && !o.IsNull() },
		`{"name":null}`: func(o prawnwire.Optional[string]) bool { return o.IsNull() },
		`{"name":"Ada"}`: func(o prawnwire.Optional[string]) bool {
			v, ok := o.Value()
			return ok && v == "Ada"
		},
	} {
		var h holder
		if err := json.Unmarshal([]byte(input), &h); err != nil {
			t.Fatal(err)
		}
		if !check(h.Name) {
			t.Errorf("%s decoded to the wrong state", input)
		}
	}
}

func TestVerifyWebhookSignatureDefaults(t *testing.T) {
	f := loadCases(t)
	var valid *webhookCase
	for i := range f.WebhookSignatureCases {
		if f.WebhookSignatureCases[i].ID == "webhook.valid" {
			valid = &f.WebhookSignatureCases[i]
		}
	}
	if valid == nil {
		t.Fatal("webhook.valid is missing from the suite")
	}
	now := prawnwire.WithNow(time.Unix(valid.Now, 0))
	if !prawnwire.VerifyWebhookSignature([]byte(valid.Payload), valid.Header, valid.Secret, now) {
		t.Error("the default tolerance rejected a signature 10 seconds old")
	}
	if prawnwire.VerifyWebhookSignature([]byte(valid.Payload), valid.Header, valid.Secret, prawnwire.WithNow(time.Unix(valid.Now+300, 0))) {
		t.Error("the default tolerance accepted a signature 310 seconds old")
	}
	if prawnwire.VerifyWebhookSignature(nil, "t=,v1=,,=,", "", now) {
		t.Error("a garbage header was accepted")
	}
}
