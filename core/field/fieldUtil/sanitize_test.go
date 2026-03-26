package fieldUtil_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/field/fieldUtil"
)

func TestSanitizeNameToId(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"simple dot", "User.Id", "User_Id"},
		{"multiple dots", "User.Address.City", "User_Address_City"},
		{"dash preserved", "post.author-name", "post_author-name"},
		{"underscores preserved", "User_Name", "User_Name"},
		{"invalid chars", "some@field#name", "some_field_name"},
		{"numbers", "Field123.Name456", "Field123_Name456"},
		{"mixed case", "user.Info.DATA", "user_Info_DATA"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fieldUtil.SanitizeNameToId(tt.input)
			if got != tt.expected {
				t.Errorf("SanitizeNameToId(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}
