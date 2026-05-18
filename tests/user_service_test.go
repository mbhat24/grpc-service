package tests

import (
	"context"
	"testing"

	userv1 "github.com/maheshbhat/grpc-service/api/gen/v1"
	"github.com/maheshbhat/grpc-service/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestUserStore_CreateUser(t *testing.T) {
	store := service.NewUserStore()
	ctx := context.Background()

	t.Run("valid user", func(t *testing.T) {
		req := &userv1.CreateUserRequest{
			Email: "alice@example.com",
			Name:  "Alice",
			Age:   30,
			Role:  "admin",
		}
		user, err := store.CreateUser(ctx, req)
		require.NoError(t, err)
		assert.NotEmpty(t, user.Id)
		assert.Equal(t, req.Email, user.Email)
		assert.Equal(t, req.Name, user.Name)
		assert.Equal(t, req.Age, user.Age)
		assert.Equal(t, req.Role, user.Role)
		assert.True(t, user.Active)
	})

	t.Run("missing email", func(t *testing.T) {
		req := &userv1.CreateUserRequest{Name: "Bob"}
		_, err := store.CreateUser(ctx, req)
		assert.Error(t, err)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})

	t.Run("missing name", func(t *testing.T) {
		req := &userv1.CreateUserRequest{Email: "bob@example.com"}
		_, err := store.CreateUser(ctx, req)
		assert.Error(t, err)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.InvalidArgument, st.Code())
	})
}

func TestUserStore_GetUser(t *testing.T) {
	store := service.NewUserStore()
	ctx := context.Background()

	created, err := store.CreateUser(ctx, &userv1.CreateUserRequest{
		Email: "test@example.com",
		Name:  "Test",
	})
	require.NoError(t, err)

	t.Run("existing user", func(t *testing.T) {
		user, err := store.GetUser(ctx, &userv1.GetUserRequest{Id: created.Id})
		require.NoError(t, err)
		assert.Equal(t, created.Id, user.Id)
	})

	t.Run("non-existing user", func(t *testing.T) {
		_, err := store.GetUser(ctx, &userv1.GetUserRequest{Id: "nonexistent"})
		assert.Error(t, err)
		st, ok := status.FromError(err)
		require.True(t, ok)
		assert.Equal(t, codes.NotFound, st.Code())
	})
}

func TestUserStore_UpdateUser(t *testing.T) {
	store := service.NewUserStore()
	ctx := context.Background()

	created, err := store.CreateUser(ctx, &userv1.CreateUserRequest{
		Email: "old@example.com",
		Name:  "Old Name",
	})
	require.NoError(t, err)

	newName := "New Name"
	updated, err := store.UpdateUser(ctx, &userv1.UpdateUserRequest{
		Id:   created.Id,
		Name: &newName,
	})
	require.NoError(t, err)
	assert.Equal(t, newName, updated.Name)
	assert.Equal(t, created.Email, updated.Email)

	_, err = store.UpdateUser(ctx, &userv1.UpdateUserRequest{Id: "nonexistent"})
	assert.Error(t, err)
}

func TestUserStore_DeleteUser(t *testing.T) {
	store := service.NewUserStore()
	ctx := context.Background()

	created, err := store.CreateUser(ctx, &userv1.CreateUserRequest{
		Email: "delete@example.com",
		Name:  "ToDelete",
	})
	require.NoError(t, err)

	_, err = store.DeleteUser(ctx, &userv1.DeleteUserRequest{Id: created.Id})
	require.NoError(t, err)

	_, err = store.GetUser(ctx, &userv1.GetUserRequest{Id: created.Id})
	assert.Error(t, err)
}

func TestUserStore_ListUsers(t *testing.T) {
	store := service.NewUserStore()
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, err := store.CreateUser(ctx, &userv1.CreateUserRequest{
			Email: "user@example.com",
			Name:  "User",
			Role:  "user",
		})
		require.NoError(t, err)
	}

	resp, err := store.ListUsers(ctx, &userv1.ListUsersRequest{PageSize: 10})
	require.NoError(t, err)
	assert.Equal(t, int32(3), resp.TotalCount)
	assert.Len(t, resp.Users, 3)
}
