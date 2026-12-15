package splitwise

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// requestTestAuth is an AuthProvider that always fails
type requestTestAuth struct{ err error }

func (a requestTestAuth) Auth() (string, error) {
	return "", a.err
}

// testRequest runs subtests that check the request sent by call and the errors returned by it. An empty body means that
// the request must not have one.
func testRequest(t *testing.T, method, path, body string, call func(c *client) (interface{}, error)) {
	t.Helper()

	newClient := func(t *testing.T, status int, response string) *client {
		return newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
			if req.Method != method {
				t.Errorf("got method %s, want %s", req.Method, method)
			}
			if req.URL.String() != path {
				t.Errorf("got URL %s, want %s", req.URL, path)
			}
			if got := req.Header["Authorization"]; !reflect.DeepEqual(got, []string{"Bearer api-key"}) {
				t.Errorf("unexpected authorization %q", got)
			}
			var contentType []string
			if body != "" {
				contentType = []string{"application/json"}
			}
			if got := req.Header["Content-Type"]; !reflect.DeepEqual(got, contentType) {
				t.Errorf("got content type %q, want %q", got, contentType)
			}
			got, err := io.ReadAll(req.Body)
			if err != nil {
				t.Error(err)
			}
			if string(got) != body {
				t.Errorf("got body %s, want %s", got, body)
			}

			rw.WriteHeader(status)
			_, _ = rw.Write([]byte(response))
		})
	}
	checkNil := func(t *testing.T, result interface{}) {
		t.Helper()
		if !reflect.ValueOf(result).IsNil() {
			t.Errorf("unexpected result %+v", result)
		}
	}

	t.Run("request", func(t *testing.T) {
		if _, err := call(newClient(t, http.StatusOK, `{}`)); err != nil {
			t.Fatal(err)
		}
	})

	for status, want := range map[int]error{
		http.StatusUnauthorized:        ErrInvalidToken,
		http.StatusForbidden:           ErrPermissionDenied,
		http.StatusNotFound:            ErrRecordNotFound,
		http.StatusInternalServerError: ErrSplitwiseServer,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			result, err := call(newClient(t, status, `{}`))
			if !errors.Is(err, want) {
				t.Errorf("got error %v, want %v", err, want)
			}
			checkNil(t, result)
		})
	}

	t.Run("invalid JSON", func(t *testing.T) {
		result, err := call(newClient(t, http.StatusOK, `<html>`))
		var syntaxErr *json.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Errorf("unexpected error %v", err)
		}
		checkNil(t, result)
	})

	t.Run("auth error", func(t *testing.T) {
		c := newTestClient(t, func(http.ResponseWriter, *http.Request) {
			t.Error("unexpected request")
		})
		want := errors.New("no token")
		c.AuthProvider = requestTestAuth{err: want}

		result, err := call(c)
		if !errors.Is(err, want) {
			t.Errorf("got error %v, want %v", err, want)
		}
		checkNil(t, result)
	})
}

// checkCurrentUser checks the values used in the responses of the tests
func checkCurrentUser(t *testing.T, user *CurrentUser) {
	t.Helper()

	if user.ID != 1313 || user.FirstName != "John" || user.LastName != "Petrucci" || user.Email != "john@gmail.com" {
		t.Errorf("unexpected user %+v", user)
	}
	if user.DefaultCurrency != "USD" || user.DefaultGroupID != -1 || user.NotificationsCount != 5 ||
		!user.Notifications.AddedAsFriend || user.Notifications.ExpenseAdded {
		t.Errorf("unexpected user settings %+v", user)
	}
}

func TestClient_CurrentUser(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/get_current_user" {
				t.Error("invalid URL request")
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"user": {
					"id": 1313,
					"first_name": "John",
					"last_name":"Petrucci",
					"picture":{
						"small": "https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/small_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
						"medium":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/medium_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
						"large":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/large_a89sdf15-ce23-58c6-1d42-992785702938.jpeg"
					},
					"custom_picture": true,
					"email": "john@gmail.com",
					"registration_status": "confirmed",
					"force_refresh_at": null,
					"locale": "en",
					"country_code": "FR",
					"date_format": "MM/DD/YYYY",
					"default_currency": "USD",
					"default_group_id": -1,
					"notifications_read": "2021-10-23T07:15:37Z",
					"notifications_count": 5,
					"notifications": {
						"added_as_friend": true,
						"added_to_group": true,
						"expense_added": false,
						"expense_updated": false,
						"bills": true,
						"payments": true,
						"monthly_summary": true,
						"announcements": true
					}
				}
			}`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		user, err := c.CurrentUser(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		checkCurrentUser(t, user)
	})

	testRequest(t, http.MethodGet, "/api/v3.0/get_current_user", "", func(c *client) (interface{}, error) {
		return c.CurrentUser(context.Background())
	})
}

func TestClient_UserByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/get_user/1313" {
				t.Error("invalid URL request")
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"user": {
					"id": 1313,
					"first_name": "John",
					"last_name":"Petrucci",
					"picture":{
						"small": "https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/small_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
						"medium":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/medium_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
						"large":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/large_a89sdf15-ce23-58c6-1d42-992785702938.jpeg"
					},
					"custom_picture": true,
					"email": "john@gmail.com",
					"registration_status": "confirmed"
				}
			}`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		user, err := c.UserByID(context.Background(), 1313)
		if err != nil {
			t.Fatal(err)
		}
		if user.ID != 1313 || user.FirstName != "John" || user.LastName != "Petrucci" || user.Email != "john@gmail.com" ||
			!user.CustomPicture || user.RegistrationStatus != "confirmed" {
			t.Errorf("unexpected user %+v", user)
		}
	})

	testRequest(t, http.MethodGet, "/api/v3.0/get_user/1313", "", func(c *client) (interface{}, error) {
		return c.UserByID(context.Background(), 1313)
	})
}

func TestClient_UpdateUser(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/update_user/1313" {
				t.Error("invalid URL request")
			}

			reqBody, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fail()
			}

			expectedReqBody := `{"default_currency":"USD","email":"john@gmail.com","first_name":"Petrucci","last_name":"John","locale":"en","password":"password"}`
			if string(reqBody) != expectedReqBody {
				t.FailNow()
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"user": {
					"id": 1313,
					"first_name": "John",
					"last_name":"Petrucci",
					"picture":{
						"small": "https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/small_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
						"medium":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/medium_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
						"large":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/large_a89sdf15-ce23-58c6-1d42-992785702938.jpeg"
					},
					"custom_picture": true,
					"email": "john@gmail.com",
					"registration_status": "confirmed",
					"force_refresh_at": null,
					"locale": "en",
					"country_code": "FR",
					"date_format": "MM/DD/YYYY",
					"default_currency": "USD",
					"default_group_id": -1,
					"notifications_read": "2021-10-23T07:15:37Z",
					"notifications_count": 5,
					"notifications": {
						"added_as_friend": true,
						"added_to_group": true,
						"expense_added": false,
						"expense_updated": false,
						"bills": true,
						"payments": true,
						"monthly_summary": true,
						"announcements": true
					}
				}
			}`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		user, err := c.UpdateUser(context.Background(), 1313,
			UserLastNameField("John"),
			UserFirstNameField("Petrucci"),
			UserEmailField("john@gmail.com"),
			UserPasswordField("password"),
			UserLocaleField("en"),
			UserDefaultCurrencyField("USD"))
		if err != nil {
			t.Fatal(err)
		}
		checkCurrentUser(t, user)
	})

	t.Run("with fields", func(t *testing.T) {
		body := `{"email":"john@gmail.com","first_name":"John"}`
		testRequest(t, http.MethodPost, "/api/v3.0/update_user/1313", body, func(c *client) (interface{}, error) {
			return c.UpdateUser(context.Background(), 1313, UserFirstNameField("John"), UserEmailField("john@gmail.com"))
		})
	})

	t.Run("without fields", func(t *testing.T) {
		testRequest(t, http.MethodPost, "/api/v3.0/update_user/1313", `{}`, func(c *client) (interface{}, error) {
			return c.UpdateUser(context.Background(), 1313)
		})
	})

	t.Run("invalid field value", func(t *testing.T) {
		c := newTestClient(t, func(http.ResponseWriter, *http.Request) {
			t.Error("unexpected request")
		})

		user, err := c.UpdateUser(context.Background(), 1313, &userUpdatableField{key: "email", value: func() {}})
		var typeErr *json.UnsupportedTypeError
		if !errors.As(err, &typeErr) {
			t.Errorf("unexpected error %v", err)
		}
		if user != nil {
			t.Errorf("unexpected user %+v", user)
		}
	})
}

func TestClient_UpdateUser_response(t *testing.T) {
	tests := []struct {
		name, body string
		failed     bool
	}{
		{name: "in the user field", body: `{"user": {"id": 1313, "locale": "en"}, "errors": {}}`},
		{name: "as documented", body: `{"id": 1313, "locale": "en"}`},
		{name: "failure", body: `{"user": null, "errors": {"email": ["is invalid"]}}`, failed: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
				_, _ = rw.Write([]byte(tt.body))
			})

			user, err := c.UpdateUser(context.Background(), 1313, UserLocaleField("en"))
			if tt.failed {
				var respErr *ResponseError
				if !errors.As(err, &respErr) || user != nil {
					t.Fatalf("unexpected result %+v, %v", user, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if user.ID != 1313 || user.Locale != "en" {
				t.Errorf("unexpected user %+v", user)
			}
		})
	}
}
