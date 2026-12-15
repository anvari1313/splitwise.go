package splitwise

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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

// NewClient returns a new Client with the given AuthProvider
func NewClient(authProvider AuthProvider) Client {
	return &client{
		AuthProvider: authProvider,
		baseURL:      ServerAddress,
		client:       http.DefaultClient,
	}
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
	case res.StatusCode == 500:
		return ErrSplitwiseServer
	default:
		body, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		// Some endpoints explain a 400 response the same way as a failure in a 200 OK response
		var status responseStatus
		if json.Unmarshal(body, &status) == nil && len(status.Errors) != 0 {
			return status.err()
		}

		return fmt.Errorf("unknown API status code: %d - payload: %s", res.StatusCode, body)
	}
}
