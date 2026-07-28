package middleware

import "context"

type contextKey string

const userContextKey contextKey = "user"

type AuthenticatedUser struct {
	UserID int64
	Role   string
}

func UserFromContext(ctx context.Context) (AuthenticatedUser, bool) {
	user, ok := ctx.Value(userContextKey).(AuthenticatedUser)
	return user, ok
}
