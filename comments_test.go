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

const (
	commentTestActiveJSON = `{
		"id": 79800950,
		"content": "Does this include the delivery fee?",
		"comment_type": "User",
		"relation_type": "ExpenseComment",
		"relation_id": 5123,
		"created_at": "2020-07-28T20:46:00Z",
		"deleted_at": null,
		"user": {"id": 491923, "first_name": "Jane", "last_name": "Doe", "picture": {"medium": "image_url"}}
	}`
	commentTestDeletedJSON = `{
		"id": 79800950,
		"content": "Does this include the delivery fee?",
		"comment_type": "User",
		"relation_type": "ExpenseComment",
		"relation_id": 5123,
		"created_at": "2020-07-28T20:46:00Z",
		"deleted_at": "2020-07-29T10:00:00Z",
		"user": {"id": 491923, "first_name": "Jane", "last_name": "Doe", "picture": {"medium": "image_url"}}
	}`
)

func commentTestWant(deletedAt *time.Time) Comment {
	comment := Comment{
		ID:           79800950,
		Content:      "Does this include the delivery fee?",
		CommentType:  "User",
		RelationType: "ExpenseComment",
		RelationID:   5123,
		CreatedAt:    time.Date(2020, 7, 28, 20, 46, 0, 0, time.UTC),
		DeletedAt:    deletedAt,
		User:         CommentUser{ID: 491923, FirstName: "Jane", LastName: "Doe"},
	}
	comment.User.Picture.Medium = "image_url"
	return comment
}

// commentTestHandler checks the request and answers with the given response
func commentTestHandler(t *testing.T, method, uri, body, response string) http.HandlerFunc {
	return func(rw http.ResponseWriter, req *http.Request) {
		if req.Method != method {
			t.Errorf("got method %s, want %s", req.Method, method)
		}
		if req.URL.String() != uri {
			t.Errorf("got URL %s, want %s", req.URL, uri)
		}
		got, err := io.ReadAll(req.Body)
		if err != nil {
			t.Error(err)
		}
		if string(got) != body {
			t.Errorf("got body %s, want %s", got, body)
		}
		_, _ = rw.Write([]byte(response))
	}
}

func commentTestFailure(t *testing.T, comment *Comment, err error, want map[string][]string) {
	t.Helper()

	var respErr *ResponseError
	if !errors.As(err, &respErr) {
		t.Fatalf("unexpected error %v", err)
	}
	if !reflect.DeepEqual(respErr.Errors, want) {
		t.Errorf("got errors %v, want %v", respErr.Errors, want)
	}
	if comment != nil {
		t.Errorf("unexpected comment %+v", comment)
	}
}

func TestClient_Comments(t *testing.T) {
	c := newTestClient(t, commentTestHandler(t, http.MethodGet, "/api/v3.0/get_comments?expense_id=5123", "",
		`{"comments": [`+commentTestActiveJSON+`,`+commentTestDeletedJSON+`]}`))

	got, err := c.Comments(context.Background(), 5123)
	if err != nil {
		t.Fatal(err)
	}

	deletedAt := time.Date(2020, 7, 29, 10, 0, 0, 0, time.UTC)
	want := []Comment{commentTestWant(nil), commentTestWant(&deletedAt)}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestClient_Comments_notFound(t *testing.T) {
	c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
		rw.WriteHeader(http.StatusNotFound)
	})

	_, err := c.Comments(context.Background(), 5123)
	if !errors.Is(err, ErrRecordNotFound) {
		t.Errorf("unexpected error %v", err)
	}
}

func TestClient_CreateComment(t *testing.T) {
	const (
		uri  = "/api/v3.0/create_comment"
		body = `{"expense_id":5123,"content":"Does this include the delivery fee?"}`
	)

	t.Run("success", func(t *testing.T) {
		c := newTestClient(t, commentTestHandler(t, http.MethodPost, uri, body, `{"comment": `+commentTestActiveJSON+`}`))

		got, err := c.CreateComment(context.Background(), 5123, "Does this include the delivery fee?")
		if err != nil {
			t.Fatal(err)
		}
		if want := commentTestWant(nil); !reflect.DeepEqual(*got, want) {
			t.Errorf("got %+v, want %+v", *got, want)
		}
	})

	t.Run("failure in 200 OK", func(t *testing.T) {
		c := newTestClient(t, commentTestHandler(t, http.MethodPost, uri, body,
			`{"comment": null, "errors": {"content": ["is invalid"]}}`))

		got, err := c.CreateComment(context.Background(), 5123, "Does this include the delivery fee?")
		commentTestFailure(t, got, err, map[string][]string{"content": {"is invalid"}})
	})
}

func TestClient_DeleteComment(t *testing.T) {
	const uri = "/api/v3.0/delete_comment/79800950"

	t.Run("success", func(t *testing.T) {
		c := newTestClient(t, commentTestHandler(t, http.MethodPost, uri, "", `{"comment": `+commentTestDeletedJSON+`}`))

		got, err := c.DeleteComment(context.Background(), 79800950)
		if err != nil {
			t.Fatal(err)
		}
		deletedAt := time.Date(2020, 7, 29, 10, 0, 0, 0, time.UTC)
		if want := commentTestWant(&deletedAt); !reflect.DeepEqual(*got, want) {
			t.Errorf("got %+v, want %+v", *got, want)
		}
	})

	t.Run("failure in 200 OK", func(t *testing.T) {
		c := newTestClient(t, commentTestHandler(t, http.MethodPost, uri, "",
			`{"success": false, "errors": ["cannot be deleted"]}`))

		got, err := c.DeleteComment(context.Background(), 79800950)
		commentTestFailure(t, got, err, map[string][]string{"base": {"cannot be deleted"}})
	})
}
