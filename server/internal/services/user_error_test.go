package services

import (
	"errors"
	"strings"
	"testing"

	"learnify/server/internal/pkg/dto"
	"learnify/server/internal/pkg/httpx"
)

func TestUserValidationReturnsCodeError(t *testing.T) {
	cases := []struct {
		name string
		err  error
	}{
		{"short password", validatePassword("short")},
		{"long password", validatePassword(strings.Repeat("a", 72) + "1")},
		{"password without digit", validatePassword("abcdefgh")},
		{"password without letter", validatePassword("12345678")},
		{"role", ErrInvalidRole},
		{"permission", ErrInvalidPermission},
		{"admin permission", ErrAdminPermission},
		{"disable self", ErrCannotDisableSelf},
		{"last admin", ErrLastEnabledAdmin},
	}
	// Empty names fail before any database access.
	_, createErr := newUserService().createUser(dto.CreateUserRequest{})
	cases = append(cases, struct {
		name string
		err  error
	}{"username", createErr})
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var codeError *httpx.CodeError
			if !errors.As(tc.err, &codeError) || codeError.Code != httpx.CodeInvalidParam {
				t.Fatalf("error = %v, want invalid-parameter CodeError", tc.err)
			}
		})
	}
}
