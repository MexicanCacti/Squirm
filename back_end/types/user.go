package types

// User metadata

type User struct {
	ID         int64    `json:"id"`
	Username   string   `json:"username"`
	CreatedAt  Datetime `json:"created_at"`
	CognitoSub string   `json:"cognito"`
}
