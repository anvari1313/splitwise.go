package splitwise

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type roundTripperFunc func(req *http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestNewClient(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		c := NewClient(NewAPIKeyAuth("api-key")).(*client)
		if c.baseURL != ServerAddress || c.client != http.DefaultClient {
			t.Errorf("unexpected client %+v", c)
		}
	})

	t.Run("options", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.Path != "/api/v3.0/get_current_user" {
				t.Errorf("unexpected path %s", req.URL.Path)
			}
			if got := req.Header.Get("Authorization"); got != "Bearer token" {
				t.Errorf("unexpected authorization %q", got)
			}
			_, _ = rw.Write([]byte(`{"user": {"id": 1313}}`))
		}))
		defer server.Close()

		requests := 0
		httpClient := &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			requests++
			return http.DefaultTransport.RoundTrip(req)
		})}
		auth := AuthFunc(func() (string, error) { return "token", nil })

		c := NewClient(auth, WithHTTPClient(httpClient), WithBaseURL(server.URL+"/"))
		user, err := c.CurrentUser(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if user.ID != 1313 || requests != 1 {
			t.Errorf("unexpected user ID %d after %d requests", user.ID, requests)
		}
	})

	t.Run("auth error", func(t *testing.T) {
		authErr := errors.New("expired")
		c := NewClient(AuthFunc(func() (string, error) { return "", authErr }))
		if _, err := c.CurrentUser(context.Background()); !errors.Is(err, authErr) {
			t.Errorf("unexpected error %v", err)
		}
	})
}

func TestClient_rateLimit(t *testing.T) {
	c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
		rw.WriteHeader(http.StatusTooManyRequests)
	})
	if _, err := c.CurrentUser(context.Background()); !errors.Is(err, ErrTooManyRequests) {
		t.Errorf("unexpected error %v", err)
	}
}
