package prawnwire

import (
	"context"
	"net/http"
	"net/url"
)

// SuppressionsService manages the addresses the organization will not send to.
// Use [Client.Suppressions]. Only the "outbound" stream exists.
type SuppressionsService struct{ t *transport }

const suppressionsPath = "/message-streams/outbound/suppressions"

// Suppression is a suppressed address.
type Suppression struct {
	EmailAddress string `json:"EmailAddress"`
	// SuppressionReason is "HardBounce" or "ManualSuppression".
	SuppressionReason string `json:"SuppressionReason"`
	// Origin is "Recipient", "Customer" or "Admin".
	Origin    string `json:"Origin"`
	CreatedAt string `json:"CreatedAt"`
}

// SuppressionResult is the outcome for one address of a create or delete call.
type SuppressionResult struct {
	EmailAddress string `json:"EmailAddress"`
	// Status is "Suppressed" or "Deleted", or "Failed" for an address that is
	// not valid. The other addresses of the call are still processed.
	Status  string  `json:"Status"`
	Message *string `json:"Message"`
}

// ListSuppressionsParams filters [SuppressionsService.List]. An entry must
// match every filter that is set.
type ListSuppressionsParams struct {
	// Reason is "HardBounce" or "ManualSuppression".
	Reason string `json:"reason,omitempty"`
	// Origin is "Recipient", "Customer" or "Admin".
	Origin string `json:"origin,omitempty"`
	// FromDate and ToDate bound the creation time: a day or a timestamp. Use
	// [FormatTime] to write a time.Time.
	FromDate string `json:"fromDate,omitempty"`
	ToDate   string `json:"toDate,omitempty"`
	// EmailAddress matches one address, ignoring case.
	EmailAddress string `json:"emailAddress,omitempty"`
}

// List returns every suppressed address that matches params, which may be nil.
// It needs the email:read scope. The answer is not paged.
func (s *SuppressionsService) List(ctx context.Context, params *ListSuppressionsParams) ([]Suppression, error) {
	q := url.Values{}
	if params != nil {
		addString(q, "SuppressionReason", params.Reason)
		addString(q, "Origin", params.Origin)
		addString(q, "fromdate", params.FromDate)
		addString(q, "todate", params.ToDate)
		addString(q, "EmailAddress", params.EmailAddress)
	}
	var out struct {
		Suppressions []Suppression `json:"Suppressions"`
	}
	if err := s.t.call(ctx, request{method: http.MethodGet, path: suppressionsPath + "/dump", query: q}, &out); err != nil {
		return nil, err
	}
	return out.Suppressions, nil
}

// Create suppresses addresses by hand, at most 50 per call, and returns one
// result per address. It needs the email:send scope.
func (s *SuppressionsService) Create(ctx context.Context, addresses ...string) ([]SuppressionResult, error) {
	return s.change(ctx, suppressionsPath, addresses)
}

// Delete reactivates suppressed addresses so that mail to them is sent again,
// at most 50 per call, and returns one result per address. It needs the
// email:send scope. The API answers a POST route for this.
func (s *SuppressionsService) Delete(ctx context.Context, addresses ...string) ([]SuppressionResult, error) {
	return s.change(ctx, suppressionsPath+"/delete", addresses)
}

func (s *SuppressionsService) change(ctx context.Context, path string, addresses []string) ([]SuppressionResult, error) {
	entries := make([]wire, len(addresses))
	for i, a := range addresses {
		entries[i] = wire{"EmailAddress": a}
	}
	var out struct {
		Suppressions []SuppressionResult `json:"Suppressions"`
	}
	if err := s.t.call(ctx, request{method: http.MethodPost, path: path, body: wire{"Suppressions": entries}}, &out); err != nil {
		return nil, err
	}
	return out.Suppressions, nil
}
