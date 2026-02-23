package rules

import "testing"

func TestLengthBetween(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		if passed, _ := LengthBetween(1, 2).Validate(nil, []string{"a"}); !passed {
			t.Fatal("length between failed")
		}
	})
	t.Run("True rune count", func(t *testing.T) {
		if passed, _ := LengthBetween(1, 1).Validate(nil, []string{"🤘"}); !passed {
			t.Fatal("length between failed")
		}
	})
}

func TestMaxLength(t *testing.T) {
	t.Run("Basic", func(t *testing.T) {
		if passed, _ := MaxLength(2).Validate(nil, []string{"a"}); !passed {
			t.Fatal("max length failed")
		}
	})
	t.Run("True rune count", func(t *testing.T) {
		if passed, _ := MaxLength(1).Validate(nil, []string{"💍"}); !passed {
			t.Fatal("max length failed")
		}
	})
}
