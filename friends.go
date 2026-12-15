package splitwise

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// Friends contains method to work with friend resource
type Friends interface {
	// Friends returns current user's friends
	Friends(ctx context.Context) ([]Friend, error)

	// FriendByID returns the details of the current user's friend with the given user ID
	FriendByID(ctx context.Context, id uint64) (*Friend, error)

	// CreateFriend adds a friend to the current user. If the other user does not exist, NewFriend.FirstName is
	// required. If the other user exists, the given names are ignored by the service. A *ResponseError is returned if
	// the service reports a failure in a 200 OK response.
	CreateFriend(ctx context.Context, friend NewFriend) (*Friend, error)

	// CreateFriends adds multiple friends to the current user at once. The rules of CreateFriend apply to each of them.
	//
	// The operation may partially succeed. In that case both results are set: the friends that have been created and a
	// *ResponseError with the reasons of the failures. So the returned friends should be checked even if the error is
	// not nil.
	CreateFriends(ctx context.Context, friends []NewFriend) ([]Friend, error)

	// DeleteFriend Given a friend ID, break off the friendship between the current user and the specified user. If the
	// service reports a failure in a 200 OK response, it returns false and a *ResponseError with the reason.
	DeleteFriend(ctx context.Context, id uint64) (bool, error)
}

type Friend struct {
	ID                 int    `json:"id"`
	FirstName          string `json:"first_name"`
	LastName           string `json:"last_name"`
	Email              string `json:"email"`
	RegistrationStatus string `json:"registration_status"`
	Picture            struct {
		Small  string `json:"small"`
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"picture"`
	Groups []struct {
		GroupId int `json:"group_id"`
		Balance []struct {
			CurrencyCode string `json:"currency_code"`
			Amount       string `json:"amount"`
		} `json:"balance"`
	} `json:"groups"`
	Balance []struct {
		CurrencyCode string `json:"currency_code"`
		Amount       string `json:"amount"`
	} `json:"balance"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewFriend contains the information needed to add a friend
type NewFriend struct {
	// Email is the email address of the friend and it is required
	Email string

	// FirstName is required only if there is no user with the given email
	FirstName string

	// LastName is optional
	LastName string
}

type friendsResponse struct {
	Friends []Friend `json:"friends"`
}

func (c client) Friends(ctx context.Context) ([]Friend, error) {
	url := c.baseURL + "/api/v3.0/get_friends"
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

	var response friendsResponse
	err = json.NewDecoder(res.Body).Decode(&response)
	if err != nil {
		return nil, err
	}

	return response.Friends, nil
}

type friendByIDResponse struct {
	Friend Friend `json:"friend"`
}

func (c client) FriendByID(ctx context.Context, id uint64) (*Friend, error) {
	var response friendByIDResponse
	err := c.doRequest(ctx, http.MethodGet, "/get_friend/"+strconv.FormatUint(id, 10), nil, nil, &response)
	if err != nil {
		return nil, err
	}

	return &response.Friend, nil
}

type friendCreateRequest struct {
	Email     string `json:"user_email"`
	FirstName string `json:"user_first_name,omitempty"`
	LastName  string `json:"user_last_name,omitempty"`
}

type friendCreateResponse struct {
	responseStatus
	Friend Friend `json:"friend"`
}

func (c client) CreateFriend(ctx context.Context, friend NewFriend) (*Friend, error) {
	var response friendCreateResponse
	err := c.doRequest(ctx, http.MethodPost, "/create_friend", nil, friendCreateRequest(friend), &response)
	if err != nil {
		return nil, err
	}

	if err = response.err(); err != nil {
		return nil, err
	}

	return &response.Friend, nil
}

type friendsCreateResponse struct {
	responseStatus
	Users []Friend `json:"users"`
}

func (c client) CreateFriends(ctx context.Context, friends []NewFriend) ([]Friend, error) {
	body := make(map[string]string)
	for i, friend := range friends {
		prefix := "users__" + strconv.Itoa(i) + "__"
		body[prefix+"email"] = friend.Email
		if friend.FirstName != "" {
			body[prefix+"first_name"] = friend.FirstName
		}
		if friend.LastName != "" {
			body[prefix+"last_name"] = friend.LastName
		}
	}

	var response friendsCreateResponse
	err := c.doRequest(ctx, http.MethodPost, "/create_friends", nil, body, &response)
	if err != nil {
		return nil, err
	}

	// Some friends may have been created even if there are errors
	return response.Users, response.err()
}

type friendDeleteResponse struct {
	responseStatus
}

func (c client) DeleteFriend(ctx context.Context, id uint64) (bool, error) {
	var response friendDeleteResponse
	err := c.doRequest(ctx, http.MethodPost, "/delete_friend/"+strconv.FormatUint(id, 10), nil, nil, &response)
	if err != nil {
		return false, err
	}

	if err = response.err(); err != nil {
		return false, err
	}

	// A response without the success field does not confirm the deletion
	return response.Success != nil && *response.Success, nil
}
