package actions_test

import (
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"testing"

	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/table/tableactions"
)

type pageAction = actions.ActionResolvable[*ctxpanel.PanelPage, *ctxpanel.PanelPage, urlActionCity]

// confirmation is what a button asks before it runs.
type confirmation struct{ title, message, button string }

func confirmationOf(concrete actions.IActionConcrete) confirmation {
	attributes := concrete.GetButtonBlock().GetAttributes()
	text := func(name string) string {
		value, _ := attributes[name].(string)
		return value
	}
	return confirmation{text("hx-confirm-title"), text("hx-confirm"), text("hx-confirm-button")}
}

// A confirmation said "Please confirm" and "Continue" whatever it was about to
// do. Its title asks the action's label and its button repeats it, as the
// reader's language asks; a text the app sets wins on its own.
func TestAConfirmationNamesItsAction(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	const ask = "Are you sure you want to continue?"
	remove := func() *pageAction {
		return headerAction("delete").Label("Delete").RequiresConfirmation().
			Callback(func(*ctxpanel.PanelPage) error { return nil })
	}
	text := func(value string) func(*ctxpanel.PanelPage) (string, error) {
		return func(*ctxpanel.PanelPage) (string, error) { return value, nil }
	}
	for name, c := range map[string]struct {
		action *pageAction
		want   confirmation
	}{
		"label":            {remove(), confirmation{"Delete?", ask, "Delete"}},
		"label per page":   {remove().LabelFn(text("Archive")), confirmation{"Archive?", ask, "Archive"}},
		"icon and tooltip": {remove().Label("").Tooltip("Delete city"), confirmation{"Delete city?", ask, "Delete city"}},
		"icon alone":       {remove().Label(""), confirmation{"Please confirm", ask, ""}},
		// A tooltip that explains the action was the dialog's title and button.
		"icon and explanation": {remove().Label("").Tooltip("Delete the city. Its people stay in the directory."), confirmation{"Please confirm", ask, ""}},
		"icon with a name": {remove().Label("").Tooltip("Delete the city. Its people stay in the directory.").
			Attributes(map[string]any{"aria-label": "Delete city"}), confirmation{"Delete city?", ask, "Delete city"}},
		"own title":   {remove().ConfirmationTitle("Remove Edmonton"), confirmation{"Remove Edmonton", ask, "Delete"}},
		"own message": {remove().ConfirmationMessage("It can't be undone."), confirmation{"Delete?", "It can't be undone.", "Delete"}},
		"own button":  {remove().ConfirmationButtonLabel("Yes, delete it"), confirmation{"Delete?", ask, "Yes, delete it"}},
		"own, per page": {remove().ConfirmationTitleFn(text("Title")).ConfirmationMessageFn(text("Message")).ConfirmationButtonLabelFn(text("Button")),
			confirmation{"Title", "Message", "Button"}},
		"icon with its own button": {remove().Label("").ConfirmationButtonLabel("Yes"), confirmation{"Please confirm", ask, "Yes"}},
		"copy":                     {remove().ConfirmationButtonLabel("Yes").Copy().(*pageAction), confirmation{"Delete?", ask, "Yes"}},
		"not asked":                {remove().RequiresConfirmation(false), confirmation{}},
	} {
		if got := confirmationOf(c.action.Resolve(urlActionPage())); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
	}

	for locale, want := range map[string]confirmation{
		"fr": {"Supprimer\u00a0?", "Voulez-vous vraiment continuer ?", "Supprimer"},
		"es": {"¿Eliminar?", "¿Seguro que desea continuar?", "Eliminar"},
		"ja": {"「削除」を実行しますか？", "続行してもよろしいですか？", "削除"},
		"zh": {"要执行“删除”吗？", "要继续吗？", "删除"},
		"ar": {"حذف؟", "هل تريد المتابعة؟", "حذف"},
	} {
		request := httptest.NewRequest(http.MethodGet, "/cities", nil)
		request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.Locale, locale))
		page := &ctxpanel.PanelPage{Context: ctxbase.NewContext(request, httptest.NewRecorder())}
		if got := confirmationOf(remove().Label(want.button).Resolve(page)); got != want {
			t.Errorf("%s: %+v, want %+v", locale, got, want)
		}
	}
}

// Every kind of action names itself, and a bulk action's message is the one
// the table writes for the rows it has selected, unless the app gives it one.
func TestATablesConfirmationsNameTheirActions(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	table := tableActionContext()
	row := &ctxtable.TableRowAction[urlActionCity]{Context: table.Context, Model: &urlActionCity{ID: 1}}
	const ask = "Are you sure you want to continue?"
	onRow := func(*ctxtable.TableRowAction[urlActionCity]) error { return nil }
	want := confirmation{"Delete?", ask, "Delete"}
	for name, got := range map[string]actions.IActionConcrete{
		"row": tableactions.NewRowAction[urlActionCity]("delete").Label("Delete").RequiresConfirmation().Callback(onRow).Resolve(row),
		"row menu": actions.NewMenuAction[*ctxtable.TableRowAction[urlActionCity], urlActionCity]("delete").Label("Delete").RequiresConfirmation().
			Callback(onRow).Resolve(row),
		"header": tableactions.NewHeaderAction[urlActionCity]("delete").Label("Delete").RequiresConfirmation().
			Callback(func(*ctxtable.Table[urlActionCity]) error { return nil }).Resolve(table),
	} {
		if asked := confirmationOf(got); asked != want {
			t.Errorf("%s: %+v, want %+v", name, asked, want)
		}
	}
	menu := actions.NewMenuAction[*ctxtable.TableRowAction[urlActionCity], urlActionCity]("delete").Label("Delete").RequiresConfirmation().
		ConfirmationButtonLabelFn(func(*ctxtable.TableRowAction[urlActionCity]) (string, error) { return "Yes", nil }).Callback(onRow)
	if got := confirmationOf(menu.Resolve(row)).button; got != "Yes" {
		t.Errorf("a menu item's own button reads %q, want Yes", got)
	}

	bulk := func() *tableactions.BulkAction[urlActionCity] {
		return tableactions.NewBulkAction[urlActionCity]("delete").Label("Delete").RequiresConfirmation().
			Callback(func(*ctxtable.TableBulkAction[urlActionCity]) error { return nil })
	}
	for name, c := range map[string]struct {
		action *tableactions.BulkAction[urlActionCity]
		want   confirmation
		bound  bool
	}{
		"bulk":              {bulk(), want, true},
		"bulk, own title":   {bulk().ConfirmationTitle("Delete these cities?"), confirmation{"Delete these cities?", ask, "Delete"}, true},
		"bulk, own message": {bulk().ConfirmationMessage("It can't be undone."), confirmation{"Delete?", "It can't be undone.", "Delete"}, false},
		"bulk, own attribute": {bulk().Attributes(map[string]any{"hx-confirm": "It can't be undone."}),
			confirmation{"Delete?", "It can't be undone.", "Delete"}, false},
		"bulk, not asked": {bulk().RequiresConfirmation(false), confirmation{}, false},
	} {
		concrete := c.action.Resolve(table)
		if got := confirmationOf(concrete); got != c.want {
			t.Errorf("%s: %+v, want %+v", name, got, c.want)
		}
		if _, bound := concrete.GetButtonBlock().GetAttributes()[":hx-confirm"]; bound != c.bound {
			t.Errorf("%s: the message is the table's: %t, want %t", name, bound, c.bound)
		}
	}
}
