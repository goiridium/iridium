package pages

import (
	"iridium/core"
	"iridium/core/page"
)

func NewCreateUserPage() page.Page {
	return core.NewPage("Create User")
}
