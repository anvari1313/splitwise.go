package splitwise

import (
	"context"
	"net/http"
	"strconv"
)

// Users resources to access and modify user information.
type Users interface {
	// CurrentUser returns information about the current user
	CurrentUser(ctx context.Context) (*CurrentUser, error)

	// UserByID returns a user information by their id
	UserByID(ctx context.Context, id uint64) (*User, error)

	// UpdateUser updates a user's information by their ID and returns the result
	UpdateUser(ctx context.Context, id uint64, fields ...UserUpdatableField) (*CurrentUser, error)
}

type currentUserResponse struct {
	User CurrentUser `json:"user"`
}

type CurrentUser struct {
	ID        uint64 `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Picture   struct {
		Small  string `json:"small"`
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"picture"`
	CustomPicture      bool        `json:"custom_picture"`
	Email              string      `json:"email"`
	RegistrationStatus string      `json:"registration_status"`
	ForceRefreshAt     interface{} `json:"force_refresh_at"` // TODO: Data type is not known.
	Locale             string      `json:"locale"`
	CountryCode        string      `json:"country_code"`
	DateFormat         string      `json:"date_format"`
	DefaultCurrency    string      `json:"default_currency"`
	DefaultGroupID     int64       `json:"default_group_id"`
	NotificationsRead  string      `json:"notifications_read"` // TODO: Convert it to time.Date type
	NotificationsCount uint        `json:"notifications_count"`
	Notifications      struct {
		AddedAsFriend  bool `json:"added_as_friend"`
		AddedToGroup   bool `json:"added_to_group"`
		ExpenseAdded   bool `json:"expense_added"`
		ExpenseUpdated bool `json:"expense_updated"`
		Bills          bool `json:"bills"`
		Payments       bool `json:"payments"`
		MonthlySummary bool `json:"monthly_summary"`
		Announcements  bool `json:"announcements"`
	} `json:"notifications"`
}

// CurrentUser returns information about the current user
func (c client) CurrentUser(ctx context.Context) (*CurrentUser, error) {
	var response currentUserResponse
	err := c.doRequest(ctx, http.MethodGet, "/get_current_user", nil, nil, &response)
	if err != nil {
		return nil, err
	}

	return &response.User, nil
}

type userResponse struct {
	User User `json:"user"`
}

type User struct {
	ID        uint64 `json:"id"`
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
}

// UserByID returns a user information by their id.
func (c client) UserByID(ctx context.Context, id uint64) (*User, error) {
	var response userResponse
	err := c.doRequest(ctx, http.MethodGet, "/get_user/"+strconv.FormatUint(id, 10), nil, nil, &response)
	if err != nil {
		return nil, err
	}

	return &response.User, nil
}

// updateUserResponse accepts the user either in the "user" field or, as it is documented, as the response itself
type updateUserResponse struct {
	responseStatus
	CurrentUser
	User *CurrentUser `json:"user"`
}

func (c client) UpdateUser(ctx context.Context, id uint64, fields ...UserUpdatableField) (*CurrentUser, error) {
	body := map[string]interface{}{}
	for _, field := range fields {
		body[field.Key()] = field.Value()
	}

	var response updateUserResponse
	err := c.doRequest(ctx, http.MethodPost, "/update_user/"+strconv.FormatUint(id, 10), nil, body, &response)
	if err != nil {
		return nil, err
	}

	if err = response.err(); err != nil {
		return nil, err
	}

	if response.User == nil {
		return &response.CurrentUser, nil
	}

	return response.User, nil
}

type UserUpdatableField interface {
	Key() string
	Value() interface{}
}

type userUpdatableField struct {
	key   string
	value interface{}
}

func (u userUpdatableField) Key() string {
	return u.key
}

func (u userUpdatableField) Value() interface{} {
	return u.value
}

func UserLastNameField(value string) UserUpdatableField {
	return &userUpdatableField{
		key:   "last_name",
		value: value,
	}
}

func UserFirstNameField(value string) UserUpdatableField {
	return &userUpdatableField{
		key:   "first_name",
		value: value,
	}
}

func UserEmailField(value string) UserUpdatableField {
	return &userUpdatableField{
		key:   "email",
		value: value,
	}
}

func UserPasswordField(value string) UserUpdatableField {
	return &userUpdatableField{
		key:   "password",
		value: value,
	}
}

func UserLocaleField(value string) UserUpdatableField {
	return &userUpdatableField{
		key:   "locale",
		value: value,
	}
}

func UserDefaultCurrencyField(value string) UserUpdatableField {
	return &userUpdatableField{
		key:   "default_currency",
		value: value,
	}
}
