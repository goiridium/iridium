package filter

import "github.com/iridiumgo/iridium-icons/icon"

type TextFilterConcrete[T any] struct {
	UniversalFilter[T]
	TextStr        string
	PrefixIconObj  *icon.Icon
	PostfixIconObj *icon.Icon
	PlaceholderStr string
}
