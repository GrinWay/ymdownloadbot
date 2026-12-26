package contextaware

import (
	"context"
)

type vkUserIdKey struct{}

func GetVkUserId(ctx context.Context) (int64, bool) {
	vAny := ctx.Value(vkUserIdKey{})
	if vAny == nil {
		return 0, false
	}
	v, ok := vAny.(int64)
	return v, ok
}

func SetVkUserId(ctx context.Context, vkUserId int64) context.Context {
	return context.WithValue(ctx, vkUserIdKey{}, vkUserId)
}
