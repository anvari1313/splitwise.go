package splitwise

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Groups A Group represents a collection of users who share expenses together. For example, some users use a Group to
// aggregate expenses related to an apartment. Others use it to represent a trip. Expenses assigned to a group are split
// among the users of that group. Importantly, two users in a Group can also have expenses with one another outside of
// the Group.
type Groups interface {
	// Groups returns the current user groups
	Groups(ctx context.Context) ([]Group, error)

	// GroupByID returns information about a group by its ID
	GroupByID(ctx context.Context, id uint64) (*Group, error)

	// CreateGroup creates a new group and returns it. The current user is added to the group by default.
	CreateGroup(ctx context.Context, group CreateGroupDTO) (*Group, error)

	// DeleteGroup deletes a group by its ID. It destroys all associated records (expenses, etc.).
	DeleteGroup(ctx context.Context, id uint64) error

	// UndeleteGroup restores a deleted group by its ID
	UndeleteGroup(ctx context.Context, id uint64) error

	// AddUserToGroup adds an existing user to a group by their ID and returns the added user
	AddUserToGroup(ctx context.Context, groupID, userID uint64) (*User, error)

	// AddNewUserToGroup adds a user to a group by their name and email and returns the added user. Use AddUserToGroup
	// if the user ID is known.
	AddNewUserToGroup(ctx context.Context, groupID uint64, user NewGroupUser) (*User, error)

	// RemoveUserFromGroup removes a user from a group. It fails if the user has a non-zero balance.
	RemoveUserFromGroup(ctx context.Context, groupID, userID uint64) error
}

// GroupType tells what a group is used for
type GroupType string

const (
	GroupTypeHome   GroupType = "home"
	GroupTypeTrip   GroupType = "trip"
	GroupTypeCouple GroupType = "couple"
	GroupTypeOther  GroupType = "other"

	// GroupTypeApartment is supported by the service, but it recommends to use GroupTypeHome instead
	GroupTypeApartment GroupType = "apartment"

	// GroupTypeHouse is supported by the service, but it recommends to use GroupTypeHome instead
	GroupTypeHouse GroupType = "house"
)

// CreateGroupDTO holds the information of the group to be created. Only Name is required.
type CreateGroupDTO struct {
	Name string

	// Type is not sent if it is empty
	Type GroupType

	// SimplifyByDefault turns on or off simplifying the debts. It is not sent if it is nil.
	SimplifyByDefault *bool

	// Users are the members of the group in addition to the current user
	Users []CreateGroupUser
}

// CreateGroupUser identifies a member of the group to be created. Either UserID or Email must be provided. Empty fields
// are not sent.
type CreateGroupUser struct {
	UserID    uint64
	FirstName string
	LastName  string
	Email     string
}

// NewGroupUser holds the information of a user to be added to a group. All the fields are required.
type NewGroupUser struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
}

type Group struct {
	ID                uint64        `json:"id"`
	Name              string        `json:"name"`
	GroupType         GroupType     `json:"group_type"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
	Members           []GroupMember `json:"members"`
	SimplifyByDefault bool          `json:"simplify_by_default"`
	OriginalDebts     []Debt        `json:"original_debts"`
	SimplifiedDebts   []Debt        `json:"simplified_debts"`
	Avatar            struct {
		Small    string      `json:"small"`
		Medium   string      `json:"medium"`
		Large    string      `json:"large"`
		Xlarge   string      `json:"xlarge"`
		Xxlarge  string      `json:"xxlarge"`
		Original interface{} `json:"original"`
	} `json:"avatar"`
	TallAvatar struct {
		Xlarge string `json:"xlarge"`
		Large  string `json:"large"`
	} `json:"tall_avatar"`
	CustomAvatar bool `json:"custom_avatar"`
	CoverPhoto   struct {
		Xxlarge string `json:"xxlarge"`
		Xlarge  string `json:"xlarge"`
	} `json:"cover_photo"`
	// InviteLink is a link that can be sent to a friend to join the group directly
	InviteLink string `json:"invite_link"`
}

type GroupMember struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Picture   struct {
		Small  string `json:"small"`
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"picture"`
	CustomPicture      bool   `json:"custom_picture"`
	Email              string `json:"email"`
	RegistrationStatus string `json:"registration_status"`
	Balance            []struct {
		Amount       string `json:"amount"`
		CurrencyCode string `json:"currency_code"`
	} `json:"balance"`
}

type Debt struct {
	CurrencyCode string `json:"currency_code"`
	From         int    `json:"from"`
	To           int    `json:"to"`
	Amount       string `json:"amount"`
}

type groupsResponse struct {
	Groups []Group `json:"groups"`
}

func (c client) Groups(ctx context.Context) ([]Group, error) {
	url := c.baseURL + "/api/v3.0/get_groups"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	token, err := c.AuthProvider.Auth()
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", "Bearer "+token)
	res, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = res.Body.Close()
	}()

	err = c.checkError(res)
	if err != nil {
		return nil, err
	}

	var response groupsResponse
	err = json.NewDecoder(res.Body).Decode(&response)
	if err != nil {
		return nil, err
	}

	return response.Groups, nil
}

type groupByIDResponse struct {
	Group Group `json:"group"`
}

func (c client) GroupByID(ctx context.Context, id uint64) (*Group, error) {
	url := c.baseURL + "/api/v3.0/get_group/" + strconv.FormatUint(id, 10)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	token, err := c.AuthProvider.Auth()
	if err != nil {
		return nil, err
	}

	req.Header.Add("Authorization", "Bearer "+token)
	res, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = res.Body.Close()
	}()

	err = c.checkError(res)
	if err != nil {
		return nil, err
	}

	var response groupByIDResponse
	err = json.NewDecoder(res.Body).Decode(&response)
	if err != nil {
		return nil, err
	}

	return &response.Group, nil
}

// groupCreateBody builds the request body of CreateGroup. The API accepts the users only as flattened properties.
func groupCreateBody(group CreateGroupDTO) (map[string]interface{}, error) {
	body := map[string]interface{}{"name": group.Name}
	if group.Type != "" {
		body["group_type"] = group.Type
	}
	if group.SimplifyByDefault != nil {
		body["simplify_by_default"] = *group.SimplifyByDefault
	}

	for i, user := range group.Users {
		if user.UserID == 0 && user.Email == "" {
			return nil, fmt.Errorf("splitwise: either user ID or email is required for the group user at index %d", i)
		}

		prefix := fmt.Sprintf("users__%d__", i)
		if user.UserID != 0 {
			body[prefix+"user_id"] = user.UserID
		}
		if user.FirstName != "" {
			body[prefix+"first_name"] = user.FirstName
		}
		if user.LastName != "" {
			body[prefix+"last_name"] = user.LastName
		}
		if user.Email != "" {
			body[prefix+"email"] = user.Email
		}
	}

	return body, nil
}

type groupCreateResponse struct {
	responseStatus
	Group Group `json:"group"`
}

func (c client) CreateGroup(ctx context.Context, group CreateGroupDTO) (*Group, error) {
	body, err := groupCreateBody(group)
	if err != nil {
		return nil, err
	}

	var response groupCreateResponse
	err = c.doRequest(ctx, http.MethodPost, "/create_group", nil, body, &response)
	if err != nil {
		return nil, err
	}
	if err = response.err(); err != nil {
		return nil, err
	}

	return &response.Group, nil
}

type groupStatusResponse struct {
	responseStatus
}

func (c client) groupStatusRequest(ctx context.Context, path string, body interface{}) error {
	var response groupStatusResponse
	err := c.doRequest(ctx, http.MethodPost, path, nil, body, &response)
	if err != nil {
		return err
	}

	return response.err()
}

func (c client) DeleteGroup(ctx context.Context, id uint64) error {
	return c.groupStatusRequest(ctx, "/delete_group/"+strconv.FormatUint(id, 10), nil)
}

func (c client) UndeleteGroup(ctx context.Context, id uint64) error {
	return c.groupStatusRequest(ctx, "/undelete_group/"+strconv.FormatUint(id, 10), nil)
}

// groupUserIDBody is the request body for adding or removing a user by ID
type groupUserIDBody struct {
	GroupID uint64 `json:"group_id"`
	UserID  uint64 `json:"user_id"`
}

type groupNewUserBody struct {
	GroupID uint64 `json:"group_id"`
	NewGroupUser
}

type groupAddUserResponse struct {
	responseStatus
	User User `json:"user"`
}

func (c client) groupAddUser(ctx context.Context, body interface{}) (*User, error) {
	var response groupAddUserResponse
	err := c.doRequest(ctx, http.MethodPost, "/add_user_to_group", nil, body, &response)
	if err != nil {
		return nil, err
	}
	if err = response.err(); err != nil {
		return nil, err
	}

	return &response.User, nil
}

func (c client) AddUserToGroup(ctx context.Context, groupID, userID uint64) (*User, error) {
	return c.groupAddUser(ctx, groupUserIDBody{GroupID: groupID, UserID: userID})
}

func (c client) AddNewUserToGroup(ctx context.Context, groupID uint64, user NewGroupUser) (*User, error) {
	return c.groupAddUser(ctx, groupNewUserBody{GroupID: groupID, NewGroupUser: user})
}

func (c client) RemoveUserFromGroup(ctx context.Context, groupID, userID uint64) error {
	return c.groupStatusRequest(ctx, "/remove_user_from_group", groupUserIDBody{GroupID: groupID, UserID: userID})
}
