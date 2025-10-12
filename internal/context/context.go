package context

import (
	"context"

	"verktygsdata.se/services"
)

type privateKey string

const (
	userKey privateKey = "user"
)

func WithUser(ctx context.Context, user *models.User) context.Context {
	return context.WithValue(ctx, userKey, user)
}

func User(ctx context.Context) *models.User {
	if temp := ctx.Value(userKey); temp != nil {
		// type assertion to make sure temp is of type *models.User
		if user, ok := temp.(*models.User); ok {
			return user
		}
	}
	return nil
}
