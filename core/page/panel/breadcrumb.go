package panel

import "github.com/iridiumgo/iridium-icons/icon"

// Breadcrumb is a single item in a page's breadcrumb trail, rendered above the
// page header when breadcrumbs are enabled. The last crumb in the trail
// represents the current page and is rendered as plain text; every earlier
// crumb links to its URL (when one is set).
type Breadcrumb struct {
	Name    string
	URL     string
	IconObj *icon.Icon
}

// NewBreadcrumb returns a breadcrumb pointing at url. Leave url empty to
// render the crumb as plain text.
func NewBreadcrumb(name string, url string) *Breadcrumb {
	return &Breadcrumb{Name: name, URL: url}
}

// Icon sets the leading icon of the breadcrumb.
func (b *Breadcrumb) Icon(icon *icon.Icon) *Breadcrumb {
	b.IconObj = icon
	return b
}
