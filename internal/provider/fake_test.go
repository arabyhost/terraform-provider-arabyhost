package provider

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

const testKey = "ahdp_test"

// fakeAPI answers like the ArabyHost API for one name, example.com, without any connection.
type fakeAPI struct {
	mu          sync.Mutex
	t           *testing.T
	nameservers []string
	records     []map[string]any
	forward     map[string]any
	writes      []string
}

func (f *fakeAPI) factories() map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"arabyhost": providerserver.NewProtocol6WithError(New("test", &http.Client{Transport: f})()),
	}
}

func (f *fakeAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if got := req.Header.Get("Authorization"); got != "Bearer "+testKey {
		return reply(401, map[string]any{"error": map[string]any{"code": "key_invalid", "message": "The key is not valid."}}), nil
	}
	var body map[string]any
	if req.Body != nil {
		text, _ := io.ReadAll(req.Body)
		_ = json.Unmarshal(text, &body)
	}
	path := strings.TrimPrefix(req.URL.Path, "/api/partner/v1")
	if req.Method == "PUT" {
		f.writes = append(f.writes, path)
	}
	switch {
	case req.Method == "PUT" && path == "/domains/example.com/dns":
		f.nameservers, f.records, f.forward = nil, nil, nil
		for _, row := range body["records"].([]any) {
			record := row.(map[string]any)
			// The API keeps values in one form.
			record["host"] = strings.ToLower(record["host"].(string))
			if record["type"] == "CNAME" || record["type"] == "MX" {
				record["value"] = strings.TrimSuffix(strings.ToLower(record["value"].(string)), ".")
			}
			f.records = append(f.records, record)
		}
		f.forward, _ = body["forward"].(map[string]any)

		return data(f.dns()), nil
	case req.Method == "PUT" && path == "/domains/example.com/nameservers":
		f.nameservers, f.records, f.forward = nil, nil, nil
		for _, name := range body["nameservers"].([]any) {
			f.nameservers = append(f.nameservers, name.(string))
		}
		slices.Reverse(f.nameservers) // their order means nothing

		return data(f.domain()), nil
	case path == "/domains/example.com/dns":
		return data(f.dns()), nil
	case path == "/domains/example.com":
		return data(f.domain()), nil
	case path == "/domains/check":
		return data([]any{
			map[string]any{"domain": "new-name.com", "available": true, "premium": false, "reason": nil, "price": map[string]any{"register": "13.37", "renew": "13.37", "transfer": "13.37", "currency": "USD"}},
			map[string]any{"domain": "google.com", "available": false, "premium": false, "reason": "taken", "price": nil},
		}), nil
	case path == "/prices":
		if got := req.URL.Query().Get("tld"); got != "com,net" {
			f.t.Errorf("asked for the extensions %q", got)
		}

		return data(map[string]any{"currency": "USD", "tlds": []any{
			map[string]any{"tld": "com", "register": "13.37", "renew": "13.37", "transfer": "13.37", "min_years": 1, "max_years": 10},
			map[string]any{"tld": "net", "register": "14.90", "renew": "14.90", "transfer": "14.90", "min_years": 1, "max_years": 10},
		}}), nil
	}

	return reply(404, map[string]any{"error": map[string]any{"code": "domain_not_found", "message": "No name of yours by that name."}}), nil
}

func (f *fakeAPI) dns() map[string]any {
	records := f.records
	if records == nil {
		records = []map[string]any{}
	}

	return map[string]any{
		"domain": "example.com", "active": len(f.records) > 0 || f.forward != nil,
		"records": records, "forward": f.forward, "nameservers": f.nameservers,
	}
}

func (f *fakeAPI) domain() map[string]any {
	return map[string]any{
		"domain": "example.com", "status": "active", "registered_at": "2026-12-10", "expires_at": "2027-12-10",
		"nameservers": f.nameservers, "dns": nil, "locked": true, "privacy": nil,
	}
}

func data(value any) *http.Response { return reply(200, map[string]any{"data": value}) }

func reply(status int, value any) *http.Response {
	text, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}

	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(bytes.NewReader(text))}
}
