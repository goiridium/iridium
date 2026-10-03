# Nested record pages

Iridium registers one route pattern for each page definition. Route values are
resolved from the active request, so a page tree can serve any number of parent
and child records without creating one page per record.

## Page relationships

Use `SubPages` for pages that are views of the same resource. They are mounted
beneath the parent page and share its page-tab strip.

Use `NestedPages` when the child page represents a related resource. The first
argument is the stable collection segment. Nested pages own their own tabs and
can contain another `NestedPages` group.

```go
roomPage := room.PanelFormRecordPage("edit", room.GetForm()).
	RecordParam("room")

buildingPage := building.PanelFormRecordPage("edit", building.GetForm()).
	RecordParam("building").
	Route("/campuses/{campus}/buildings/{building}/edit").
	FooterWidgets(
		room.TableWidget("rooms", room.GetTable().ClickRecordPage(roomPage)),
	).
	NestedPages("rooms", roomPage)
```

This registers patterns such as:

```text
/campuses/{campus}/buildings/{building}/edit
/campuses/{campus}/buildings/{building}/edit/rooms/{room}/edit
```

`PanelFormRecordPage` starts with the conventional `/{id}/{page-name}` route.
`RecordParam("room")` renames `{id}` to `{room}`. Most nested pages therefore do
not need to define a route. Use `Route` only when the page needs a custom root
pattern or another non-conventional shape.

`ClickRecordPage` links a relationship table to its child page. It fills the
child page's record parameter from the row ID and inherits every ancestor value
from the active request.

## Request-scoped drivers

Driver callbacks receive the request that matched the route. Validate every
index or tenant boundary before selecting backing data, and return the error.

```go
func resolveRoomDriver(ctx *ctxDriver.Resolve) (driver.IDriver[Room], error) {
	campusID, err := ctx.IntParam("campus", 1, maxCampuses)
	if err != nil {
		return nil, err
	}
	buildingID, err := ctx.IntParam("building", 1, maxBuildings)
	if err != nil {
		return nil, err
	}
	return roomsFor(campusID, buildingID), nil
}
```

Every Iridium callback context provides `Param(name)` for the raw route value
and `IntParam(name, min, max)` for bounded integer values. Record-aware form,
page, and table-row contexts also resolve their configured record parameter,
including values supplied by the current form or row lifecycle.

The same error-returning `DriverFn` contract is used by forms, tables, actions,
and resources. Invalid route parameters and unavailable records resolve as 404
responses; unexpected driver failures remain 500 responses.

## Page URLs

Use the page definition to generate links instead of repeating its route.
Values already present in the request are inherited. Explicit values override
them, which is useful for previous and next actions.

```go
nextURL, err := roomPage.URL(ctx.Request, routes.Set("room", nextRoomID))
if err != nil {
	return err
}
ctx.HXRedirect(nextURL)
```

All values are escaped as path segments. `URL` returns an error if any required
parameter is missing.

## Navigation

`PanelNavLink` can be a child of `PanelNavGroup`. It registers no handler, so a
large navigation catalogue can point into one request-scoped page tree without
increasing the route count. Its destination remains panel-relative unless
`FullURL` is selected.

A sidebar link whose destination has route parameters (`/teams/{team}/members`)
is filled from the page being shown, and left out where that page's route
doesn't have the values. When navigation moves to a page with other values,
the sidebar is rebuilt for them. For this, a page that answered with its
content sends a signed copy of its route values (the `Iridium-Nav-Route`
header, signed with a key derived from `app_key`, good for that panel and user
for an hour), and the sidebar's refresh (an `iridium-nav-refresh` SSE message
or `HX-Trigger`) sends it back. A refresh more than an hour after the last
page load or navigation leaves those links out until the next one. The
refresh never takes route values from the URL the browser reports: the page's
own checks never ran for it.

Within that hour a refresh still runs the sidebar's callbacks (labels, badges,
`CanAccess`) with the values of a page the user was allowed to see, even if
that has since changed. A callback that reads route values to show data
should check the user's access to them itself.
