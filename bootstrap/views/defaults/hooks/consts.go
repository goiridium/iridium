package hooks

const (
	// Page-level hooks (inside <body>, outside the sidebar/main layout)
	RootTop    string = "root-top"
	RootBottom string = "root-bottom"

	MainTop string = "main-top" // above the nav-header, full width of main

	LeftHeaderActionsBefore  string = "left-header-actions-before"
	LeftHeaderActionsAfter   string = "left-header-actions-after"
	CentreHeaderActions      string = "centre-header-actions"
	RightHeaderActionsBefore string = "right-header-actions-before"
	RightHeaderActionsAfter  string = "right-header-actions-after"

	PersistedNotificationPanelHeaderActions string = "persisted-notification-panel-header-actions"
	PersistedNotificationPanelContentBefore string = "persisted-notification-panel-content-before"
	PersistedNotificationPanelContentAfter  string = "persisted-notification-panel-content-after"

	// Left sidebar hooks (inside the sidebar <nav>)
	NavLeftTop    string = "nav-left-top"    // below the nav top menu, above links
	NavLeftBottom string = "nav-left-bottom" // above the user menu footer

	// Content-area hooks (inside #content div - bounded by content padding)
	ContentTop    string = "content-top"
	ContentBottom string = "content-bottom"

	// Wide content hooks (outside #content div - full width of the main area)
	ContentWideTop    string = "content-wide-top"
	ContentWideBottom string = "content-wide-bottom"
)
