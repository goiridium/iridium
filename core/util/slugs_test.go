package util_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/util"
	"gopkg.in/go-playground/assert.v1"
)

func TestAddForwardSlash(t *testing.T) {
	assert.Equal(t, "/hello", util.CleanSlug("hello"))
	assert.Equal(t, "/hello", util.CleanSlug("/hello"))
	assert.Equal(t, "////hello", util.CleanSlug("////hello"))
	assert.Equal(t, "/hello", util.CleanSlug("   hello"))
	assert.Equal(t, "/hello", util.CleanSlug(" /  hello"))
	assert.Equal(t, "/hello/", util.CleanSlug(" /  hello/"))
	assert.Equal(t, "", util.CleanSlug(" "))
	assert.Equal(t, "", util.CleanSlug(""))
}
