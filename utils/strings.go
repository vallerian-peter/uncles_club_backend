package utils

import "strings"

// CapitalizeFirst returns lowercase string with first letter capitalized.
// Example: "JOHN" -> "John", "john" -> "John"
func CapitalizeFirst(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	s = strings.ToLower(s)
	return strings.ToUpper(s[:1]) + s[1:]
}

// ToLowerEmail returns lowercase email for consistent storage.
func ToLowerEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// NormalizeCustomerSex returns "female" or "male" (default when empty or unknown).
func NormalizeCustomerSex(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "female" {
		return "female"
	}
	return "male"
}
