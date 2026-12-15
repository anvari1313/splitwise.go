# Splitwise Golang SDK

![Test](https://github.com/anvari1313/splitwise.go/actions/workflows/test.yml/badge.svg)

A community driven Golang SDK for [Splitwise](https://splitwise.com) 3rd-party APIs.

## How to use it?

1. You should get the package via ```go get``` command:

~~~
go get -u github.com/anvari1313/splitwise.go
~~~

2. Register your application [here](https://secure.splitwise.com/apps) and obtain an API key for your app. 

3. Put your API key in your code:
~~~go
package main

import (
  "context"
  "fmt"

  "github.com/anvari1313/splitwise.go"
)

func main() {
  auth := splitwise.NewAPIKeyAuth("PUT_YOUR_API_KEY_HERE")
  client := splitwise.NewClient(auth)
	
  currentUser, err := client.CurrentUser(context.Background())
  if err != nil {
	  panic(err)
  }
  
  fmt.Println(currentUser)
}
~~~

## Supported methods

All the endpoints of the [Splitwise API v3.0](https://dev.splitwise.com) are supported:

| Resource | Methods |
|---|---|
| Users | `CurrentUser`, `UserByID`, `UpdateUser` |
| Groups | `Groups`, `GroupByID`, `CreateGroup`, `DeleteGroup`, `UndeleteGroup`, `AddUserToGroup`, `AddNewUserToGroup`, `RemoveUserFromGroup` |
| Friends | `Friends`, `FriendByID`, `CreateFriend`, `CreateFriends`, `DeleteFriend` |
| Expenses | `Expenses`, `ExpenseByID`, `CreateExpenseSplitEqually`, `CreateExpenseByShare`, `UpdateExpense`, `DeleteExpense`, `UndeleteExpense` |
| Comments | `Comments`, `CreateComment`, `DeleteComment` |
| Notifications | `Notifications` |
| Other | `Currencies`, `Categories` |

### Filtering and pagination

`Expenses` returns at most 20 expenses by default. Use the options to filter them or to get more:

~~~go
expenses, err := client.Expenses(
  ctx,
  splitwise.ExpensesGroupID(1234),
  splitwise.ExpensesLimit(50),
  splitwise.ExpensesOffset(100),
)
~~~

## Error handling

Common HTTP errors are returned as `ErrInvalidToken`, `ErrPermissionDenied`, `ErrRecordNotFound` and
`ErrSplitwiseServer`. If Splitwise explains why it rejected an operation, the error is a `*ResponseError` with its messages:

~~~go
err := client.DeleteExpense(ctx, id)

var respErr *splitwise.ResponseError
switch {
case errors.Is(err, splitwise.ErrInvalidToken):
  // the API key is not valid
case errors.As(err, &respErr):
  fmt.Println(respErr.Errors) // messages by field name
}
~~~
