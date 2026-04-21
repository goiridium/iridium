package hooks

const (
	ActionBefore string = "header-actions-before"
	ActionAfter  string = "header-actions-after"

	// Page-level hooks (inside <body>, outside the sidebar/main layout)
	RootTop    string = "root-top"
	RootBottom string = "root-bottom"

	// Nav-header hooks (inside the sticky header bar above the content area)
	MainTop        string = "main-top"         // above the nav-header, full width of main
	NavHeaderRight string = "nav-header-right" // pinned to the right end of the nav-header

	// Left sidebar hooks (inside the sidebar <nav>)
	NavLeftTop    string = "nav-left-top"    // below the nav top menu, above links
	NavLeftBottom string = "nav-left-bottom" // above the user menu footer

	// Content-area hooks (inside #content div — bounded by content padding)
	ContentTop    string = "content-top"
	ContentBottom string = "content-bottom"

	// Wide content hooks (outside #content div — full width of the main area)
	ContentWideTop    string = "content-wide-top"
	ContentWideBottom string = "content-wide-bottom"
)
