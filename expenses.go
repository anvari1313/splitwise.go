package splitwise

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"time"
)

// Expenses contains method to work with expense resource
type Expenses interface {
	// Expenses returns current user's expenses. The result can be filtered and paginated with the options, e.g.
	// ExpensesGroupID or ExpensesLimit. Without ExpensesLimit the API returns at most 20 expenses.
	Expenses(ctx context.Context, options ...ExpensesOption) ([]ExpenseResponse, error)

	// ExpenseByID returns info about an expense choose by id
	ExpenseByID(ctx context.Context, id uint64) (ExpenseResponse, error)

	// CreateExpenseSplitEqually creates an expense in a group and splits it equally between the group members. The
	// current user is assumed to be the payer. It returns the created expense, including its ID.
	//
	// A *ResponseError is returned if the API rejects the expense.
	CreateExpenseSplitEqually(ctx context.Context, expense ExpenseSplitEqually) ([]ExpenseResponse, error)

	// CreateExpenseByShare creates an expense that is split by the given shares. See UserShare for the ways to identify
	// the user of a share. It returns the created expense, including its ID.
	//
	// A *ResponseError is returned if the API rejects the expense.
	CreateExpenseByShare(ctx context.Context, expense Expense, usersShares []UserShare) ([]ExpenseResponse, error)

	// UpdateExpense updates the given fields of an expense and returns the result. The fields that are not given keep
	// their values.
	//
	// With nil or empty shares, the shares of the expense don't change. Otherwise the API overwrites all the existing
	// shares with the given ones, so they have to include the users whose share stays the same too.
	//
	// A *ResponseError is returned if the API rejects the update.
	UpdateExpense(ctx context.Context, id uint64, shares []UserShare, fields ...ExpenseUpdatableField) ([]ExpenseResponse, error)

	// DeleteExpense deletes an expense. It can be restored with UndeleteExpense.
	//
	// A *ResponseError is returned if the API reports a failure, e.g. when the expense is already deleted.
	DeleteExpense(ctx context.Context, id uint64) error

	// UndeleteExpense restores a deleted expense.
	//
	// A *ResponseError is returned if the API reports a failure.
	UndeleteExpense(ctx context.Context, id uint64) error
}

type ActionBy struct {
	Id                 uint32 `json:"id"`
	FirstName          string `json:"first_name"`
	LastName           string `json:"last_name"`
	Email              string `json:"email"`
	RegistrationStatus string `json:"registration_status"`
	Picture            struct {
		Small  string `json:"small"`
		Medium string `json:"medium"`
		Large  string `json:"large"`
	} `json:"picture"`
}

type Expense struct {
	Cost           string `json:"cost"`
	Description    string `json:"description"`
	Details        string `json:"details"`
	Date           string `json:"date"`
	RepeatInterval string `json:"repeat_interval"`
	CurrencyCode   string `json:"currency_code"`
	CategoryId     uint32 `json:"category_id"`
	GroupId        uint32 `json:"group_id"`
}

type ExpenseSplitEqually struct {
	Expense
	SplitEqually bool `json:"split_equally"`
}

// UserShare is the share of a user in an expense. The user is identified either by UserID, or by Email, FirstName and
// LastName. The latter are ignored if UserID is set.
type UserShare struct {
	UserID    uint64
	PaidShare string
	OwedShare string
	Email     string
	FirstName string
	LastName  string
}

type ExpenseResponse struct {
	Expense
	ID                     uint64   `json:"id"`
	FriendshipID           uint64   `json:"friendship_id"`
	ExpenseBundleID        uint64   `json:"expense_bundle_id"`
	Repeats                bool     `json:"repeats"`
	EmailReminder          bool     `json:"email_reminder"`
	EmailReminderInAdvance int8     `json:"email_reminder_in_advance"`
	NextRepeat             string   `json:"next_repeat"`
	CommentsCount          uint     `json:"comments_count"`
	Payment                bool     `json:"payment"`
	TransactionConfirmed   bool     `json:"transaction_confirmed"`
	CreatedAt              string   `json:"created_at"`
	CreatedBy              ActionBy `json:"created_by"`
	UpdatedAt              string   `json:"updated_at"`
	UpdatedBy              ActionBy `json:"updated_by"`
	DeletedAt              string   `json:"deleted_at"`
	DeletedBy              ActionBy `json:"deleted_by"`
	Repayments             []struct {
		From   uint32 `json:"from"`
		To     uint32 `json:"to"`
		Amount string `json:"amount"`
	} `json:"repayments"`
	Category struct {
		Id   uint32 `json:"id"`
		Name string `json:"Name"`
	} `json:"category"`
	Receipt struct {
		Large    string `json:"large"`
		Original string `json:"original"`
	} `json:"receipt"`
	Users []struct {
		User struct {
			Id        uint32 `json:"id"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Picture   struct {
				Medium string `json:"medium"`
			} `json:"picture"`
		} `json:"user"`
		UserId     uint32 `json:"user_id"`
		PaidShare  string `json:"paid_share"`
		OwedShare  string `json:"owed_share"`
		NetBalance string `json:"net_balance"`
	} `json:"users"`
	Comments []struct {
		Id           uint64 `json:"id"`
		Content      string `json:"content"`
		CommentType  string `json:"comment_type"`
		RelationType string `json:"relation_type"`
		RelationId   uint64 `json:"relation_id"`
		CreatedAt    string `json:"created_at"`
		DeletedAt    string `json:"deleted_at"`
		User         struct {
			Id        uint64 `json:"id"`
			FirstName string `json:"first_name"`
			LastName  string `json:"last_name"`
			Picture   struct {
				Medium string `json:"medium"`
			} `json:"picture"`
		} `json:"user"`
	} `json:"comments"`
}

type expensesResponse struct {
	Expenses []ExpenseResponse `json:"expenses"`
}

// expenseWriteResponse is the response of the endpoints that create or update an expense
type expenseWriteResponse struct {
	responseStatus
	Expenses []ExpenseResponse `json:"expenses"`
}

func (c client) CreateExpenseSplitEqually(ctx context.Context, expense ExpenseSplitEqually) ([]ExpenseResponse, error) {
	return c.expenseWrite(ctx, "/create_expense", expense)
}

func (c client) CreateExpenseByShare(ctx context.Context, expense Expense, usersShares []UserShare) ([]ExpenseResponse, error) {
	// Prepare to merge expense and the user shares on the same struct
	unmerged := []interface{}{expense}
	for i, share := range usersShares {
		unmerged = append(unmerged, generateUserStruct(share, i))
	}

	// Merge the structs into a expense + each user shares
	expenseByShares, err := MergeStructs(unmerged...)
	if err != nil {
		return nil, err
	}

	return c.expenseWrite(ctx, "/create_expense", expenseByShares)
}

func (c client) expenseWrite(ctx context.Context, path string, body interface{}) ([]ExpenseResponse, error) {
	var response expenseWriteResponse
	err := c.doRequest(ctx, http.MethodPost, path, nil, body, &response)
	if err != nil {
		return nil, err
	}

	if err := response.err(); err != nil {
		return nil, err
	}

	return response.Expenses, nil
}

// ExpensesOption is a query parameter of the Expenses method
type ExpensesOption func(query url.Values)

// ExpensesGroupID only returns the expenses of the given group. The API ignores ExpensesFriendID if it is also given.
func ExpensesGroupID(id uint64) ExpensesOption {
	return expenseQueryOption("group_id", strconv.FormatUint(id, 10))
}

// ExpensesFriendID only returns the expenses between the current user and the given one
func ExpensesFriendID(id uint64) ExpensesOption {
	return expenseQueryOption("friend_id", strconv.FormatUint(id, 10))
}

// ExpensesDatedAfter only returns the expenses dated after the given time, which is sent with a precision of seconds
func ExpensesDatedAfter(t time.Time) ExpensesOption {
	return expenseQueryOption("dated_after", expenseFormatTime(t))
}

// ExpensesDatedBefore only returns the expenses dated before the given time, which is sent with a precision of seconds
func ExpensesDatedBefore(t time.Time) ExpensesOption {
	return expenseQueryOption("dated_before", expenseFormatTime(t))
}

// ExpensesUpdatedAfter only returns the expenses updated after the given time, which is sent with a precision of seconds
func ExpensesUpdatedAfter(t time.Time) ExpensesOption {
	return expenseQueryOption("updated_after", expenseFormatTime(t))
}

// ExpensesUpdatedBefore only returns the expenses updated before the given time, which is sent with a precision of
// seconds
func ExpensesUpdatedBefore(t time.Time) ExpensesOption {
	return expenseQueryOption("updated_before", expenseFormatTime(t))
}

// ExpensesLimit sets the maximum number of returned expenses. The API uses 20 by default.
func ExpensesLimit(limit int) ExpensesOption {
	return expenseQueryOption("limit", strconv.Itoa(limit))
}

// ExpensesOffset sets the number of expenses to skip. The API uses 0 by default.
func ExpensesOffset(offset int) ExpensesOption {
	return expenseQueryOption("offset", strconv.Itoa(offset))
}

func expenseQueryOption(key, value string) ExpensesOption {
	return func(query url.Values) {
		query.Set(key, value)
	}
}

func expenseFormatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func (c client) Expenses(ctx context.Context, options ...ExpensesOption) ([]ExpenseResponse, error) {
	query := url.Values{}
	for _, option := range options {
		option(query)
	}

	var response expensesResponse
	err := c.doRequest(ctx, http.MethodGet, "/get_expenses", query, nil, &response)
	if err != nil {
		return nil, err
	}

	return response.Expenses, nil
}

type expenseByIDResponse struct {
	Expense ExpenseResponse `json:"expense"`
}

func (c client) ExpenseByID(ctx context.Context, id uint64) (ExpenseResponse, error) {
	var response expenseByIDResponse
	err := c.doRequest(ctx, http.MethodGet, "/get_expense/"+strconv.FormatUint(id, 10), nil, nil, &response)
	if err != nil {
		return ExpenseResponse{}, err
	}

	return response.Expense, nil
}

func (c client) UpdateExpense(ctx context.Context, id uint64, shares []UserShare, fields ...ExpenseUpdatableField) ([]ExpenseResponse, error) {
	body := map[string]interface{}{}
	for _, field := range fields {
		body[field.Key()] = field.Value()
	}
	for i, share := range shares {
		for _, field := range expenseShareFields(share, i) {
			body[field.key] = field.value
		}
	}

	return c.expenseWrite(ctx, "/update_expense/"+strconv.FormatUint(id, 10), body)
}

func (c client) DeleteExpense(ctx context.Context, id uint64) error {
	return c.expenseChangeDeleted(ctx, "/delete_expense/", id)
}

func (c client) UndeleteExpense(ctx context.Context, id uint64) error {
	return c.expenseChangeDeleted(ctx, "/undelete_expense/", id)
}

func (c client) expenseChangeDeleted(ctx context.Context, path string, id uint64) error {
	var response responseStatus
	err := c.doRequest(ctx, http.MethodPost, path+strconv.FormatUint(id, 10), nil, nil, &response)
	if err != nil {
		return err
	}

	return response.err()
}

// ExpenseUpdatableField is a field of an expense that can be changed by the UpdateExpense method
type ExpenseUpdatableField interface {
	Key() string
	Value() interface{}
}

type expenseUpdatableField struct {
	key   string
	value interface{}
}

func (e expenseUpdatableField) Key() string {
	return e.key
}

func (e expenseUpdatableField) Value() interface{} {
	return e.value
}

// ExpenseCostField changes the cost, a decimal value with up to 2 decimal places
func ExpenseCostField(value string) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "cost",
		value: value,
	}
}

// ExpenseDescriptionField changes the short description
func ExpenseDescriptionField(value string) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "description",
		value: value,
	}
}

// ExpenseDetailsField changes the details, also known as notes
func ExpenseDetailsField(value string) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "details",
		value: value,
	}
}

// ExpenseDateField changes the date and time the expense took place, e.g. "2012-05-02T13:00:00Z"
func ExpenseDateField(value string) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "date",
		value: value,
	}
}

// ExpenseRepeatIntervalField changes the repeat interval: never, weekly, fortnightly, monthly or yearly
func ExpenseRepeatIntervalField(value string) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "repeat_interval",
		value: value,
	}
}

// ExpenseCurrencyCodeField changes the currency to one of the codes returned by the Currencies method
func ExpenseCurrencyCodeField(value string) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "currency_code",
		value: value,
	}
}

// ExpenseCategoryIDField changes the category to one of those returned by the Categories method
func ExpenseCategoryIDField(value uint64) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "category_id",
		value: value,
	}
}

// ExpenseGroupIDField moves the expense to the given group, or outside of any group if the value is 0
func ExpenseGroupIDField(value uint64) ExpenseUpdatableField {
	return &expenseUpdatableField{
		key:   "group_id",
		value: value,
	}
}

// expenseShareFields returns the request parameters of the share with the given index
func expenseShareFields(share UserShare, index int) []expenseUpdatableField {
	prefix := fmt.Sprintf("users__%d__", index)

	var fields []expenseUpdatableField
	if share.UserID != 0 {
		fields = append(fields, expenseUpdatableField{key: prefix + "user_id", value: share.UserID})
	} else {
		fields = append(fields,
			expenseUpdatableField{key: prefix + "email", value: share.Email},
			expenseUpdatableField{key: prefix + "first_name", value: share.FirstName},
			expenseUpdatableField{key: prefix + "last_name", value: share.LastName},
		)
	}

	return append(fields,
		expenseUpdatableField{key: prefix + "paid_share", value: share.PaidShare},
		expenseUpdatableField{key: prefix + "owed_share", value: share.OwedShare},
	)
}

// generateUserStruct returns a struct with the request parameters of a share, to be merged with the expense
func generateUserStruct(userData UserShare, index int) interface{} {
	fields := expenseShareFields(userData, index)

	structFields := make([]reflect.StructField, 0, len(fields))
	for i, field := range fields {
		structFields = append(structFields, reflect.StructField{
			Name: fmt.Sprintf("Share%dField%d", index, i),
			Type: reflect.TypeOf(field.value),
			Tag:  reflect.StructTag(fmt.Sprintf("json:%q", field.key)),
		})
	}

	value := reflect.New(reflect.StructOf(structFields)).Elem()
	for i, field := range fields {
		value.Field(i).Set(reflect.ValueOf(field.value))
	}

	return value.Addr().Interface()
}
