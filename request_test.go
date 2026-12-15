package splitwise

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
)

// newTestClient returns a client connected to a local HTTP server that uses the given handler
func newTestClient(t *testing.T, handler http.HandlerFunc) *client {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return &client{
		AuthProvider: NewAPIKeyAuth("api-key"),
		baseURL:      server.URL,
		client:       http.DefaultClient,
	}
}

func TestClient_doRequest(t *testing.T) {
	t.Run("sends query, body and headers", func(t *testing.T) {
		c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
			if req.Method != http.MethodPost {
				t.Errorf("unexpected method %s", req.Method)
			}
			if req.URL.String() != "/api/v3.0/test?a=1+2" {
				t.Errorf("unexpected URL %s", req.URL)
			}
			if got := req.Header.Get("Authorization"); got != "Bearer api-key" {
				t.Errorf("unexpected authorization %q", got)
			}
			if got := req.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("unexpected content type %q", got)
			}
			body, _ := io.ReadAll(req.Body)
			if string(body) != `{"k":"v"}` {
				t.Errorf("unexpected body %s", body)
			}
			_, _ = rw.Write([]byte(`{"id": 5}`))
		})

		var out struct{ ID int }
		err := c.doRequest(context.Background(), http.MethodPost, "/test", url.Values{"a": {"1 2"}}, map[string]string{"k": "v"}, &out)
		if err != nil {
			t.Fatal(err)
		}
		if out.ID != 5 {
			t.Errorf("unexpected response %+v", out)
		}
	})

	t.Run("http error", func(t *testing.T) {
		c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
			if _, ok := req.Header["Content-Type"]; ok {
				t.Error("unexpected content type for a request without body")
			}
			rw.WriteHeader(http.StatusNotFound)
		})

		err := c.doRequest(context.Background(), http.MethodGet, "/test", nil, nil, &struct{}{})
		if !errors.Is(err, ErrRecordNotFound) {
			t.Errorf("unexpected error %v", err)
		}
	})
}

func TestClient_doRequest_badRequest(t *testing.T) {
	tests := []struct {
		name, body, message string
		structured          bool
	}{
		{
			name: "with errors", body: `{"users": [], "errors": {"base": ["no name"]}}`, structured: true,
			message: "splitwise: operation failed: no name",
		},
		{
			name: "with a singular error", body: `{"error": "no name"}`, structured: true,
			message: "splitwise: operation failed: no name",
		},
		{
			name: "without errors", body: `{"a": 1}`,
			message: `unknown API status code: 400 - payload: {"a": 1}`,
		},
		{
			name: "not JSON", body: `<html>`,
			message: "unknown API status code: 400 - payload: <html>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
				rw.WriteHeader(http.StatusBadRequest)
				_, _ = rw.Write([]byte(tt.body))
			})

			err := c.doRequest(context.Background(), http.MethodPost, "/test", nil, nil, &struct{}{})
			if err == nil || err.Error() != tt.message {
				t.Fatalf("got %v, want %q", err, tt.message)
			}

			var respErr *ResponseError
			if errors.As(err, &respErr) != tt.structured {
				t.Errorf("unexpected error type %T", err)
			}
		})
	}
}

func TestResponseStatus(t *testing.T) {
	tests := []struct {
		name, body string
		failed     bool
		want       map[string][]string
		message    string
	}{
		{name: "success", body: `{"success": true}`},
		{name: "empty object", body: `{"success": true, "errors": {}}`},
		{name: "empty list", body: `{"success": true, "errors": []}`},
		{name: "null", body: `{"errors": null}`},
		{name: "no fields", body: `{}`},
		{name: "null error", body: `{"success": true, "error": null}`},
		{
			name: "singular error", body: `{"error": "a"}`, failed: true,
			want:    map[string][]string{"base": {"a"}},
			message: "splitwise: operation failed: a",
		},
		{name: "empty field", body: `{"errors": {"base": []}}`},
		{
			name: "no reason", body: `{"success": false}`, failed: true,
			message: "splitwise: operation failed",
		},
		{
			name: "list", body: `{"success": false, "errors": ["a", "b"]}`, failed: true,
			want:    map[string][]string{"base": {"a", "b"}},
			message: "splitwise: operation failed: a, b",
		},
		{
			name: "object without success", body: `{"errors": {"base": ["a"], "cost": ["b"]}}`, failed: true,
			want:    map[string][]string{"base": {"a"}, "cost": {"b"}},
			message: "splitwise: operation failed: a; cost: b",
		},
		{
			name: "undocumented shape", body: `{"errors": {"cost": "a", "x": {"y": 1}}}`, failed: true,
			want:    map[string][]string{"cost": {"a"}, "x": {`{"y":1}`}},
			message: `splitwise: operation failed: cost: a; x: {"y":1}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var status responseStatus
			if err := json.Unmarshal([]byte(tt.body), &status); err != nil {
				t.Fatal(err)
			}

			err := status.err()
			if !tt.failed {
				if err != nil {
					t.Fatalf("unexpected error %v", err)
				}
				return
			}

			var respErr *ResponseError
			if !errors.As(err, &respErr) {
				t.Fatalf("unexpected error %v", err)
			}
			if len(tt.want) != len(respErr.Errors) || (len(tt.want) != 0 && !reflect.DeepEqual(tt.want, respErr.Errors)) {
				t.Errorf("got %v, want %v", respErr.Errors, tt.want)
			}
			if err.Error() != tt.message {
				t.Errorf("got %q, want %q", err.Error(), tt.message)
			}
		})
	}
}
