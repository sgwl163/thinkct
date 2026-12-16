package global

import (
	"context"

	"hotgo/internal/library/addons"
)

var skeleton *addons.Skeleton

func Init(_ context.Context, sk *addons.Skeleton) {
	skeleton = sk
}

func GetSkeleton() *addons.Skeleton {
	if skeleton == nil {
		panic("addon skeleton not initialized")
	}
	return skeleton
}
