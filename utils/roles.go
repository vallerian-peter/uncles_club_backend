package utils

import "strings"

// ValidRoles defines the only allowed user roles.
var ValidRoles = []string{"admin", "staff", "gatekeeper", "customer"}

// IsValidRole returns true if role is one of admin, staff, gatekeeper, customer.
func IsValidRole(role string) bool {
	role = strings.TrimSpace(strings.ToLower(role))
	for _, r := range ValidRoles {
		if role == r {
			return true
		}
	}
	return false
}
