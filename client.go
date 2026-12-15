package splitwise

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Client interface {
	Users
	Groups
	Friends
	Expenses
	Currencies
	Categories
	Comments
	Notifications
}

const (
	ServerAddress = "https://secure.splitwise.com"
)

// ClientOption changes the default settings of a Client
type ClientOption func(c *client)

// WithHTTPClient sets the HTTP client used for calling the APIs, e.g. to set a timeout or a custom transport. The default
// is http.DefaultClient.
func WithHTTPClient(httpClient *http.Client) ClientOption {
	return func(c *client) {
		c.client = httpClient
	}
}

// WithBaseURL sets the address of the server, e.g. to use a mock server in tests. The default is ServerAddress.
func WithBaseURL(baseURL string) ClientOption {
	return func(c *client) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// NewClient returns a new Client with the given AuthProvider
func NewClient(authProvider AuthProvider, options ...ClientOption) Client {
	c := &client{
		AuthProvider: authProvider,
		baseURL:      ServerAddress,
		client:       http.DefaultClient,
	}
	for _, option := range options {
		option(c)
	}

	return c
}

type client struct {
	AuthProvider
	baseURL string
	client  *http.Client
}

func (c client) checkError(res *http.Response) error {
	switch {
	case res.StatusCode/100 == 1:
		return nil
	case res.StatusCode/100 == 2:
		return nil
	case res.StatusCode/100 == 3:
		return nil
	case res.StatusCode == 401:
		return ErrInvalidToken
	case res.StatusCode == 403:
		return ErrPermissionDenied
	case res.StatusCode == 404:
		return ErrRecordNotFound
	case res.StatusCode == 429:
		return ErrTooManyRequests
	case res.StatusCode == 500:
		return ErrSplitwiseServer
	default:
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		// Some endpoints explain a 400 response the same way as a failure in a 200 OK response
		var status responseStatus
		if json.Unmarshal(body, &status) == nil && len(status.messages()) != 0 {
			return status.err()
		}

		return fmt.Errorf("unknown API status code: %d - payload: %s", res.StatusCode, body)
	}
}
