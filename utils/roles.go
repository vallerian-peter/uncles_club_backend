package utils

import "strings"

// ValidRoles defines the only allowed user roles.
var ValidRoles = []string{"admin", "staff", "customer"}

// IsValidRole returns true if role is one of admin, staff, customer.
func IsValidRole(role string) bool {
	role = strings.TrimSpace(strings.ToLower(role))
	for _, r := range ValidRoles {
		if role == r {
			return true
		}
	}
	return false
}
