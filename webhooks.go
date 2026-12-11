package prawnwire

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

// SignatureHeader is the name of the header that carries a delivery's
// signature.
const SignatureHeader = "Prawnwire-Signature"

// DefaultWebhookTolerance is how far the signature time may be from now.
const DefaultWebhookTolerance = 5 * time.Minute

type verifyConfig struct {
	tolerance time.Duration
	now       func() time.Time
}

// VerifyOption changes how [VerifyWebhookSignature] checks a signature.
type VerifyOption func(*verifyConfig)

// WithTolerance sets how far the signature time may be from now, in either
// direction. The default is [DefaultWebhookTolerance]. An age of exactly the
// tolerance is accepted. Whole seconds are compared.
func WithTolerance(d time.Duration) VerifyOption {
	return func(c *verifyConfig) { c.tolerance = d }
}

// WithNow sets the time the signature is compared with, for tests. The default
// is the clock.
func WithNow(now time.Time) VerifyOption {
	return func(c *verifyConfig) { c.now = func() time.Time { return now } }
}

// VerifyWebhookSignature reports whether header, the value of the
// Prawnwire-Signature header of a delivery ("t=<unix seconds>,v1=<hex>"), is
// the signature of payload under secret, the endpoint's whsec_ secret.
//
// payload must be the request body exactly as received, before any JSON
// parsing. The signature is the HMAC SHA-256 of "<t>.<payload>", keyed with the
// whole secret including its whsec_ prefix. VerifyWebhookSignature never
// panics and never touches the network: a malformed header, a time outside the
// tolerance or a wrong signature all give false.
//
//	body, _ := io.ReadAll(r.Body)
//	if !prawnwire.VerifyWebhookSignature(body, r.Header.Get(prawnwire.SignatureHeader), secret) {
//		http.Error(w, "bad signature", http.StatusUnauthorized)
//		return
//	}
func VerifyWebhookSignature(payload []byte, header, secret string, opts ...VerifyOption) bool {
	cfg := verifyConfig{tolerance: DefaultWebhookTolerance, now: time.Now}
	for _, opt := range opts {
		opt(&cfg)
	}

	var timestamp, signature string
	var haveTimestamp, haveSignature bool
	for _, part := range strings.Split(header, ",") {
		key, value, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(key) {
		case "t":
			if !haveTimestamp {
				timestamp, haveTimestamp = strings.TrimSpace(value), true
			}
		case "v1":
			if !haveSignature {
				signature, haveSignature = strings.TrimSpace(value), true
			}
		}
	}
	if !haveTimestamp || !haveSignature {
		return false
	}
	signedAt, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	got, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	age := cfg.now().Unix() - signedAt
	if age < 0 {
		age = -age
	}
	if age > int64(cfg.tolerance/time.Second) {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(payload)
	return hmac.Equal(mac.Sum(nil), got)
}
