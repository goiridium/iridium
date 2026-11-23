# Action menus and submenus

A table's grouped actions (the ⋮ menu on each row, which `RightClickContextMenu()` also opens at the pointer) and
the panel's user menu are action menus. Each entry is a `MenuAction`; `GroupName` puts entries into groups, and
`ShowGroupNames()` titles the groups.

## Submenus

`Submenu(items...)` makes an entry a trigger for a submenu instead of an action:

```go
GroupedActions().MenuActions(
    MenuAction("edit").Label("Edit").ModalForm(editForm),
    MenuAction("status").Label("Set status").Icon(icons.Tag).Submenu(
        MenuAction("draft").Label("Draft").Callback(setStatus(StatusDraft)),
        MenuAction("sent").Label("Sent").Callback(setStatus(StatusSent)),
        MenuAction("export").GroupName("More").Label("Export").Submenu(
            MenuAction("pdf").Label("PDF").URLFn(pdfURL).OpenInNewTab(),
            MenuAction("csv").Label("CSV").Callback(exportCSV),
        ),
    ),
    MenuAction("danger").Label("Danger zone").Destructive().Can(isAdmin).Submenu(
        MenuAction("delete").Label("Delete").RequiresConfirmation().Callback(deleteRow),
    ),
)
```

- **Items** are ordinary menu actions: a callback, a URL, a modal form, a confirmation, `Can`, `Hidden`, `Disabled`.
  They group by `GroupName` like the menu's own entries, and an item can have a submenu of its own.
- **A trigger runs nothing.** Giving it a `Callback`, `URL` or `ModalForm`, before or after `Submenu`, panics at
  startup.
- **The trigger guards its branch.** An item's route refuses a request its trigger's `Can`, `Hidden` or `Disabled`
  refuses, with a 403, at every depth. A trigger whose items are all hidden for the request is left out of the menu.
- **Routes** nest under the trigger's: `.../menu-actions/status/menu-actions/draft`. Two submenus may each have an
  item named `delete`; one trigger's items need different names (a repeated name panics). Calling `Submenu` again
  replaces the items.
- **Row menus** give every item the row's record in `ctx.Model`, at every depth.

## In the browser

- On a wide screen a submenu opens beside its trigger, on the right, or on the left where the right has no room
  (sides swap on a right-to-left page). Pointing at the trigger opens it after a short delay. Moving across another
  item on the way into the submenu doesn't close it; resting on another item does.
- On a screen narrower than 640px a submenu replaces the menu it opened from, with the trigger's label as a row to
  go back. The pointer doesn't open or close it there: a click opens it, and the row back closes it.
- Keyboard: Enter, Space or the right arrow on a trigger opens its submenu and focuses the first item; the up and down
  arrows, Home and End move between items; the left arrow or Escape goes back to the trigger.
- Running an item closes the whole menu, as running an entry of the menu does.
