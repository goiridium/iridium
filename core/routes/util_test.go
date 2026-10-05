package routes_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/routes"
)

func TestSlugify(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple word",
			input:    "User",
			expected: "/user",
		},
		{
			name:     "multiple words",
			input:    "User Profile",
			expected: "/user-profile",
		},
		{
			name:     "route with parameter",
			input:    "/Hello/{id}",
			expected: "/hello/{id}",
		},
		{
			name:     "route with parameter and text",
			input:    "/User Profile/{UserID}",
			expected: "/user-profile/{UserID}",
		},
		{
			name:     "nested routes",
			input:    "/Admin/Users/{User_ID}/Edit",
			expected: "/admin/users/{User_ID}/edit",
		},
		{
			name:     "symbols stripped but route preserved",
			input:    "/Hello!@#/World$%^/{id}",
			expected: "/hello/world/{id}",
		},
		{
			name:     "repeated separators collapse",
			input:    "/One---Two___Three/{param__id}",
			expected: "/one-two-three/{param__id}",
		},
		{
			name:     "catch-all parameter keeps its dots",
			input:    "/Files/{path...}",
			expected: "/files/{path...}",
		},
		{
			name:     "invalid characters dropped from a parameter name",
			input:    "/teams/{team id!}/members",
			expected: "/teams/{teamid}/members",
		},
		{
			name:     "strict root marker dropped",
			input:    "/{$}",
			expected: "/",
		},
		{
			name:     "empty parameter dropped",
			input:    "/teams/{}/members",
			expected: "/teams/members",
		},
		{
			name:     "leading and trailing slashes preserved",
			input:    "///User/Profile///{id}///",
			expected: "/user/profile/{id}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := routes.Slugify(tt.input)
			if result != tt.expected {
				t.Fatalf("Slugify(%q) = %q, expected %q", tt.input, result, tt.expected)
			}
		})
	}
}
