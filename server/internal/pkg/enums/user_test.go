package enums

import "testing"

func TestUserType(t *testing.T) {
	for _, value := range UserTypeValues {
		if !IsValidUserType(string(value)) || GetUserTypeLabel(value) == "" {
			t.Fatalf("invalid enum definition: %s", value)
		}
	}
	for _, value := range []string{"", "superadmin", "ADMIN"} {
		if IsValidUserType(value) {
			t.Fatalf("accepted invalid type %q", value)
		}
	}
}
