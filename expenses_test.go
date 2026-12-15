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
	"time"
)

func TestClient_CreateExpenseSplitEqually(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		expectedReqBody := []ExpenseSplitEqually{
			{
				Expense: Expense{
					Cost:           "25",
					Description:    "Grocery run",
					Details:        "string",
					Date:           "2012-05-02T13:00:00Z",
					RepeatInterval: "never",
					CurrencyCode:   "USD",
					CategoryId:     15,
					GroupId:        0,
				},
				SplitEqually: true,
			},
		}
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/create_expense" {
				t.Error("invalid URL request")
			}

			reqBody, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fail()
			}

			a, err := json.Marshal(expectedReqBody[0])
			if err != nil {
				t.Fail()
			}

			if string(reqBody) != string(a) {
				t.FailNow()
			}
			t.Log("ok equality")

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"expenses": [
				  {
					"cost": "25.0",
					"description": "Brunch",
					"details": "string",
					"date": "2012-05-02T13:00:00Z",
					"repeat_interval": "never",
					"currency_code": "USD",
					"category_id": 15,
					"id": 51023,
					"group_id": 391,
					"friendship_id": 4818,
					"expense_bundle_id": 491030,
					"repeats": true,
					"email_reminder": true,
					"email_reminder_in_advance": null,
					"next_repeat": "string",
					"comments_count": 0,
					"payment": true,
					"transaction_confirmed": true,
					"repayments": [
					  {
						"from": 6788709,
						"to": 270896089,
						"amount": "25.0"
					  }
					],
					"created_at": "2012-07-27T06:17:09Z",
					"created_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"updated_at": "2012-12-23T05:47:02Z",
					"updated_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"deleted_at": "2012-12-23T05:47:02Z",
					"deleted_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"category": {
					  "id": 5,
					  "name": "Electricity"
					},
					"receipt": {
					  "large": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/large_95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png",
					  "original": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png"
					},
					"users": [
					  {
						"user": {
						  "id": 491923,
						  "first_name": "Jane",
						  "last_name": "Doe",
						  "picture": {
							"medium": "image_url"
						  }
						},
						"user_id": 491923,
						"paid_share": "8.99",
						"owed_share": "4.5",
						"net_balance": "4.49"
					  }
					],
					"comments": [
					  {
						"id": 79800950,
						"content": "John D. updated this transaction: - The cost changed from $6.99 to $8.99",
						"comment_type": "System",
						"relation_type": "ExpenseComment",
						"relation_id": 855870953,
						"created_at": "2019-08-24T14:15:22Z",
						"deleted_at": "2019-08-24T14:15:22Z",
						"user": null
					  }
					]
				  }
				],
				"errors": {}
			  }`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		expenses, err := c.CreateExpenseSplitEqually(context.Background(), expectedReqBody[0])

		if err != nil {
			t.Fatal(err)
		}
		if len(expenses) != 1 || expenses[0].ID != 51023 || expenses[0].Cost != "25.0" {
			t.Errorf("unexpected expenses %+v", expenses)
		}
	})
}

func TestClient_CreateExpenseByShare(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		type ExpenseByShare struct {
			Expense
			UserID0    uint64 `json:"users__0__user_id"`
			PaidShare0 string `json:"users__0__paid_share"`
			OwedShare0 string `json:"users__0__owed_share"`
			UserID1    uint64 `json:"users__1__user_id"`
			PaidShare1 string `json:"users__1__paid_share"`
			OwedShare1 string `json:"users__1__owed_share"`
		}

		expense := Expense{
			Cost:           "25",
			Description:    "Grocery run",
			Details:        "string",
			Date:           "2012-05-02T13:00:00Z",
			RepeatInterval: "never",
			CurrencyCode:   "USD",
			CategoryId:     15,
			GroupId:        0,
		}

		user1 := UserShare{
			UserID:    54123,
			PaidShare: "25",
			OwedShare: "15",
		}

		user2 := UserShare{
			UserID:    34262,
			PaidShare: "0",
			OwedShare: "10",
		}

		userShares := []UserShare{
			user1,
			user2,
		}

		expectedReqBody := []ExpenseByShare{
			{
				Expense:    expense,
				UserID0:    user1.UserID,
				PaidShare0: user1.PaidShare,
				OwedShare0: user1.OwedShare,
				UserID1:    user2.UserID,
				PaidShare1: user2.PaidShare,
				OwedShare1: user2.OwedShare,
			},
		}
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/create_expense" {
				t.Error("invalid URL request")
			}

			reqBody, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fail()
			}
			t.Log(string(reqBody))
			a, err := json.Marshal(expectedReqBody[0])
			if err != nil {
				t.Fail()
			}

			if string(reqBody) != string(a) {
				t.FailNow()
			}
			t.Log("ok equality")

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"expenses": [
				  {
					"cost": "25.0",
					"description": "Brunch",
					"details": "string",
					"date": "2012-05-02T13:00:00Z",
					"repeat_interval": "never",
					"currency_code": "USD",
					"category_id": 15,
					"id": 51023,
					"group_id": 391,
					"friendship_id": 4818,
					"expense_bundle_id": 491030,
					"repeats": true,
					"email_reminder": true,
					"email_reminder_in_advance": null,
					"next_repeat": "string",
					"comments_count": 0,
					"payment": true,
					"transaction_confirmed": true,
					"repayments": [
					  {
						"from": 6788709,
						"to": 270896089,
						"amount": "25.0"
					  }
					],
					"created_at": "2012-07-27T06:17:09Z",
					"created_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"updated_at": "2012-12-23T05:47:02Z",
					"updated_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"deleted_at": "2012-12-23T05:47:02Z",
					"deleted_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"category": {
					  "id": 5,
					  "name": "Electricity"
					},
					"receipt": {
					  "large": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/large_95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png",
					  "original": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png"
					},
					"users": [
					  {
						"user": {
						  "id": 491923,
						  "first_name": "Jane",
						  "last_name": "Doe",
						  "picture": {
							"medium": "image_url"
						  }
						},
						"user_id": 491923,
						"paid_share": "8.99",
						"owed_share": "4.5",
						"net_balance": "4.49"
					  }
					],
					"comments": [
					  {
						"id": 79800950,
						"content": "John D. updated this transaction: - The cost changed from $6.99 to $8.99",
						"comment_type": "System",
						"relation_type": "ExpenseComment",
						"relation_id": 855870953,
						"created_at": "2019-08-24T14:15:22Z",
						"deleted_at": "2019-08-24T14:15:22Z",
						"user": null
					  }
					]
				  }
				],
				"errors": {}
			  }`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		expenses, err := c.CreateExpenseByShare(context.Background(), expense, userShares)

		if err != nil {
			t.Fatal(err)
		}
		if len(expenses) != 1 || expenses[0].ID != 51023 || expenses[0].Cost != "25.0" {
			t.Errorf("unexpected expenses %+v", expenses)
		}
	})
}

func TestClient_GetExpenseCurrentUser(t *testing.T) {
	t.Run("success", func(t *testing.T) {

		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/get_expenses" {
				t.Error("invalid URL request")
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"expenses": [
				  {
					"cost": "25.0",
					"description": "Brunch",
					"details": "string",
					"date": "2012-05-02T13:00:00Z",
					"repeat_interval": "never",
					"currency_code": "USD",
					"category_id": 15,
					"id": 51023,
					"group_id": 391,
					"friendship_id": 4818,
					"expense_bundle_id": 491030,
					"repeats": true,
					"email_reminder": true,
					"email_reminder_in_advance": null,
					"next_repeat": "string",
					"comments_count": 0,
					"payment": true,
					"transaction_confirmed": true,
					"repayments": [
					  {
						"from": 6788709,
						"to": 270896089,
						"amount": "25.0"
					  }
					],
					"created_at": "2012-07-27T06:17:09Z",
					"created_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"updated_at": "2012-12-23T05:47:02Z",
					"updated_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"deleted_at": "2012-12-23T05:47:02Z",
					"deleted_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"category": {
					  "id": 5,
					  "name": "Electricity"
					},
					"receipt": {
					  "large": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/large_95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png",
					  "original": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png"
					},
					"users": [
					  {
						"user": {
						  "id": 491923,
						  "first_name": "Jane",
						  "last_name": "Doe",
						  "picture": {
							"medium": "image_url"
						  }
						},
						"user_id": 491923,
						"paid_share": "8.99",
						"owed_share": "4.5",
						"net_balance": "4.49"
					  }
					],
					"comments": [
					  {
						"id": 79800950,
						"content": "John D. updated this transaction: - The cost changed from $6.99 to $8.99",
						"comment_type": "System",
						"relation_type": "ExpenseComment",
						"relation_id": 855870953,
						"created_at": "2019-08-24T14:15:22Z",
						"deleted_at": "2019-08-24T14:15:22Z",
						"user": null
					  }
					]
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

		_, err := c.Expenses(context.Background())

		if err != nil {
			t.Fatal(err)
		}
	})
}

func TestClient_GetExpenseByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		// Start a local HTTP server
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
			if req.URL.String() != "/api/v3.0/get_expense/10" {
				t.Error("invalid URL request")
			}

			rw.WriteHeader(http.StatusOK)
			_, _ = rw.Write([]byte(`{
				"expense": {
					"cost": "25.0",
					"description": "Brunch",
					"details": "string",
					"date": "2012-05-02T13:00:00Z",
					"repeat_interval": "never",
					"currency_code": "USD",
					"category_id": 15,
					"id": 51023,
					"group_id": 391,
					"friendship_id": 4818,
					"expense_bundle_id": 491030,
					"repeats": true,
					"email_reminder": true,
					"email_reminder_in_advance": null,
					"next_repeat": "string",
					"comments_count": 0,
					"payment": true,
					"transaction_confirmed": true,
					"repayments": [
					  {
						"from": 6788709,
						"to": 270896089,
						"amount": "25.0"
					  }
					],
					"created_at": "2012-07-27T06:17:09Z",
					"created_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"updated_at": "2012-12-23T05:47:02Z",
					"updated_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"deleted_at": "2012-12-23T05:47:02Z",
					"deleted_by": {
					  "id": 0,
					  "first_name": "Ada",
					  "last_name": "Lovelace",
					  "email": "ada@example.com",
					  "registration_status": "confirmed",
					  "picture": {
						"small": "string",
						"medium": "string",
						"large": "string"
					  }
					},
					"category": {
					  "id": 5,
					  "name": "Electricity"
					},
					"receipt": {
					  "large": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/large_95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png",
					  "original": "https://splitwise.s3.amazonaws.com/uploads/expense/receipt/3678899/95f8ecd1-536b-44ce-ad9b-0a9498bb7cf0.png"
					},
					"users": [
					  {
						"user": {
						  "id": 491923,
						  "first_name": "Jane",
						  "last_name": "Doe",
						  "picture": {
							"medium": "image_url"
						  }
						},
						"user_id": 491923,
						"paid_share": "8.99",
						"owed_share": "4.5",
						"net_balance": "4.49"
					  }
					],
					"comments": [
					  {
						"id": 79800950,
						"content": "John D. updated this transaction: - The cost changed from $6.99 to $8.99",
						"comment_type": "System",
						"relation_type": "ExpenseComment",
						"relation_id": 855870953,
						"created_at": "2019-08-24T14:15:22Z",
						"deleted_at": "2019-08-24T14:15:22Z",
						"user": null
					  }
					]
				  }
			  }`))
		}))
		defer server.Close()

		c := &client{
			AuthProvider: NewAPIKeyAuth("api-key"),
			baseURL:      server.URL,
			client:       http.DefaultClient,
		}

		_, err := c.ExpenseByID(context.Background(), 10)

		if err != nil {
			t.Fatal(err)
		}
	})
}

// expenseTestHandler checks the request and answers it with 200 OK and the given response. An empty body means that the
// request must not have one.
func expenseTestHandler(t *testing.T, method, uri, body, response string) http.HandlerFunc {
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

func expenseCheckResponseError(t *testing.T, err error, want map[string][]string) {
	t.Helper()

	var respErr *ResponseError
	if !errors.As(err, &respErr) {
		t.Fatalf("unexpected error %v", err)
	}
	if !reflect.DeepEqual(respErr.Errors, want) {
		t.Errorf("got errors %v, want %v", respErr.Errors, want)
	}
}

func TestClient_Expenses_options(t *testing.T) {
	// 01:30 in UTC+3:30 is on the previous day in UTC
	date := time.Date(2024, 2, 1, 1, 30, 5, 999, time.FixedZone("", 3*3600+1800))

	tests := []struct {
		name    string
		options []ExpensesOption
		query   string
	}{
		{name: "none"},
		{name: "group ID", options: []ExpensesOption{ExpensesGroupID(5)}, query: "?group_id=5"},
		{name: "friend ID", options: []ExpensesOption{ExpensesFriendID(6)}, query: "?friend_id=6"},
		{name: "dated after", options: []ExpensesOption{ExpensesDatedAfter(date)}, query: "?dated_after=2024-01-31T22%3A00%3A05Z"},
		{name: "dated before", options: []ExpensesOption{ExpensesDatedBefore(date)}, query: "?dated_before=2024-01-31T22%3A00%3A05Z"},
		{name: "updated after", options: []ExpensesOption{ExpensesUpdatedAfter(date)}, query: "?updated_after=2024-01-31T22%3A00%3A05Z"},
		{name: "updated before", options: []ExpensesOption{ExpensesUpdatedBefore(date)}, query: "?updated_before=2024-01-31T22%3A00%3A05Z"},
		{name: "limit", options: []ExpensesOption{ExpensesLimit(50)}, query: "?limit=50"},
		{name: "offset", options: []ExpensesOption{ExpensesOffset(100)}, query: "?offset=100"},
		{
			name:    "zero values",
			options: []ExpensesOption{ExpensesGroupID(0), ExpensesFriendID(0), ExpensesLimit(0), ExpensesOffset(0)},
			query:   "?friend_id=0&group_id=0&limit=0&offset=0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, expenseTestHandler(t, http.MethodGet, "/api/v3.0/get_expenses"+tt.query, "",
				`{"expenses": [{"id": 1, "cost": "25.0"}, {"id": 2}]}`))

			expenses, err := c.Expenses(context.Background(), tt.options...)
			if err != nil {
				t.Fatal(err)
			}
			if len(expenses) != 2 || expenses[0].ID != 1 || expenses[0].Cost != "25.0" || expenses[1].ID != 2 {
				t.Errorf("unexpected expenses %+v", expenses)
			}
		})
	}
}

func TestClient_Expenses_commentUser(t *testing.T) {
	const expense = `{"id": 51023, "comments": [{
		"id": 79800950,
		"content": "Thanks",
		"comment_type": "User",
		"relation_type": "ExpenseComment",
		"relation_id": 855870953,
		"created_at": "2019-08-24T14:15:22Z",
		"deleted_at": null,
		"user": {"id": 491923, "first_name": "Jane", "last_name": "Doe", "picture": {"medium": "image_url"}}
	}]}`

	check := func(t *testing.T, expense ExpenseResponse) {
		t.Helper()

		if len(expense.Comments) != 1 {
			t.Fatalf("unexpected comments %+v", expense.Comments)
		}
		comment := expense.Comments[0]
		if comment.Id != 79800950 || comment.Content != "Thanks" {
			t.Errorf("unexpected comment %+v", comment)
		}
		user := comment.User
		if user.Id != 491923 || user.FirstName != "Jane" || user.LastName != "Doe" || user.Picture.Medium != "image_url" {
			t.Errorf("unexpected user %+v", user)
		}
	}

	t.Run("Expenses", func(t *testing.T) {
		c := newTestClient(t, expenseTestHandler(t, http.MethodGet, "/api/v3.0/get_expenses", "", `{"expenses": [`+expense+`]}`))

		expenses, err := c.Expenses(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		if len(expenses) != 1 {
			t.Fatalf("unexpected expenses %+v", expenses)
		}
		check(t, expenses[0])
	})

	t.Run("ExpenseByID", func(t *testing.T) {
		c := newTestClient(t, expenseTestHandler(t, http.MethodGet, "/api/v3.0/get_expense/51023", "", `{"expense": `+expense+`}`))

		got, err := c.ExpenseByID(context.Background(), 51023)
		if err != nil {
			t.Fatal(err)
		}
		check(t, got)
	})
}

func TestClient_CreateExpense_responseError(t *testing.T) {
	const response = `{"expenses": [], "errors": {"base": ["Invalid cost"]}}`
	want := map[string][]string{"base": {"Invalid cost"}}

	t.Run("split equally", func(t *testing.T) {
		c := newTestClient(t, expenseTestHandler(t, http.MethodPost, "/api/v3.0/create_expense",
			`{"cost":"x","description":"","details":"","date":"","repeat_interval":"","currency_code":"","category_id":0,"group_id":7,"split_equally":true}`,
			response))

		_, err := c.CreateExpenseSplitEqually(context.Background(), ExpenseSplitEqually{
			Expense:      Expense{Cost: "x", GroupId: 7},
			SplitEqually: true,
		})
		expenseCheckResponseError(t, err, want)
	})

	t.Run("by share", func(t *testing.T) {
		c := newTestClient(t, expenseTestHandler(t, http.MethodPost, "/api/v3.0/create_expense",
			`{"cost":"x","description":"","details":"","date":"","repeat_interval":"","currency_code":"","category_id":0,"group_id":7,`+
				`"users__0__user_id":1,"users__0__paid_share":"x","users__0__owed_share":"x"}`,
			response))

		_, err := c.CreateExpenseByShare(context.Background(), Expense{Cost: "x", GroupId: 7},
			[]UserShare{{UserID: 1, PaidShare: "x", OwedShare: "x"}})
		expenseCheckResponseError(t, err, want)
	})
}

func TestClient_CreateExpense_nullFields(t *testing.T) {
	// All the fields that can be null according to the API specification
	const response = `{"expenses": [{
		"id": 51023,
		"cost": "25.0",
		"details": null,
		"group_id": null,
		"friendship_id": null,
		"expense_bundle_id": null,
		"email_reminder_in_advance": null,
		"next_repeat": null,
		"created_by": null,
		"updated_by": null,
		"deleted_at": null,
		"deleted_by": null,
		"receipt": {"large": null, "original": null},
		"comments": [{"id": 1, "deleted_at": null}]
	}], "errors": {}}`

	calls := map[string]func(c *client) ([]ExpenseResponse, error){
		"split equally": func(c *client) ([]ExpenseResponse, error) {
			return c.CreateExpenseSplitEqually(context.Background(), ExpenseSplitEqually{SplitEqually: true})
		},
		"by share": func(c *client) ([]ExpenseResponse, error) {
			return c.CreateExpenseByShare(context.Background(), Expense{}, []UserShare{{UserID: 1}})
		},
	}

	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			c := newTestClient(t, func(rw http.ResponseWriter, _ *http.Request) {
				_, _ = rw.Write([]byte(response))
			})

			expenses, err := call(c)
			if err != nil {
				t.Fatal(err)
			}
			if len(expenses) != 1 || expenses[0].ID != 51023 || expenses[0].GroupId != 0 || expenses[0].DeletedAt != "" {
				t.Errorf("unexpected expenses %+v", expenses)
			}
		})
	}
}

func TestClient_CreateExpenseByShare_email(t *testing.T) {
	c := newTestClient(t, expenseTestHandler(t, http.MethodPost, "/api/v3.0/create_expense",
		`{"cost":"25","description":"Grocery run","details":"","date":"","repeat_interval":"","currency_code":"","category_id":0,"group_id":0,`+
			`"users__0__user_id":54123,"users__0__paid_share":"25","users__0__owed_share":"13.55",`+
			`"users__1__email":"neuyewxyz@example.com","users__1__first_name":"Neu","users__1__last_name":"Yewzer",`+
			`"users__1__paid_share":"0","users__1__owed_share":"11.45"}`,
		`{"expenses": [{"id": 51023, "cost": "25.0", "description": "Grocery run"}], "errors": {}}`))

	expenses, err := c.CreateExpenseByShare(context.Background(), Expense{Cost: "25", Description: "Grocery run"}, []UserShare{
		// The user ID takes precedence
		{UserID: 54123, PaidShare: "25", OwedShare: "13.55", Email: "ignored@example.com"},
		{Email: "neuyewxyz@example.com", FirstName: "Neu", LastName: "Yewzer", PaidShare: "0", OwedShare: "11.45"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []ExpenseResponse{{ID: 51023, Expense: Expense{Cost: "25.0", Description: "Grocery run"}}}
	if !reflect.DeepEqual(expenses, want) {
		t.Errorf("got %+v, want %+v", expenses, want)
	}
}

func TestClient_UpdateExpense(t *testing.T) {
	shares := []UserShare{
		{UserID: 1, PaidShare: "10", OwedShare: "4"},
		{Email: "neu@example.com", FirstName: "Neu", LastName: "Yewzer", PaidShare: "0", OwedShare: "6"},
	}

	tests := []struct {
		name   string
		shares []UserShare
		fields []ExpenseUpdatableField
		body   string
	}{
		{name: "nothing", body: `{}`},
		{
			name: "all fields",
			fields: []ExpenseUpdatableField{
				ExpenseCostField("10"),
				ExpenseDescriptionField("Brunch"),
				ExpenseDetailsField("Notes"),
				ExpenseDateField("2012-05-02T13:00:00Z"),
				ExpenseRepeatIntervalField("weekly"),
				ExpenseCurrencyCodeField("USD"),
				ExpenseCategoryIDField(15),
				ExpenseGroupIDField(391),
			},
			body: `{"category_id":15,"cost":"10","currency_code":"USD","date":"2012-05-02T13:00:00Z","description":"Brunch",` +
				`"details":"Notes","group_id":391,"repeat_interval":"weekly"}`,
		},
		{
			name:   "zero values and empty shares",
			shares: []UserShare{},
			fields: []ExpenseUpdatableField{ExpenseDetailsField(""), ExpenseGroupIDField(0)},
			body:   `{"details":"","group_id":0}`,
		},
		{
			name:   "shares",
			shares: shares,
			fields: []ExpenseUpdatableField{ExpenseCostField("10")},
			body: `{"cost":"10","users__0__owed_share":"4","users__0__paid_share":"10","users__0__user_id":1,` +
				`"users__1__email":"neu@example.com","users__1__first_name":"Neu","users__1__last_name":"Yewzer",` +
				`"users__1__owed_share":"6","users__1__paid_share":"0"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, expenseTestHandler(t, http.MethodPost, "/api/v3.0/update_expense/51023", tt.body,
				`{"expenses": [{"id": 51023, "cost": "10.0"}], "errors": {}}`))

			expenses, err := c.UpdateExpense(context.Background(), 51023, tt.shares, tt.fields...)
			if err != nil {
				t.Fatal(err)
			}
			if len(expenses) != 1 || expenses[0].ID != 51023 || expenses[0].Cost != "10.0" {
				t.Errorf("unexpected expenses %+v", expenses)
			}
		})
	}

	t.Run("failure", func(t *testing.T) {
		c := newTestClient(t, expenseTestHandler(t, http.MethodPost, "/api/v3.0/update_expense/51023", `{"cost":"x"}`,
			`{"expenses": [], "errors": {"cost": ["is invalid"]}}`))

		_, err := c.UpdateExpense(context.Background(), 51023, nil, ExpenseCostField("x"))
		expenseCheckResponseError(t, err, map[string][]string{"cost": {"is invalid"}})
	})
}

func TestClient_DeleteAndUndeleteExpense(t *testing.T) {
	tests := []struct {
		name, uri string
		call      func(c *client) error
	}{
		{
			name: "DeleteExpense",
			uri:  "/api/v3.0/delete_expense/51023",
			call: func(c *client) error { return c.DeleteExpense(context.Background(), 51023) },
		},
		{
			name: "UndeleteExpense",
			uri:  "/api/v3.0/undelete_expense/51023",
			call: func(c *client) error { return c.UndeleteExpense(context.Background(), 51023) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newTestClient(t, expenseTestHandler(t, http.MethodPost, tt.uri, "", `{"success": true}`))
			if err := tt.call(c); err != nil {
				t.Fatal(err)
			}
		})

		t.Run(tt.name+" failure", func(t *testing.T) {
			c := newTestClient(t, expenseTestHandler(t, http.MethodPost, tt.uri, "",
				`{"success": false, "errors": {"expense": ["does not exist, or has already been deleted"]}}`))
			expenseCheckResponseError(t, tt.call(c), map[string][]string{"expense": {"does not exist, or has already been deleted"}})
		})

		t.Run(tt.name+" failure without reason", func(t *testing.T) {
			c := newTestClient(t, expenseTestHandler(t, http.MethodPost, tt.uri, "", `{"success": false}`))

			var respErr *ResponseError
			if err := tt.call(c); !errors.As(err, &respErr) {
				t.Fatalf("unexpected error %v", err)
			}
		})
	}
}

func TestClient_ExpenseByID_largeCommentIDs(t *testing.T) {
	c := newTestClient(t, func(rw http.ResponseWriter, req *http.Request) {
		_, _ = rw.Write([]byte(`{"expense": {"id": 5000000000, "comments": [
			{"id": 5000000001, "relation_id": 5000000000, "user": {"id": 5000000002}}
		]}}`))
	})

	expense, err := c.ExpenseByID(context.Background(), 5000000000)
	if err != nil {
		t.Fatal(err)
	}

	comment := expense.Comments[0]
	if comment.Id != 5000000001 || comment.RelationId != 5000000000 || comment.User.Id != 5000000002 {
		t.Errorf("unexpected comment %+v", comment)
	}
}
