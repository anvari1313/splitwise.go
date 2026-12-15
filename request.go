package splitwise

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
)

const apiPrefix = "/api/v3.0"

// doRequest calls an API endpoint and decodes its JSON response into out.
//
// The path is relative to the API prefix and starts with a slash, e.g. "/get_groups". The query and body arguments are
// optional; a non-nil body is sent as JSON.
//
// Only HTTP level errors are reported. Many endpoints answer failures with 200 OK, so their response types should embed
// responseStatus and the caller has to check responseStatus.err as well.
func (c client) doRequest(ctx context.Context, method, path string, query url.Values, body, out interface{}) error {
	endpoint := c.baseURL + apiPrefix + path
	if len(query) != 0 {
		endpoint += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		rawBody, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(rawBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint, reqBody)
	if err != nil {
		return err
	}

	token, err := c.AuthProvider.Auth()
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	res, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = res.Body.Close()
	}()

	err = c.checkError(res)
	if err != nil {
		return err
	}

	return json.NewDecoder(res.Body).Decode(out)
}

// responseStatus holds the fields used by the API to report a failure in a 200 OK response. It should be embedded in
// the response types of the endpoints that work this way.
type responseStatus struct {
	// Success is nil when the endpoint does not return the field
	Success *bool          `json:"success"`
	Errors  responseErrors `json:"errors"`
	// Error is used instead of Errors by some endpoints, e.g. delete_friend. It is not documented.
	Error responseErrors `json:"error"`
}

// messages returns the error messages of the response by field name
func (s responseStatus) messages() responseErrors {
	if len(s.Errors) != 0 {
		return s.Errors
	}

	return s.Error
}

// err returns a *ResponseError if the response reports a failure and nil otherwise
func (s responseStatus) err() error {
	messages := s.messages()
	if len(messages) == 0 && (s.Success == nil || *s.Success) {
		return nil
	}

	return &ResponseError{Errors: messages}
}

// responseErrors decodes the different shapes of the "errors" field. Depending on the endpoint it is either an object of
// messages by field name or a list of messages, and an empty list may be returned in place of an empty object.
type responseErrors map[string][]string

func (e *responseErrors) UnmarshalJSON(data []byte) error {
	var raw interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	result := responseErrors{}
	if fields, ok := raw.(map[string]interface{}); ok {
		for field, value := range fields {
			if messages := errorMessages(value); len(messages) != 0 {
				result[field] = messages
			}
		}
	} else if messages := errorMessages(raw); len(messages) != 0 {
		result[baseErrorField] = messages
	}

	*e = result
	return nil
}

func errorMessages(value interface{}) []string {
	switch v := value.(type) {
	case nil:
		return nil
	case string:
		return []string{v}
	case []interface{}:
		var messages []string
		for _, item := range v {
			messages = append(messages, errorMessages(item)...)
		}
		return messages
	default:
		// Not documented, but the failure must not be lost
		raw, err := json.Marshal(v)
		if err != nil {
			return nil
		}
		return []string{string(raw)}
	}
}
