# Migrating an app to `audit/complete`

A checklist for apps moving from `main` (`962ee879`) or an earlier `audit/alpha-candidate` to `audit/complete`. Each
item is a row from [AUDIT.md's Breaking changes](AUDIT.md#breaking-changes), grouped by area, with the section that
recorded it in brackets. Most need nothing unless the app relied on the old behaviour; the migration says so.

## Do these first

These stop an app from compiling or starting, or change a default every app hits:

- [ ] **Keys:** the app refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly
  32 (Sessions).
- [ ] **`AppEnv`:** unset or anything but `development`, `dev`, `local` or `test` now runs with production settings
  (secure cookies, HSTS, login throttling). Set it explicitly in development (Sessions).
- [ ] **`Serve` returns an error**, and outside development a busy port fails instead of moving on (Boot).
- [ ] **Regenerate** `*_iridium.go` with `go generate ./...` (Forms).
- [ ] **Compile errors to expect:** the Widget API renames and `Panel.Widgets` (Widgets); `FormConcrete.FooterActions`,
  `GetGridClasses`/`GetSpanClasses` (Forms); `fields.ValidationMessages(fieldID, errors)` and
  `FileUploadConcrete.Validate(ctx, files, owner)` (Rules); `PerPageFn`, `PaginationStyleFn` and `CellAttributesFn`
  callbacks (Tables); `driver.IFindByIDs.LookupDriver` (Drivers); `shortcuts.Shortcut.ToJavaScript` (Actions);
  typed `ctxkeys` keys (Network); the example `IPRateLimiter` and policies (`policy.Policy`, `CallPolicyMethod`)
  (Sessions); a resource's `Driver`/`DriverFn` (Panels).
- [ ] **`gormdriver`:** `NewGormDriver` no longer sets the database `Get` uses, and `Get[T]()` returns a new driver on
  every call; call `SetGlobalDB` first, and configure one driver and share it (Drivers).

## Notifications (6)

- [ ] An action payload over 8 KiB leaves the action off the notification (logged as an error) instead of panicking. **Migration:** Put an ID in the payload and load the rest in the action. (Section 2)
- [ ] Temporary notification action tokens are signed with a derived key: buttons sent before the upgrade (valid 24 hours by default) answer `ErrNotificationActionInvalid` afterwards. **Migration:** None; send the notification again if it matters. (Section 2)
- [ ] `notification.New()` no longer fills `PositionStr` (it was `"top-right"`); a toast without a position takes the app's default when it is sent (NT16). **Migration:** Read `GetPosition()` for the position a toast will use. (Section 9)
- [ ] Toasts the browser makes (request errors, network errors, copied values, connection toasts) appear at the app's default, top-right unless set, instead of top-centre (connection toasts: top) (NT16). **Migration:** None; set `NotificationPosition` to move them. (Section 9)
- [ ] A toast without a position moves the stack to the default; before, the stack stayed where the last positioned toast put it (NT16). **Migration:** Give the toast a position to keep the stack elsewhere. (Section 9)
- [ ] `notification.NotificationPosition` is an alias of `enum.NotificationPosition` (NT16). **Migration:** None; only `%T` prints the new name. (Section 9)

## Widgets (15)

- [ ] A widget hidden with `SetHidden`/`SetHiddenFn` now refuses its routes with 403 for the requests it is hidden from. **Migration:** None unless something called a hidden widget's routes on purpose; use `CanAccess` or a visible widget for that. (Section 1)
- [ ] Widget `SetName(name)` / `SetNameFn(fn)` and the chart's `WidgetName` / `WidgetNameFn` removed. **Migration:** Use `Label(name)` / `LabelFn(fn)` on the widget. (Section 4)
- [ ] Widget `SetHidden(true)` / `SetHidden(false)` removed. **Migration:** Use `Hidden()` / `Visible()` (or `Visible(cond)` for a flag). (Section 4)
- [ ] Widget `SetHiddenFn(fn)` removed. **Migration:** Use `HiddenFn(fn)`, or `VisibleFn(fn)` with the inverse predicate. (Section 4)
- [ ] Widget `SetLazyLoad` / `SetLazyLoadFn` removed (lazy loading was never implemented). **Migration:** Delete the call; it had no effect. (Section 4)
- [ ] `WidgetResolvable` fields `Name`/`Hidden` renamed `LabelStr`/`HiddenBool` (the unexported lazy-load field is gone); `GetName(ctx)` is `GetLabel(ctx)`; `IsLazyLoad` removed. **Migration:** Rename field and getter uses; a custom widget embedding `WidgetResolvable` sets them with `tools.SetFieldValue(&w.LabelStr, …)`. (Section 4)
- [ ] `WidgetResolvable.Span`/`SpanFixed`/`SpanFull` on the embedded base type removed (every widget type has its own). **Migration:** Call them on the widget itself; a custom widget embedding the base sets `ColumnSpanMap` with `tools.SetFieldValue` or defines its own builder. (Section 4)
- [ ] `WidgetConcrete` fields `Name`/`Hidden` renamed `LabelStr`/`HiddenBool`; `LazyLoad`, `GetName`, `IsLazyLoad`, `SetName`, `SetLazyLoad`, `SetHidden` removed. **Migration:** Read `GetLabel()` / `IsHidden()`. (Section 4)
- [ ] The chart widget registers no route (`/widget/<slug>` was unreachable). **Migration:** None. (Section 4)
- [ ] A widget's `Component(w, r)` renders nothing for a request it is hidden from. **Migration:** None; use a visible widget where it must always render. (Section 4)
- [ ] `Panel.Widgets` widgets refuse their routes for the requests they are hidden from and register their actions. **Migration:** None. (Section 4)
- [ ] A page no longer loads a hidden widget's content; a widget whose context cannot be built is left off the page (logged). **Migration:** None. (Section 4)
- [ ] Registering a page again (e.g. the same resource in a second panel) keeps its action and widget routes; a widget listed twice on one page has one set of routes. **Migration:** None. (Section 4)
- [ ] `Panel.Widgets` is removed (WG12). **Migration:** List the widget in a page's `HeaderWidgets` or `FooterWidgets`; for a widget a page's content renders itself, call `widget.Register` from the page's `CustomRoutes`. (Section 8)
- [ ] Stats, table and form widgets show a non-empty `Label` as a heading (WG11). **Migration:** Clear `Label` where a table or form already shows its own title. (Section 8)

## Actions (11)

- [ ] An action's `Hidden`/`HiddenFn`/`Disabled`/`DisabledFn` now refuse its routes (callback, modal form and the form's field actions) with 403 for the requests they apply to, and `Can` now guards the modal form's routes too (owner decision Q5). **Migration:** None unless something posted to a hidden or disabled action on purpose (a script, or a shortcut on a hidden button): keep the action visible and guard it with `Can`, or give that logic its own route. (Section 2)
- [ ] A bulk action's callback route answers 400 (`errors.bad_request`) when the request selects no row. **Migration:** None; the table only offers bulk actions for a selection. (Section 2)
- [ ] A keyboard shortcut without Ctrl, Cmd or Alt no longer fires while the focus is in a field, and no shortcut outside the topmost open modal fires while one is open. **Migration:** Give a shortcut that must work while typing a Ctrl/Cmd or Alt modifier. (Section 3)
- [ ] A shortcut no longer fires when Ctrl, Cmd or Alt is held and it does not name that modifier (`Shortcut("C")` ignores Ctrl+C). **Migration:** Name the modifier: `Shortcut("Ctrl+C")`. (Section 3)
- [ ] A row action's shortcut acts only on the row that has focus (clicked or reached with the arrow keys), not on every row; on that row it takes its key before the table's type-to-search. **Migration:** None. (Section 3)
- [ ] A bulk action selecting more than `config.BulkActionMaxSelection` rows (1000 by default) answers 400 without running. **Migration:** Raise `BulkActionMaxSelection` if users act on larger selections. (Section 3)
- [ ] A shortcut without a key (`ShortcutFn` returning `""`) renders no hint and no binding. **Migration:** None. (Section 3)
- [ ] With `CSPMode`, keyboard shortcuts now fire (they never did). **Migration:** None; check that each shortcut is wanted. (Section 3)
- [ ] Bulk actions receive `ids` as one JSON array value (AC4) **Migration:** Handlers read the models Iridium resolves, so nothing changes; a hand-built request with comma-separated ids still works. (Section 7)
- [ ] `shortcuts.Shortcut.ToJavaScript` is removed (AC7). **Migration:** Bind a shortcut with the `x-shortcut` directive (`blocks.ShortcutAttrs`), as buttons do. (Section 8)
- [ ] A button whose action's `Can` refuses the request is hidden where the contexts match, and `Can` runs on every render of the button (AC13). **Migration:** A `Can` that needs only the route (the posted form) should tolerate being called with the button's context, or move that check into the callback; a bulk action's button is unchanged. (Section 8)

## Tables, filters and columns (3)

- [ ] A disabled table filter ignores the value a request, a link or a stored table state gives it and applies its default, or no value (T20). **Migration:** Enable the filter where a link or stored state must set it, or set the value from `OnTableRequest`. (Section 8)
- [ ] `PerPageFn` and `PaginationStyleFn` take `func(*ctxDriver.Column)`; `ColumnResolvable.CellAttributesFn` takes `func(*ctxDriver.TableCell[T])` (T13, T14). **Migration:** Change the callback's parameter type (the old ones never worked). (Section 8)
- [ ] `column.ColumnConcrete` has no `WidthStr` or `GetWidth`, and `IColumnConcrete` no `GetWidth`; `NewColumn` is not sortable by default (T34). **Migration:** Drop reads of `GetWidth`/`WidthStr` (no view used them). Set `SortableBool` on a column built with `NewColumn` that should sort. (Docs rewrite)

## Rules and validation (17)

- [ ] A remote-search select (`SearchResultsUsing`) only accepts keys among its empty-search results, keys `OptionLabelFromValue` finds, or keys `ValidateKey` accepts; the default label lookup that accepted every key is gone (`OptionLabelFromValueCallback` is nil unless set). **Migration:** Add `OptionLabelFromValue` that looks the key up (returning an error for keys the user may not pick), or `ValidateKey`. (Section 1)
- [ ] Upload size, type, extension and name limits judge only the new upload; `rules.FileRule` has `PerFile`, which the built-in per-file rules set. **Migration:** A custom per-file `FileRule` should set `PerFile: true`; without it, it sees the field's stored files plus the new one, as before. (Section 1)
- [ ] Upload fields run their `Required`, `Rules` and `ValidateFn`, and `StorageMaxFileCount` is also checked on the saved value. **Migration:** Check the rules on existing upload fields; a record holding more files than its limit fails validation until files are removed. (Section 1)
- [ ] `FileUploadConcrete.Validate` takes the draft owner: `Validate(ctx, files, owner)`; temporary limits apply per draft. **Migration:** Pass the draft ID (`State.Identity().DraftID`) if you call it yourself. (Section 1)
- [ ] A range's and a number input's step is counted from their minimum (new `rules.StepFrom`, message key `validation.step_from`); a number input's decimals rule allows the minimum's decimals. **Migration:** None for forms whose minimum is a multiple of the step; others now accept the values the browser offers. (Section 1)
- [ ] Length rules (`MaxLength`, `MinLength`, `ExactLength`, `LengthBetween`) and maximum counts count a value of only whitespace; only `""` is skipped. **Migration:** None, unless an optional field relied on spaces passing `MinLength`: clear the field instead. (Section 3)
- [ ] `rules.NewValidationError` returns `*rules.ValidationError` (still an `error` with the same text). An upload refused by a `FileRule` shows the rule's message only when it is a `ValidationError` (wrapped or not); any other error answers "Bad request". **Migration:** Return `rules.NewValidationError(message)` from a `FileRule` for a message the user should see. (Section 3)
- [ ] Date rule messages name their bound as the field's wall-clock time (`2026-03-01 09:30`, or `2026-03-01` at midnight) instead of Go's default format. **Migration:** Tests matching the old message text need the new format. (Section 3)
- [ ] `Accepted` and `Declined` fail an empty or missing value. **Migration:** None for switches; make the rule conditional (`AcceptedFn`) where an empty answer is allowed. (Section 3)
- [ ] `Email` refuses a display name, angle brackets or a comment around the address. **Migration:** None. (Section 3)
- [ ] Number rules refuse hexadecimal floats; `Decimals` counts the places an exponent adds (and accepts `1.5e1`); `Digits` accepts 0-9 only. **Migration:** None. (Section 3)
- [ ] `Input.Pattern`/`PatternFn` match the whole value on the server, as the browser does, and a later call replaces the earlier rule. **Migration:** A pattern meant to match part of the value needs `.*` around it (the browser already required that; only a non-browser client relying on the old server match notices). (Section 3)
- [ ] `Rules(...)` on form fields, the custom field and the inline select column adds to the field's rules instead of replacing them **Migration:** Code that called `Rules` to discard rules set earlier in the chain: build the chain without them. (Section 6)
- [ ] `fields.ValidationMessages(errors)` takes the field id first: `ValidationMessages(fieldID, errors)` (FM94; the messages' element gets the id the control names in `aria-describedby`) **Migration:** Pass the field's `GetID()`; only custom field views that render messages themselves call it. (Section 7)
- [ ] `AllowedMIMETypes`: a file that matches a declared type only through a generic sniffed name (binary data, zip, plain text, XML) needs one of the type's usual extensions (RU15) **Migration:** Uploads named with their format's extension are unaffected. To take any name, declare the generic type itself (`application/octet-stream`, `application/zip`, `text/plain`). (Section 7)
- [ ] A url-type text input (`URL()`, or `Type`/`TypeFn` set to url) refuses anything but an absolute http or https URL with a host (RU11). **Migration:** To allow other schemes, add `rules.URL("ftp", ...)` through `Rules` with `NoImplicitRules`. (Section 8)
- [ ] `validation.file_size_max` and `validation.directory_size_max` take a size string (RU4). **Migration:** An app catalogue overriding them must use `%s`; the new `ui.size.*` and `ui.number.decimal_separator` keys are translated in the nine built-in locales. (Section 8)

## Forms and fields (35)

- [ ] `WizardResolvable.Schema` panics at boot on a child that is not a wizard step (FM17). **Migration:** Wrap the fields in a `WizardStep(...)`; they were never rendered before. (Round 1)
- [ ] Removed `GetGridClasses`/`GetSpanClasses` from `CardConcrete` and `FieldSetConcrete` (FM18). **Migration:** Use `fieldUtil.BuildGridColsClass` / `fieldUtil.BuildColumnSpanAttrs`. (Round 1)
- [ ] An upload field's `FileRules` now apply: an upload that breaks them is refused (400). **Migration:** Check the rules on existing upload fields and drop any that were never meant to refuse. (Section 1)
- [ ] A value that does not fit its field's Go type is now a field validation failure (422, `validation.invalid_value`), not an error from the action/live lifecycle; a typed state hook's parse failure no longer fails the request. `FieldStateTypeConverter` errors are now `*fieldUtil.StateParseError`. **Migration:** Read the field's error instead of the request error; use `errors.As` (or `errors.Unwrap`) where code compared the converter's error directly. (Section 1)
- [ ] An edit form saves into the ID of the record it loaded (or `FillModel` returned) instead of the route ID parsed again; `core.SetID` tries `encoding.TextUnmarshaler` before its built-in kinds. **Migration:** None for route-loaded records; a custom `FillModel` must return the record the form edits. (Section 1)
- [ ] A read-only switch renders its checkbox `disabled`, with its value in the hidden input. **Migration:** None; CSS or scripts that expected an enabled read-only checkbox should use `[readonly]`, which it keeps. (Section 1)
- [ ] A native select starts with an empty option (labelled with its placeholder) when it is optional or its value is not an option; `bfield.ISelectNativeBlock` gains `HasOption`, `ShowsEmptyOption` and `GetPlaceholder`. **Migration:** Custom implementations of the interface embed `bfield.SelectNativeBlock`. Set `Required()` on a select that must not be cleared. (Section 1)
- [ ] An edited textarea value is stored with LF line breaks (browsers post CRLF in the multipart body). **Migration:** None unless code expects CRLF in stored values; code reading `r.FormValue` itself still gets CRLF. (Section 1)
- [ ] Upload fields have no default storage directory size limit (was 100 MB per path); a size or count limit of 0 is off. **Migration:** Set `StorageMaxDirSize(n)` to keep a per-path quota. (Section 1)
- [ ] Removing a stored file in the uploader no longer deletes it; it is deleted after a completed action if the record no longer references it. **Migration:** None; an action that stores through its own code keeps the file (S1-7). (Section 1)
- [ ] A refused repeater change answers "That change could not be applied." (`errors.form_state.change_refused`), and form state failures are written in the request's language. **Migration:** Tests or scripts matching the English reload message for refused changes should match the new key's text. (Section 1)
- [ ] `MaxFilenameLength` counts characters; the local driver shortens stored names past 255 bytes; a refused upload answers the limit's message. **Migration:** None. (Section 1)
- [ ] A hidden custom field or repeater renders nothing, and a hidden wizard step is left out of the step list. **Migration:** None. (Section 1)
- [ ] `LocalFileUploader.Load` serves only raster images, PDFs and plain text inline; other files download (`Content-Disposition: attachment`), all with `X-Content-Type-Options: nosniff`. **Migration:** Serve a file that must open in the browser from your own handler with your own headers. (Section 2)
- [ ] A create form on a route without a record parameter that stays after saving shows a fresh create form, not the saved values (owner decision Q8). **Migration:** To show the new record, redirect to its page from the form's action. (Section 2)
- [ ] On repeater rows loaded from the record, a shown key field (`ID`/`Id`, or what `GetID` reads) is read-only; a submission changing it is refused (owner decision Q9). **Migration:** To give a stored row a new key, remove it and add a new row. (Section 2)
- [ ] A hidden field, or one under a hidden or disabled layout, no longer fails a save (outside repeaters). **Migration:** None; a check that must hold whatever is shown belongs in the form's action or a visible field. (Section 3)
- [ ] The generated `ViewPage`, `CreatePage` and `EditPage` no longer change the form they are given. **Migration:** Regenerate `*_iridium.go` (`go generate`). Code that relied on `ViewPage(f)` disabling `f` should disable its own form. (Section 4)
- [ ] A disabled or read-only field in a repeater row runs its rules on save, and a failure refuses the save (422) as for an editable field. **Migration:** A row field that must never block a save should not carry rules its stored value can break (or keep it editable). (Section 4)
- [ ] The default upload paths are `./storage/files` and `./storage/tmp` (were `./test_files/storage` and `./test_files/tmp`). **Migration:** Set `RootFileStoragePath`/`RootFileTempStoragePath` to the old paths, or move the stored files. (Section 5)
- [ ] `types.Parse[time.Time]` also accepts RFC 3339; float parses refuse NaN and the infinities. **Migration:** None. (Section 5)
- [ ] A custom select keeps a stored value that is no longer an option and refuses it on save, like the native select (FM82, Q7) **Migration:** Forms whose options change under a stored value (dependent selects) now ask the user to pick again instead of clearing it silently. (Section 7)
- [ ] `FormConcrete.FooterActions` is removed (FM99) **Migration:** It was never rendered; put those actions in the form page's `HeaderActions`. (Section 7)
- [ ] A colour field refuses a value that isn't `#` and six hexadecimal digits (FM56). **Migration:** For another format (an input given `alpha` or `colorspace`), use `NoImplicitRules` and your own rule. (Section 8)
- [ ] Every layout's `Attributes` takes `templ.Attributes` and `AttributesFn` a callback returning it (FM102). **Migration:** A map literal still compiles; declare a callback's result as `templ.Attributes` (the old types never worked). (Section 8)
- [ ] Time-only values are stored on 0000-01-01 in the field's location instead of 0001-01-01 (FM47). **Migration:** Code comparing a stored time-only value's clock, or a `MinDate`/`MaxDate` written on year 1, works unchanged (bounds are compared as clocks); a report formatting the date part of a time-only column sees year 0. (Section 8)
- [ ] A date-only field (no `ShowTime`) stores the picked date at midnight UTC and shows a stored value as its calendar date whatever the zones, instead of converting between the app's and the field's zones (FM48). **Migration:** Format or compare date-only values in UTC (their year, month and day in UTC); give a field that holds an instant `ShowTime`. (Section 8)
- [ ] A text input has no default maximum length (FM61); `constants.TextMaxLength` is 0. **Migration:** Set `MaxLength(n)` where a limit is wanted. (Section 8)
- [ ] The form state's checkpoint payload is version 2 (FM78); version 1 is still read. `formstate.NewRecordItemID` is deprecated. **Migration:** Nothing for apps; during a rolling deploy a form opened on a newer instance asks to be reloaded on an older one. Code minting record item IDs uses `NewItemID` and `State.SetItemOrigin`. (Section 8)
- [ ] `form.AutoBindArrays` and form saves keep sparse indices at their positions instead of compacting them: `x[0]` and `x[2]` give `[val0, "", val2]`, and a position without a control keeps the record's value (FM106, the owner's 48bbe7c6). **Migration:** An app relying on compaction compacts the slice itself. (Section 8)
- [ ] A model from `FillModel` shows as it is on a create form too: its zero values are values, no longer "not filled in" (Q35) **Migration:** A create form that relied on a zero from `FillModel` giving way to the field's `DefaultValue` or placeholder: leave that field empty in the model (a nil pointer such as `*int`, or an empty string), or put the default in the returned model. (After the pause)
- [ ] Select and radio `MultipleFn` return the `[]string`-typed field, as `Multiple()` does (FM123). **Migration:** Typed callbacks set after `MultipleFn` (`AfterStateUpdated`, `DefaultValue`, `DefaultValueFn`) take `[]string`; a single-select render holds one element. Set typed callbacks after `MultipleFn`. (Docs rewrite)
- [ ] Fields on the positions of a slice (`Tags[0]`, `Tags[1]`, ...) save one element per declared position, empty when the field has no value; `form.AutoBindArrays` sizes each slice to its highest declared index (FM135). **Migration:** Nothing for most apps: switches left off now save `false` instead of shortening the slice. An app that relied on trailing unchanged positions being left out trims the slice itself. (Docs rewrite)
- [ ] `Set`, `SetArr` and the generated `Set[T]` return an error, and change nothing, for a value the target field can't hold (not its value type, refused by its model field, or unreadable by a time field); `Set[T]` writes a typed value in the target's format, a time in the target's zone (FM136). **Migration:** Handle `Set`'s error where it was ignored. A value that was stored and failed later (on the next render or save) now fails at the `Set`: write it in the target's type. Regenerate `*_iridium.go` for the new `Set[T]`. (Docs rewrite)
- [ ] A time-only value (`ShowTime().HideCalendar()`) is a clock on 0000-01-01 in UTC, in the model and in typed callbacks, instead of in the field's or the app's zone (FM143). **Migration:** Read a time-only value's clock (`t.Clock()`), not its zone; code that compared one with a time built in a zone builds the other in UTC (`time.Date(0, 1, 1, h, m, 0, 0, time.UTC)`). Stored values load as their clock either way. (Docs rewrite)

## Drivers (11)

- [ ] `IDriver.Delete` returns an error, deleting nothing, when a model has no ID or when it is given no (non-nil) model; the slice driver used to skip keyless models and accept an empty list. **Migration:** Skip the call when there is nothing to delete; check the error. (Section 2)
- [ ] The GORM driver's default filter, search and sort refuse a field through a relation (`User.Name`) with an error naming the custom query to register. **Migration:** Register `WithFilter`/`WithSearch`/`WithSort` for that field (these failed with a database error before). (Section 5)
- [ ] The slice driver's default filter matches whole values in the field's type instead of case-insensitive substrings. **Migration:** Register `WithFilter` with `strings.Contains`/`EqualFold` where a partial or case-insensitive match was wanted (text filters). (Section 5)
- [ ] Both drivers refuse a default filter on a field they can't compare (no such field, unexported, a time) with an error; the slice driver used to ignore it. A custom slice-driver filter no longer runs for a filter without values. **Migration:** Register `WithFilter` for filters that aren't plain model fields, and for time filters. (Section 5)
- [ ] The GORM driver compares a default filter's values in the field's type (a switch filter now matches a `bool` column; a value that isn't a number matches no row of a number column). **Migration:** None. (Section 5)
- [ ] The slice driver filters, searches and sorts a `driver.Valuer` field (`sql.NullString`, `sql.NullInt64`, ...) by the value it stores; both drivers refuse a default filter on `sql.NullTime` and types defined on it (`gorm.DeletedAt`). **Migration:** None for filters (they matched nothing before); register `WithFilter` for a nullable time filter. (Section 5)
- [ ] `NewGormDriver` no longer sets the database `gormdriver.Get` uses; `SetGlobalDB` called again with another database replaces it (and the drivers `Get` built). **Migration:** Call `gormdriver.SetGlobalDB(db)` before `Get` (it panicked without a database before too, unless some `NewGormDriver` had run first). (Section 5)
- [ ] The GORM driver's `Update` wraps `driver.ErrNotFound` for a record outside the scope; a scoped `Upsert` refuses a key that exists outside the scope (soft-deleted rows included) with `driver.ErrNotFound` instead of overwriting it, and refuses a model without a single primary key. **Migration:** Check `errors.Is(err, driver.ErrNotFound)`; an app that meant to move records between scopes with `Upsert`, or to upsert composite-key models through a scoped driver, must use an unscoped driver. (Section 5)
- [ ] The GORM driver's default search is `LOWER(col) LIKE LOWER(?) ESCAPE '!'`: `%` and `_` in the typed text match themselves, and non-text columns are cast to text. **Migration:** None; a search meant to use LIKE wildcards needs a custom `WithSearch`. (Section 5)
- [ ] `gormdriver.Get[T]()` returns a new driver on every call instead of one shared driver per model (D16). **Migration:** Configure the driver once (`WithGlobalQuery`, `WithFilter`, ...) and pass that driver to every resource, table and form that should share the configuration; a second `Get[T]()` no longer sees it. (Section 8)
- [ ] `driver.IFindByIDs` has a second method, `LookupDriver() IDriver[T]` (AC5, RV-26). **Migration:** A driver implementing `FindByIDs` itself returns itself from `LookupDriver`; a driver embedding a built-in driver and overriding `FindByID` is asked row by row unless it implements both. (Section 8)

## Sessions, auth and login (12)

- [ ] `ctx.User()`, `ctx.UserPtr()` and `session.FromCtx(ctx).User()` return no user for a session past its expiry, or whose lookup returns no user or another user. **Migration:** None for sessions made by `LoginUser`; a session an app builds itself needs `user_id` and an `expires_at` (Unix seconds, int64). (Section 2)
- [ ] The app refuses to start unless `AppKey` decodes to at least 32 bytes and `AppEncryptionKey` to exactly 32. **Migration:** Generate new keys (`openssl rand -base64 64` and `openssl rand -base64 32`); a new `AppKey` signs every user out once. (Section 2)
- [ ] `CookiePath` and `CookieDomain` now apply to every Iridium cookie (auth session, CSRF token, anonymous ID), not only the CSRF cookie. **Migration:** None unless they were set for the CSRF cookie alone. After the upgrade, a session cookie written with `Path=/` survives the first logout: rotate `AppKey` or wait out `SessionMaxAge`. (Section 2)
- [ ] Production HSTS is `max-age=31536000` instead of `max-age=31536000; includeSubDomains; preload`. **Migration:** Set `config.StrictTransportSecurity` to the old value to keep it. (Section 2)
- [ ] A page with `SkipAuth` (or `SkipAuth().SkipPanel()`) inside a resource or navigation group is served without the panel's auth (and panel) middleware, as a top-level page is. **Migration:** Remove `SkipAuth` from such a page if it must stay behind the login. (Section 4)
- [ ] An unset `AppEnv`, or any value but `development`, `dev`, `local` or `test`, runs with production settings: `Secure` session cookies, internal asserts off, HSTS, cached assets. `NewIridiumConfig` no longer sets `AppEnv`, and `IsProduction()` is true for every other value (new `IsDevelopment()`). **Migration:** Set `AppEnv` to `"development"` for local work (and in tests that rely on development behaviour). A deployment that set `AppEnv` to something like `"staging"` and relied on the relaxed settings must now set `CookieSecure` explicitly; internal asserts stay off outside development whatever `EnableInternalAsserts` says (Q3, superseded by Q10). (Section 5)
- [ ] Cookies are `Secure` outside development whatever the request's Host: plain HTTP to `localhost` or a loopback address no longer drops it. **Migration:** Set `AppEnv` to `"development"` for local work over plain HTTP (Chromium and Firefox accept the `Secure` cookie from `http://localhost` anyway; Safari doesn't), or set `CookieSecure` explicitly. (Section 5)
- [ ] `core/page/example`: `IPRateLimiter.BasicIPRateLimiter` no longer counts requests; failures are reserved with the new `Begin(r)` and its `done(failed)` (the example login form does this) **Migration:** A copied limiter used as plain middleware: call `Begin` before checking the password and `done(errors.Is(err, ErrInvalidCredentials))` after. (Section 6)
- [ ] `HashPassword` makes bcrypt cost 12 hashes instead of 14 (AU8). Older hashes still verify, but checking one takes longer than an unknown account, which shows by timing that the account exists. **Migration:** Implement `user.PasswordHashUpdater` on the user model so accounts are rehashed at their next sign-in, and reset dormant accounts' passwords if their existence must not show (docs/authentication.md). (Section 8)
- [ ] Outside development `LoginUser` answers `ErrTooManyAttempts` past its failure limits, and runs at most `GOMAXPROCS` password checks at once (AU8; development has neither, e55a9e6a). **Migration:** Set `config.LoginThrottle` to change the limits or `Disabled` to turn them off; behind a reverse proxy set `config.TrustedProxies`, or every client shares the proxy's address. Handle `ErrTooManyAttempts` on the login page. (Section 8)
- [ ] `core/page/example`: `IPRateLimiter`, `IPRateLimiterConfig`, `DefaultConfig`, `NewIPRateLimiter`, `NewDefaultIPRateLimiter`, `Begin` and `BasicIPRateLimiter` removed; `UserLoginPage` no longer adds a middleware (AU8: one limiter). **Migration:** Configure `config.LoginThrottle` (limits) and `config.TrustedProxies` (was `IPRateLimiterConfig.TrustedProxies`); a login form built on the example calls `LoginUser` and shows `errors.too_many_attempts` for `ErrTooManyAttempts`. (Section 8)
- [ ] Policies are called explicitly instead of by method name: `policy.Policy` is an interface (`Authorize(ctx, ability, args...) (auth.Response, bool)`), `CallPolicyMethod` is now `Check`, and `ValidatePolicyMethods` and `PolicyMethodNameGuard` are removed (AU13). **Migration:** Build each policy with `policy.For[Model]()` and name its abilities: `policy.RegisterTypedPolicy[Order](policy.For[Order]().Ability("view", p.View).Ability("delete", p.Delete))`. Each check takes `(context.CustomContext, *Order)` and returns `bool`; use `AbilityResponse` for an `auth.Response` or for arguments after the model. A `Before` or `After` method becomes `BeforeFn(p.Before)` or `AfterFn(p.After)`. (Docs rewrite)

## Network, middleware and SSE (10)

- [ ] A page's own route now runs its middleware and access checks first listed first, as the routes beneath it already did. **Migration:** Reverse the list if a page relied on the old order on its own route. (Section 1)
- [ ] `ErrorPages` answers an HTMX request's error in the response body (the client's error toast shows it) instead of a notification over SSE with an empty body. **Migration:** None; code that watched SSE for these notifications should read the response. (Section 2)
- [ ] `RecoveryMiddleware` aborts the connection when a panic comes after part of the response was sent, instead of appending its message to it. Its 500 no longer carries the HX-* and Content-Disposition headers the handler had set. **Migration:** None. (Section 2)
- [ ] `/static/assets/` no longer lists directories. **Migration:** None. (Section 2)
- [ ] `PersistAll` pings only its recipients' streams, not every client. **Migration:** None. (Section 2)
- [ ] CORS never allows the `"null"` origin or an empty one, even when listed. **Migration:** Serve the local tool from a real origin and list that. (Section 2)
- [ ] `SecurityHeadersMiddleware` sends its Content-Security-Policy only with `config.CSPMode` on (NW13) **Migration:** An app that mounted it without CSPMode had its Alpine components broken by the policy; nothing to do. An app that wants a policy without CSPMode writes its own middleware. (Section 7)
- [ ] The CSPMode policy has no `'strict-dynamic'`; script-src is `'self'` and the nonce (NW14, Q14) **Migration:** A registered script that injects a script from another site (a CDN loader) is now refused: self-host it through `asset.JS`, or send your own policy. (Section 7)
- [ ] Iridium's own assets are served with `Cache-Control: no-cache` and an ETag (A5). **Migration:** None. (Section 8)
- [ ] The request-context keys in `ctxkeys` (`Panel`, `PanelPath`, `User`, `Locale`, `CSRF`, `NonceKey`, `FEIDOverride`, `FEIDResolved`) are `ctxkeys.Key`, not `string` (NW11). **Migration:** Pass them to `context.WithValue`/`ctx.Value` as they are; a value stored under the plain text (e.g. "ir-user") no longer reaches Iridium; where a string is needed use `string(key)`; the CSRF session and cookie name is `ctxkeys.CSRFSession`. (Section 8)

## Panels, pages and navigation (9)

- [ ] Calling `CanAccess` (or `BasePage.AuthMiddleware`) more than once requires every check to pass instead of keeping only the last (PG2). **Migration:** Remove the earlier `CanAccess` you meant to override, or combine the predicates yourself. (Round 1)
- [ ] Page route parameter names keep their case and underscores (`{teamID}` no longer becomes `{teamid}`). **Migration:** Read route params by the name declared in the route. (Round 1)
- [ ] A page at `/` no longer answers unknown URLs beneath the panel. **Migration:** Register an explicit catch-all route if one was relied on. (Round 1)
- [ ] A denied page request answers with the translated 403 error page instead of `Redirect(403)` (PG1). **Migration:** None, unless a client parsed the old `Location` header. (Round 1)
- [ ] A panel path with a dot in it is a page: on a full navigation it is wrapped in the panel shell (HTML) and gets `Cache-Control: no-store` and `Vary: HX-Request`. An app's own dotted non-HTML panel route (`/admin/reports/export.csv`) is now buffered whole like other non-HTML panel routes. **Migration:** Set `Cache-Control` on such a response if it should be cached, or serve large downloads outside the panel. (Section 2)
- [ ] Sidebar entries with route parameters link with the request's values filled in; one the request cannot fill is left out (a leaf) or not linked. **Migration:** Mark such pages `NavigationHidden` if they should not show at all. (Section 4)
- [ ] The sidebar stops at 32 levels, and leaves out an element that repeats one of its ancestors (both logged). **Migration:** None. (Section 4)
- [ ] The sidebar's saved layout moved from the `navLayout` storage key to one key per panel path (L9) **Migration:** None; each user's saved sidebar position and size reset once. (Section 7)
- [ ] `resource.BaseResource` has no `Driver`, `DriverFn`, `GetDriver`, `GetTable` or `GetForm`, and `resource.IResource` asks for `GetSubPages` instead of `GetTable`, `GetForm` and `GetDriver`; none of them was read (PG18). **Migration:** Delete `.Driver(...)` and `.DriverFn(...)` from resources (the `make:resource` template wrote one). A resource `DriverFn` that scoped rows scoped nothing: give that `DriverFn` to each table and form of the model (AGENTS.md shows one function for both). (Docs rewrite)

## Boot, config, logging and CLI (7)

- [ ] `Serve` returns an `error` instead of calling `os.Exit` (S1, phase 1). **Migration:** `if err := app.Serve(mux); err != nil { log.Fatal(err) }` (Round 1)
- [ ] `i18n.SetDefaultLocale` (and so `Initialize`) keeps the translator's catalogue instead of resetting it to the built-in one, and the supported locales are the catalogue's. **Migration:** None, unless an app relied on `Initialize` discarding its `SetTranslator` catalogue. (Section 5)
- [ ] A logger message without arguments is passed to an `ILogger` as `"%s"` and the message. **Migration:** A custom `ILogger` must format `msg` with `args` (as the built-in one does). (Section 5)
- [ ] `make:resource` generates `<Model>Resource(d driver.IDriver[M])` and `List/View/Create/Edit(d)` pages (the old output never compiled) **Migration:** Pass the resource's driver, for example `gormdriver.Get[M]()`. (Section 6)
- [ ] The alias generator's `-type` is required, `-group` and `-templates` are exclusive, and unknown names are errors **Migration:** `go:generate` lines passing a nonexistent group or template name fix the name. (Section 6)
- [ ] `iridium short` removed **Migration:** None (it printed "short called"). (Section 6)
- [ ] Outside development, `Serve` fails when the configured port is in use instead of moving to the next free one (S4). **Migration:** Free the port, or set `AppEnv` to a development value for local work where the fallback is wanted. (Section 8)

## Browser and views (3)

- [ ] The Button block renders `type="button"` unless the app sets a type (AC14) **Migration:** A submit button an app builds from the Button block (for example a form's `SubmitButtonComponent`) no longer submits until it sets its type: `SetAttributes(map[string]any{"type": "submit"})`. (Section 7)
- [ ] The shell renders its own `htmx-config` meta first in the head, and htmx reads only the first one (BR11) **Migration:** An app's own `htmx-config` meta (through `RootTags` or a head hook) is ignored: set `htmx.config` options from a registered script instead (`asset.JS`). (Section 7)
- [ ] An element that gains or loses `x-data` between renders is replaced by htmx's morph instead of morphed (BR14). **Migration:** None for Iridium's views. A custom view that adds or removes `x-data` around an input loses that input's focus and typed text on a live update: keep `x-data` on both renders (docs/assets.md, BR15). (Section 9)
