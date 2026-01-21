package util_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/util"
	"gopkg.in/go-playground/assert.v1"
)

func TestAddForwardSlash(t *testing.T) {
	assert.Equal(t, "/hello", slug.Slugify("hello"))
	assert.Equal(t, "/hello", slug.Slugify("/hello"))
	assert.Equal(t, "////hello", slug.Slugify("////hello"))
	assert.Equal(t, "/hello", slug.Slugify("   hello"))
	assert.Equal(t, "/hello", slug.Slugify(" /  hello"))
	assert.Equal(t, "/hello/", slug.Slugify(" /  hello/"))
	assert.Equal(t, "", slug.Slugify(" "))
	assert.Equal(t, "", slug.Slugify(""))
}
