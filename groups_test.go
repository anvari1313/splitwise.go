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

// checkGroup checks the values used in the responses of the tests of Groups and GroupByID
func checkGroup(t *testing.T, group Group) {
	t.Helper()

	if group.ID != 0 || group.Name != "Non-group expenses" {
		t.Errorf("unexpected group %+v", group)
	}
	if want := time.Date(2019, 9, 8, 10, 6, 5, 0, time.UTC); !group.CreatedAt.Equal(want) {
		t.Errorf("unexpected creation time %s", group.CreatedAt)
	}
	if len(group.Members) != 1 || group.Members[0].ID != 1313 || len(group.Members[0].Balance) != 1 ||
		group.Members[0].Balance[0].Amount != "-10465000.0" {
		t.Errorf("unexpected members %+v", group.Members)
	}
	if want := (Debt{CurrencyCode: "IRR", From: 1314, To: 1313, Amount: "525000.0"}); len(group.SimplifiedDebts) != 2 ||
		group.SimplifiedDebts[1] != want {
		t.Errorf("unexpected simplified debts %+v", group.SimplifiedDebts)
	}
}

func TestClient_Groups(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/get_groups" {
				t.Error("invalid URL request")
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"groups": [
					{
						"id": 0,
						"name": "Non-group expenses",
						"created_at": "2019-09-08T10:06:05Z",
						"updated_at": "2021-11-25T18:31:14Z",
						"members": [
							{
								"id": 1313,
								"first_name": "John",
								"last_name": "Petrucci",
								"picture": {
									"small": "https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/small_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
									"medium":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/medium_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
									"large":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/large_a89sdf15-ce23-58c6-1d42-992785702938.jpeg"
								},
								"custom_picture": true,
								"email": "john@gmail.com",
								"registration_status": "confirmed",
								"balance": [
									{
										"amount": "-10465000.0",
										"currency_code": "IRR"
									}
								]
							}
						],
						"simplify_by_default": false,
						"original_debts": [
							{
								"currency_code": "IRR",
								"from": 1313,
								"to": 1314,
								"amount": "9940000.0"
							},
							{
								"currency_code": "IRR",
								"from": 1313,
								"to": 1314,
								"amount": "525000.0"
							}
						],
						"simplified_debts": [
							{
								"currency_code": "IRR",
								"from": 1313,
								"to": 1314,
								"amount": "9940000.0"
							},
							{
								"currency_code": "IRR",
								"from": 1314,
								"to": 1313,
								"amount": "525000.0"
							}
						],
						"avatar": {
							"small": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-50px.png",
							"medium": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-100px.png",
							"large": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-200px.png",
							"xlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-500px.png",
							"xxlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-1000px.png",
							"original": null
						},
						"tall_avatar": {
							"xlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_tall_avatars/avatar-nongroup-288px.png",
							"large": "https://s3.amazonaws.com/splitwise/uploads/group/default_tall_avatars/avatar-nongroup-192px.png"
						},
						"custom_avatar": false,
						"cover_photo": {
							"xxlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_cover_photos/coverphoto-nongroup-1000px.png",
							"xlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_cover_photos/coverphoto-nongroup-500px.png"
						}
					}
				]
			}`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		groups, err := c.Groups(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(groups) != 1 {
			t.Fatalf("unexpected number of groups %d", len(groups))
		}
		checkGroup(t, groups[0])
	})

	testRequest(t, http.MethodGet, "/api/v3.0/get_groups", "", func(c *client) (interface{}, error) {
		return c.Groups(context.Background())
	})
}

func TestClient_GroupByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/get_group/1" {
				t.Error("invalid URL request")
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"group": {
					"id": 0,
					"name": "Non-group expenses",
					"created_at": "2019-09-08T10:06:05Z",
					"updated_at": "2021-11-25T18:31:14Z",
					"members": [
						{
							"id": 1313,
							"first_name": "John",
							"last_name": "Petrucci",
							"picture": {
								"small": "https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/small_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
								"medium":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/medium_a89sdf15-ce23-58c6-1d42-992785702938.jpeg",
								"large":"https://splitwise.s3.amazonaws.com/uploads/user/avatar/1313/large_a89sdf15-ce23-58c6-1d42-992785702938.jpeg"
							},
							"custom_picture": true,
							"email": "john@gmail.com",
							"registration_status": "confirmed",
							"balance": [
								{
									"amount": "-10465000.0",
									"currency_code": "IRR"
								}
							]
						}
					],
					"simplify_by_default": false,
					"original_debts": [
						{
							"currency_code": "IRR",
							"from": 1313,
							"to": 1314,
							"amount": "9940000.0"
						},
						{
							"currency_code": "IRR",
							"from": 1313,
							"to": 1314,
							"amount": "525000.0"
						}
					],
					"simplified_debts": [
						{
							"currency_code": "IRR",
							"from": 1313,
							"to": 1314,
							"amount": "9940000.0"
						},
						{
							"currency_code": "IRR",
							"from": 1314,
							"to": 1313,
							"amount": "525000.0"
						}
					],
					"avatar": {
						"small": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-50px.png",
						"medium": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-100px.png",
						"large": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-200px.png",
						"xlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-500px.png",
						"xxlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_avatars/v2021/avatar-nongroup-1000px.png",
						"original": null
					},
					"tall_avatar": {
						"xlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_tall_avatars/avatar-nongroup-288px.png",
						"large": "https://s3.amazonaws.com/splitwise/uploads/group/default_tall_avatars/avatar-nongroup-192px.png"
					},
					"custom_avatar": false,
					"cover_photo": {
						"xxlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_cover_photos/coverphoto-nongroup-1000px.png",
						"xlarge": "https://s3.amazonaws.com/splitwise/uploads/group/default_cover_photos/coverphoto-nongroup-500px.png"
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

		group, err := c.GroupByID(context.Background(), 1)
		if err != nil {
			t.Fatal(err)
		}
		checkGroup(t, *group)
	})

	testRequest(t, http.MethodGet, "/api/v3.0/get_group/1", "", func(c *client) (interface{}, error) {
		return c.GroupByID(context.Background(), 1)
	})
}

// groupTestClient returns a client whose server expects a single kind of POST request and answers it with 200 OK
func groupTestClient(t *testing.T, path, wantBody, response string) *client {
	t.Helper()

	return newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			t.Errorf("unexpected method %s", req.Method)
		}
		if req.URL.String() != "/api/v3.0"+path {
			t.Errorf("unexpected URL %s", req.URL)
		}
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		if string(body) != wantBody {
			t.Errorf("got body %s, want %s", body, wantBody)
		}
		_, _ = rw.Write([]byte(response))
	})
}

func groupCheckResponseError(t *testing.T, err error, want map[string][]string) {
	t.Helper()

	var respErr *ResponseError
	if !errors.As(err, &respErr) {
		t.Fatalf("unexpected error %v", err)
	}
	if !reflect.DeepEqual(respErr.Errors, want) {
		t.Errorf("got errors %v, want %v", respErr.Errors, want)
	}
}

func TestClient_CreateGroup(t *testing.T) {
	simplify, noSimplify := true, false
	tests := []struct {
		name  string
		group CreateGroupDTO
		body  string
	}{
		{
			name:  "only name",
			group: CreateGroupDTO{Name: "Trip"},
			body:  `{"name":"Trip"}`,
		},
		{
			name:  "explicit false",
			group: CreateGroupDTO{Name: "Trip", SimplifyByDefault: &noSimplify},
			body:  `{"name":"Trip","simplify_by_default":false}`,
		},
		{
			name: "all fields",
			group: CreateGroupDTO{
				Name:              "Trip",
				Type:              GroupTypeTrip,
				SimplifyByDefault: &simplify,
				Users: []CreateGroupUser{
					{FirstName: "Alan", LastName: "Turing", Email: "alan@example.org"},
					{UserID: 5823},
				},
			},
			body: `{"group_type":"trip","name":"Trip","simplify_by_default":true,` +
				`"users__0__email":"alan@example.org","users__0__first_name":"Alan","users__0__last_name":"Turing",` +
				`"users__1__user_id":5823}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := groupTestClient(t, "/create_group", tt.body, `{"group": {
				"id": 321,
				"name": "Trip",
				"group_type": "trip",
				"simplify_by_default": true,
				"members": [{"id": 5823, "first_name": "Ada"}],
				"invite_link": "https://www.splitwise.com/join/abQwErTyuI+12"
			}}`)

			got, err := c.CreateGroup(context.Background(), tt.group)
			if err != nil {
				t.Fatal(err)
			}

			want := &Group{
				ID:                321,
				Name:              "Trip",
				GroupType:         GroupTypeTrip,
				SimplifyByDefault: true,
				Members:           []GroupMember{{ID: 5823, FirstName: "Ada"}},
				InviteLink:        "https://www.splitwise.com/join/abQwErTyuI+12",
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}

	t.Run("failure", func(t *testing.T) {
		c := groupTestClient(t, "/create_group", `{"name":"Trip","users__0__user_id":1}`,
			`{"errors": {"base": ["You cannot add unknown users to a group by user_id"]}}`)

		group, err := c.CreateGroup(context.Background(), CreateGroupDTO{Name: "Trip", Users: []CreateGroupUser{{UserID: 1}}})
		groupCheckResponseError(t, err, map[string][]string{"base": {"You cannot add unknown users to a group by user_id"}})
		if group != nil {
			t.Errorf("unexpected group %+v", group)
		}
	})

	t.Run("unidentified user", func(t *testing.T) {
		c := newTestClient(t, func(http.ResponseWriter, *http.Request) {
			t.Error("unexpected request")
		})

		_, err := c.CreateGroup(context.Background(), CreateGroupDTO{Name: "Trip", Users: []CreateGroupUser{{FirstName: "Alan"}}})
		if err == nil {
			t.Error("expected an error")
		}
	})
}

func TestClient_groupStatusMethods(t *testing.T) {
	tests := []struct {
		name, path, body string
		call             func(c *client) error
		failure          string
		want             map[string][]string
	}{
		{
			name:    "DeleteGroup",
			path:    "/delete_group/321",
			call:    func(c *client) error { return c.DeleteGroup(context.Background(), 321) },
			failure: `{"success": false}`,
			want:    nil,
		},
		{
			name:    "UndeleteGroup",
			path:    "/undelete_group/321",
			call:    func(c *client) error { return c.UndeleteGroup(context.Background(), 321) },
			failure: `{"success": false, "errors": ["You do not have permission to undelete this group."]}`,
			want:    map[string][]string{"base": {"You do not have permission to undelete this group."}},
		},
		{
			name:    "RemoveUserFromGroup",
			path:    "/remove_user_from_group",
			body:    `{"group_id":321,"user_id":5823}`,
			call:    func(c *client) error { return c.RemoveUserFromGroup(context.Background(), 321, 5823) },
			failure: `{"success": false, "errors": {"base": ["The user has a non-zero balance"]}}`,
			want:    map[string][]string{"base": {"The user has a non-zero balance"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name+" success", func(t *testing.T) {
			if err := tt.call(groupTestClient(t, tt.path, tt.body, `{"success": true}`)); err != nil {
				t.Fatal(err)
			}
		})
		t.Run(tt.name+" failure", func(t *testing.T) {
			err := tt.call(groupTestClient(t, tt.path, tt.body, tt.failure))
			groupCheckResponseError(t, err, tt.want)
		})
	}
}

func TestClient_groupAddUserMethods(t *testing.T) {
	tests := []struct {
		name, body string
		call       func(c *client) (*User, error)
	}{
		{
			name: "AddUserToGroup",
			body: `{"group_id":321,"user_id":5823}`,
			call: func(c *client) (*User, error) { return c.AddUserToGroup(context.Background(), 321, 5823) },
		},
		{
			name: "AddNewUserToGroup",
			body: `{"group_id":321,"first_name":"Grace","last_name":"Hopper","email":"gracehopper@example.com"}`,
			call: func(c *client) (*User, error) {
				return c.AddNewUserToGroup(context.Background(), 321, NewGroupUser{
					FirstName: "Grace",
					LastName:  "Hopper",
					Email:     "gracehopper@example.com",
				})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name+" success", func(t *testing.T) {
			got, err := tt.call(groupTestClient(t, "/add_user_to_group", tt.body, `{
				"success": true,
				"user": {"id": 5823, "first_name": "Grace", "last_name": "Hopper", "email": "gracehopper@example.com"},
				"errors": {}
			}`))
			if err != nil {
				t.Fatal(err)
			}

			want := &User{ID: 5823, FirstName: "Grace", LastName: "Hopper", Email: "gracehopper@example.com"}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
		t.Run(tt.name+" failure", func(t *testing.T) {
			user, err := tt.call(groupTestClient(t, "/add_user_to_group", tt.body, `{
				"success": false,
				"user": null,
				"errors": {"base": ["That user cannot be a member of this group"]}
			}`))
			groupCheckResponseError(t, err, map[string][]string{"base": {"That user cannot be a member of this group"}})
			if user != nil {
				t.Errorf("unexpected user %+v", user)
			}
		})
	}
}
