package splitwise

import (
	"context"
	"errors"
	"io"
	"net/http"
	"reflect"
	"testing"
	"time"
)

func TestClient_Notifications(t *testing.T) {
	c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodGet {
			t.Errorf("unexpected method %s", req.Method)
		}
		if req.URL.String() != "/api/v3.0/get_notifications" {
			t.Errorf("unexpected URL %s", req.URL)
		}
		if body, _ := io.ReadAll(req.Body); len(body) != 0 {
			t.Errorf("unexpected body %s", body)
		}
		_, _ = rw.Write([]byte(`{"notifications": [
			{
				"id": 3, "type": 10, "created_at": "2020-07-28T20:46:00Z", "created_by": 2,
				"source": {"type": "Expense", "id": 865077, "url": "https://example.com"},
				"image_url": "https://example.com/0-venmo.png", "image_shape": "square",
				"content": "<strong>You</strong> paid"
			},
			{
				"id": 2, "type": 0, "created_at": "2020-07-28T20:45:00Z", "created_by": 2,
				"source": {"type": "Expense", "id": 865077, "url": null}, "image_shape": "circle"
			},
			{"id": 1, "type": 99, "created_at": "2020-07-28T20:44:00Z", "created_by": 2, "source": null}
		]}`))
	})

	got, err := c.Notifications(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	sourceURL := "https://example.com"
	want := []Notification{
		{
			ID:         3,
			Type:       NotificationTypeNews,
			CreatedAt:  time.Date(2020, 7, 28, 20, 46, 0, 0, time.UTC),
			CreatedBy:  2,
			Source:     &NotificationSource{Type: "Expense", ID: 865077, URL: &sourceURL},
			ImageURL:   "https://example.com/0-venmo.png",
			ImageShape: "square",
			Content:    "<strong>You</strong> paid",
		},
		{
			ID:         2,
			Type:       NotificationTypeExpenseAdded,
			CreatedAt:  time.Date(2020, 7, 28, 20, 45, 0, 0, time.UTC),
			CreatedBy:  2,
			Source:     &NotificationSource{Type: "Expense", ID: 865077},
			ImageShape: "circle",
		},
		{
			ID:        1,
			Type:      NotificationType(99),
			CreatedAt: time.Date(2020, 7, 28, 20, 44, 0, 0, time.UTC),
			CreatedBy: 2,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestClient_Notifications_options(t *testing.T) {
	updatedAfter := time.Date(2020, 7, 28, 22, 46, 0, 0, time.FixedZone("", 2*60*60))

	tests := []struct {
		name    string
		options []NotificationsOption
		query   string
	}{
		{"updated after in UTC", []NotificationsOption{NotificationsUpdatedAfter(updatedAfter)}, "updated_after=2020-07-28T20%3A46%3A00Z"},
		{"limit", []NotificationsOption{NotificationsLimit(5)}, "limit=5"},
		{
			"both", []NotificationsOption{NotificationsUpdatedAfter(updatedAfter), NotificationsLimit(5)},
			"limit=5&updated_after=2020-07-28T20%3A46%3A00Z",
		},
		{
			"zero values", []NotificationsOption{NotificationsUpdatedAfter(time.Time{}), NotificationsLimit(0)},
			"limit=0&updated_after=0001-01-01T00%3A00%3A00Z",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
				if req.URL.Path != "/api/v3.0/get_notifications" {
					t.Errorf("unexpected path %s", req.URL.Path)
				}
				if req.URL.RawQuery != tt.query {
					t.Errorf("got query %s, want %s", req.URL.RawQuery, tt.query)
				}
				_, _ = rw.Write([]byte(`{"notifications": []}`))
			})

			got, err := c.Notifications(context.Background(), tt.options...)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 0 {
				t.Errorf("unexpected notifications %+v", got)
			}
		})
	}
}

func TestClient_Notifications_unauthorized(t *testing.T) {
	c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
		rw.WriteHeader(http.StatusUnauthorized)
	})

	_, err := c.Notifications(context.Background())
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("unexpected error %v", err)
	}
}
