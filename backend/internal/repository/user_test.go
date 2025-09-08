package repository

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"backend/internal/domain"
)

func TestUsersRepository_Create(t *testing.T) {
	repo := NewUsersRepository()
	user := &domain.User{
		ID:   "test-id",
		Name: "testuser",
	}

	result, err := repo.Create(user)

	assert.NoError(t, err)
	assert.Equal(t, user, result)
	
	stored, err := repo.GetByID("test-id")
	assert.NoError(t, err)
	assert.Equal(t, user.ID, stored.ID)
	assert.Equal(t, user.Name, stored.Name)
}

func TestUsersRepository_GetByID_Success(t *testing.T) {
	repo := NewUsersRepository()
	user := &domain.User{
		ID:   "test-id",
		Name: "testuser",
	}
	
	_, err := repo.Create(user)
	assert.NoError(t, err)

	result, err := repo.GetByID("test-id")
	
	assert.NoError(t, err)
	assert.Equal(t, user.ID, result.ID)
	assert.Equal(t, user.Name, result.Name)
}

func TestUsersRepository_GetByID_NotFound(t *testing.T) {
	repo := NewUsersRepository()

	result, err := repo.GetByID("non-existent-id")

	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Equal(t, "user not found", err.Error())
}
