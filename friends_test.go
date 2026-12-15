package splitwise

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

const friendTestJSON = `{
	"id": 1313,
	"first_name": "John",
	"last_name": "Petrucci",
	"email": "john@example.com",
	"registration_status": "confirmed",
	"picture": {
		"small": "https://example.com/small.jpeg",
		"medium": "https://example.com/medium.jpeg",
		"large": "https://example.com/large.jpeg"
	},
	"custom_picture": true,
	"groups": [
		{"group_id": 571, "balance": [{"currency_code": "USD", "amount": "414.5"}]},
		{"group_id": 0, "balance": []}
	],
	"balance": [
		{"currency_code": "USD", "amount": "414.5"},
		{"currency_code": "EUR", "amount": "-10.0"}
	],
	"updated_at": "2021-10-23T07:15:37Z"
}`

// friendTestCheck checks that the friend has the values of friendTestJSON
func friendTestCheck(t *testing.T, friend Friend) {
	t.Helper()

	if friend.ID != 1313 || friend.FirstName != "John" || friend.LastName != "Petrucci" ||
		friend.Email != "john@example.com" || friend.RegistrationStatus != "confirmed" {
		t.Errorf("unexpected user fields %+v", friend)
	}
	if friend.Picture.Small != "https://example.com/small.jpeg" ||
		friend.Picture.Medium != "https://example.com/medium.jpeg" ||
		friend.Picture.Large != "https://example.com/large.jpeg" {
		t.Errorf("unexpected picture %+v", friend.Picture)
	}

	if len(friend.Groups) != 2 {
		t.Fatalf("unexpected groups %+v", friend.Groups)
	}
	group := friend.Groups[0]
	if group.GroupId != 571 || len(group.Balance) != 1 ||
		group.Balance[0].CurrencyCode != "USD" || group.Balance[0].Amount != "414.5" {
		t.Errorf("unexpected group %+v", group)
	}
	if friend.Groups[1].GroupId != 0 || len(friend.Groups[1].Balance) != 0 {
		t.Errorf("unexpected group %+v", friend.Groups[1])
	}

	if len(friend.Balance) != 2 ||
		friend.Balance[0].CurrencyCode != "USD" || friend.Balance[0].Amount != "414.5" ||
		friend.Balance[1].CurrencyCode != "EUR" || friend.Balance[1].Amount != "-10.0" {
		t.Errorf("unexpected balance %+v", friend.Balance)
	}
	if want := time.Date(2021, 10, 23, 7, 15, 37, 0, time.UTC); !friend.UpdatedAt.Equal(want) {
		t.Errorf("unexpected update time %s", friend.UpdatedAt)
	}
}

// friendTestClient returns a client whose server checks the request and answers with the given status and response
func friendTestClient(t *testing.T, method, path, body string, status int, response string) *client {
	t.Helper()

	return newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
		if req.Method != method {
			t.Errorf("unexpected method %s", req.Method)
		}
		if req.URL.String() != path {
			t.Errorf("unexpected URL %s", req.URL)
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

func friendTestCheckError(t *testing.T, err error, want map[string][]string) {
	t.Helper()

	var respErr *ResponseError
	if !errors.As(err, &respErr) {
		t.Fatalf("unexpected error %v", err)
	}
	if !reflect.DeepEqual(respErr.Errors, want) {
		t.Errorf("got errors %v, want %v", respErr.Errors, want)
	}
}

func TestClient_Friends(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/get_friends" {
				t.Error("invalid URL request")
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{"friends": [` + friendTestJSON + `]}`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		friends, err := c.Friends(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(friends) != 1 {
			t.Fatalf("unexpected number of friends %d", len(friends))
		}
		friendTestCheck(t, friends[0])
	})

	testRequest(t, http.MethodGet, "/api/v3.0/get_friends", "", func(c *client) (interface{}, error) {
		return c.Friends(context.Background())
	})
}

func TestClient_FriendByID(t *testing.T) {
	const path = "/api/v3.0/get_friend/1313"

	t.Run("success", func(t *testing.T) {
		c := friendTestClient(t, http.MethodGet, path, "", http.StatusOK, `{"friend": `+friendTestJSON+`}`)

		friend, err := c.FriendByID(context.Background(), 1313)
		if err != nil {
			t.Fatal(err)
		}
		friendTestCheck(t, *friend)
	})

	t.Run("not found", func(t *testing.T) {
		c := friendTestClient(t, http.MethodGet, path, "", http.StatusNotFound,
			`{"errors": {"base": ["Invalid API Request: record not found"]}}`)

		friend, err := c.FriendByID(context.Background(), 1313)
		if !errors.Is(err, ErrRecordNotFound) {
			t.Errorf("unexpected error %v", err)
		}
		if friend != nil {
			t.Errorf("unexpected friend %+v", friend)
		}
	})
}

func TestClient_CreateFriend(t *testing.T) {
	const path = "/api/v3.0/create_friend"

	t.Run("success", func(t *testing.T) {
		c := friendTestClient(t, http.MethodPost, path,
			`{"user_email":"john@example.com","user_first_name":"John","user_last_name":"Petrucci"}`,
			http.StatusOK, `{"friend": `+friendTestJSON+`}`)

		friend, err := c.CreateFriend(context.Background(), NewFriend{
			Email:     "john@example.com",
			FirstName: "John",
			LastName:  "Petrucci",
		})
		if err != nil {
			t.Fatal(err)
		}
		friendTestCheck(t, *friend)
	})

	t.Run("failure without names", func(t *testing.T) {
		c := friendTestClient(t, http.MethodPost, path, `{"user_email":"john@example.com"}`,
			http.StatusOK, `{"errors": {"base": ["Please supply a name for this user"]}}`)

		friend, err := c.CreateFriend(context.Background(), NewFriend{Email: "john@example.com"})
		friendTestCheckError(t, err, map[string][]string{"base": {"Please supply a name for this user"}})
		if friend != nil {
			t.Errorf("unexpected friend %+v", friend)
		}
	})
}

func TestClient_CreateFriends(t *testing.T) {
	const (
		path = "/api/v3.0/create_friends"
		body = `{"users__0__email":"john@example.com","users__0__first_name":"John",` +
			`"users__0__last_name":"Petrucci","users__1__email":"ada@example.com"}`
	)
	newFriends := []NewFriend{
		{Email: "john@example.com", FirstName: "John", LastName: "Petrucci"},
		{Email: "ada@example.com"},
	}

	t.Run("success", func(t *testing.T) {
		c := friendTestClient(t, http.MethodPost, path, body, http.StatusOK,
			`{"users": [`+friendTestJSON+`, {"id": 1314, "email": "ada@example.com"}], "errors": {}}`)

		friends, err := c.CreateFriends(context.Background(), newFriends)
		if err != nil {
			t.Fatal(err)
		}
		if len(friends) != 2 {
			t.Fatalf("unexpected number of friends %d", len(friends))
		}
		friendTestCheck(t, friends[0])
		if friends[1].ID != 1314 || friends[1].Email != "ada@example.com" {
			t.Errorf("unexpected friend %+v", friends[1])
		}
	})

	t.Run("partial success", func(t *testing.T) {
		c := friendTestClient(t, http.MethodPost, path, body, http.StatusOK,
			`{"users": [`+friendTestJSON+`], "errors": {"base": ["Please supply a name for this user"]}}`)

		friends, err := c.CreateFriends(context.Background(), newFriends)
		friendTestCheckError(t, err, map[string][]string{"base": {"Please supply a name for this user"}})
		if len(friends) != 1 {
			t.Fatalf("unexpected number of friends %d", len(friends))
		}
		friendTestCheck(t, friends[0])
	})

	t.Run("failure", func(t *testing.T) {
		c := friendTestClient(t, http.MethodPost, path, body, http.StatusOK,
			`{"users": [], "errors": {"base": ["Please supply a name for this user"]}}`)

		friends, err := c.CreateFriends(context.Background(), newFriends)
		friendTestCheckError(t, err, map[string][]string{"base": {"Please supply a name for this user"}})
		if len(friends) != 0 {
			t.Errorf("unexpected friends %+v", friends)
		}
	})
}

func TestClient_DeleteFriend(t *testing.T) {
	const path = "/api/v3.0/delete_friend/1313"

	t.Run("success", func(t *testing.T) {
		c := friendTestClient(t, http.MethodPost, path, "", http.StatusOK, `{"success": true, "errors": []}`)

		deleted, err := c.DeleteFriend(context.Background(), 1313)
		if err != nil {
			t.Fatal(err)
		}
		if !deleted {
			t.Error("friend is not deleted")
		}
	})

	t.Run("failure", func(t *testing.T) {
		c := friendTestClient(t, http.MethodPost, path, "", http.StatusOK,
			`{"success": false, "errors": {"base": ["There was an issue deleting that friendship"]}}`)

		deleted, err := c.DeleteFriend(context.Background(), 1313)
		friendTestCheckError(t, err, map[string][]string{"base": {"There was an issue deleting that friendship"}})
		if deleted {
			t.Error("friend is deleted")
		}
	})
}

// The API reports some failures in an undocumented "error" field instead of "errors"
func TestClient_friendSingularError(t *testing.T) {
	calls := map[string]func(c *client) error{
		`{"error": "some reason"}`: func(c *client) error {
			_, err := c.CreateFriend(context.Background(), NewFriend{Email: "ada@example.com"})
			return err
		},
		`{"success": false, "error": "some reason"}`: func(c *client) error {
			_, err := c.DeleteFriend(context.Background(), 1)
			return err
		},
	}

	for body, call := range calls {
		t.Run(body, func(t *testing.T) {
			c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
				_, _ = rw.Write([]byte(body))
			})

			err := call(c)
			var respErr *ResponseError
			if !errors.As(err, &respErr) {
				t.Fatalf("unexpected error %v", err)
			}
			if got := respErr.Errors["base"]; len(got) != 1 || got[0] != "some reason" {
				t.Errorf("unexpected errors %v", respErr.Errors)
			}
		})
	}
}
