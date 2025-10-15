package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestUserModel(t *testing.T) {
	user := User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	assert.Equal(t, "John Doe", user.Name)
	assert.Equal(t, "john@example.com", user.Email)
	assert.Zero(t, user.ID) // ID should be zero value initially
}

func TestUserValidation(t *testing.T) {
	t.Run("valid user", func(t *testing.T) {
		user := User{
			Name:  "John Doe",
			Email: "john@example.com",
		}

		err := user.Validate()
		assert.NoError(t, err)
	})

	t.Run("invalid user - empty name", func(t *testing.T) {
		user := User{
			Name:  "",
			Email: "john@example.com",
		}

		err := user.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "name")
	})

	t.Run("invalid user - empty email", func(t *testing.T) {
		user := User{
			Name:  "John Doe",
			Email: "",
		}

		err := user.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "email")
	})
}
