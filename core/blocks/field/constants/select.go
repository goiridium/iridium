package constants

import "github.com/iridiumgo/iridium/i18n"

const (
	SelectMaxCount int = 10
	SelectMinCount int = 1
)

var (
	SelectPlaceholder string = i18n.T("fields.select.placeholder")
	SelectNoResults   string = i18n.T("fields.select.no_options")
)
