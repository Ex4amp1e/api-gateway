//nolint:gosec // mock code, crypto randomness not required
package mock

import (
	"context"
	"errors"
	"math/rand"
	"time"

	"github.com/Ex4amp1e/api-gateway/internal/model"
	"github.com/google/uuid"
)

func GetUser(ctx context.Context, chatID string) (model.User, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		if rand.Intn(100) < 10 {
			return model.User{}, errors.New("random UserService error (chance 10%)")
		}
		return model.User{Id: uuid.New(), Name: "Ivan"}, nil
	case <-ctx.Done():
		return model.User{}, ctx.Err()
	}
}

func CheckAccess(ctx context.Context, userID, chatID string) (model.Permissions, error) {
	select {
	case <-time.After(50 * time.Millisecond):
		if rand.Intn(100) < 15 {
			return model.Permissions{}, errors.New("random PermissionsService error (chance 15%)")
		}
		return model.Permissions{CanRead: true}, nil
	case <-ctx.Done():
		return model.Permissions{}, ctx.Err()
	}
}

func GetContext(ctx context.Context, userID, chatID string) (model.VectorContext, error) {
	lat := time.Duration(100+rand.Intn(2)*2900) * time.Millisecond
	select {
	case <-time.After(lat):
		if rand.Intn(100) < 20 {
			return model.VectorContext{}, errors.New("random VectorMemory error (chance 20%)")
		}
		return model.VectorContext{Summary: "Some context"}, nil
	case <-ctx.Done():
		return model.VectorContext{}, ctx.Err()
	}
}
