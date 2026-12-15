package splitwise

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Notifications contains methods to access the recent activity on the current user's account
type Notifications interface {
	// Notifications returns the recent activity on the current user's account, with the most recent items first.
	//
	// Use NotificationsUpdatedAfter and NotificationsLimit to restrict the result. The service applies its own
	// (large) limit on the number of returned notifications in any case.
	Notifications(ctx context.Context, options ...NotificationsOption) ([]Notification, error)
}

// NotificationType indicates what a notification is about.
//
// Splitwise may add new types without warning, so values other than the constants of this package must be expected.
type NotificationType int

const (
	NotificationTypeExpenseAdded             NotificationType = 0
	NotificationTypeExpenseUpdated           NotificationType = 1
	NotificationTypeExpenseDeleted           NotificationType = 2
	NotificationTypeCommentAdded             NotificationType = 3
	NotificationTypeAddedToGroup             NotificationType = 4
	NotificationTypeRemovedFromGroup         NotificationType = 5
	NotificationTypeGroupDeleted             NotificationType = 6
	NotificationTypeGroupSettingsChanged     NotificationType = 7
	NotificationTypeAddedAsFriend            NotificationType = 8
	NotificationTypeRemovedAsFriend          NotificationType = 9
	NotificationTypeNews                     NotificationType = 10 // The source should include a URL
	NotificationTypeDebtSimplification       NotificationType = 11
	NotificationTypeGroupUndeleted           NotificationType = 12
	NotificationTypeExpenseUndeleted         NotificationType = 13
	NotificationTypeGroupCurrencyConversion  NotificationType = 14
	NotificationTypeFriendCurrencyConversion NotificationType = 15
)

// Notification is an item of the recent activity on the current user's account
type Notification struct {
	ID        uint64           `json:"id"`
	Type      NotificationType `json:"type"`
	CreatedAt time.Time        `json:"created_at"`
	// CreatedBy is the ID of the user who caused the notification
	CreatedBy uint64 `json:"created_by"`
	// Source is the subject of the notification. It may be nil.
	Source   *NotificationSource `json:"source"`
	ImageURL string              `json:"image_url"`
	// ImageShape is either "square" or "circle"
	ImageShape string `json:"image_shape"`
	// Content is suitable for display in HTML. It uses only the <strong>, <strike>, <small>, <br> and <font> tags.
	Content string `json:"content"`
}

// NotificationSource is the subject of a notification
type NotificationSource struct {
	// Type is the type of the subject, e.g. "Expense"
	Type string `json:"type"`
	ID   uint64 `json:"id"`
	// URL may be nil
	URL *string `json:"url"`
}

// NotificationsOption restricts the result of Notifications
type NotificationsOption func(query url.Values)

// NotificationsUpdatedAfter returns only the notifications after the given time. It has a precision of one second;
// fractions are dropped.
func NotificationsUpdatedAfter(t time.Time) NotificationsOption {
	return func(query url.Values) {
		query.Set("updated_after", t.UTC().Format(time.RFC3339))
	}
}

// NotificationsLimit limits the number of returned notifications. Zero, like omitting this option, means the maximum
// number allowed by the service.
func NotificationsLimit(limit uint) NotificationsOption {
	return func(query url.Values) {
		query.Set("limit", strconv.FormatUint(uint64(limit), 10))
	}
}

type notificationsResponse struct {
	Notifications []Notification `json:"notifications"`
}

// Notifications returns the recent activity on the current user's account
func (c client) Notifications(ctx context.Context, options ...NotificationsOption) ([]Notification, error) {
	query := url.Values{}
	for _, option := range options {
		option(query)
	}

	var response notificationsResponse
	err := c.doRequest(ctx, http.MethodGet, "/get_notifications", query, nil, &response)
	if err != nil {
		return nil, err
	}

	return response.Notifications, nil
}
