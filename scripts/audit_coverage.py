# Regenerates AUDIT_COVERAGE.md from the file tree. Run from the repo root:
#   python3 scripts/audit_coverage.py
# Update the `read` / `other` maps below as review coverage grows.
import os, re, collections
ROOT='.'
F='Full'; P='Partial'; G='Grep only'
read = {
 # drivers
 'core/interfaces.go': (F,''), 'core/driver/interfaces.go': (F,''), 'core/driver/helpers.go': (F,''), 'core/driver/resolvable.go': (F,''),
 'core/driver/slicedriver/driver.go': (F,''), 'core/driver/slicedriver/interface.go': (F,''),
 'core/driver/gormdriver/driver.go': (P,'FindByID, Update; Query filter/search/sort/pagination building, getNestedFieldValue'),
 'core/driver/drivertest/suite.go': (P,'FindByID tests'),
 # tools / collections / net / logger / config
 'core/tools/strings.go': (F,''), 'core/tools/contrast.go': (F,''), 'core/tools/resolver.go': (P,'Resolvable.Get'),
 'core/collections/cow.go': (F,''), 'core/collections/ordered_map.go': (P,'constructors, Set/Get/Items/Delete/DeepCopy'),
 'core/net/errors.go': (F,''), 'core/logger/logging.go': (F,''),
 'config/config.go': (P,'defaults, SetIridiumConfig, IsProduction, GetCookieSecure'),
 # request / helpers / middleware / sse
 'network/request/table_request.go': (F,''), 'network/helpers/utils.go': (F,''), 'network/helpers/form.go': (F,''),
 'network/middleware/panic_catch.go': (F,''), 'network/middleware/compression.go': (F,''), 'network/middleware/require_authentication.go': (F,''),
 'network/middleware/spa.go': (G,'panel lookup only'),
 'network/sse/sse.go': (F,''),
 # tables
 'core/table/table_resolvers.go': (F,''), 'core/table/table_pagination.go': (F,''), 'core/table/table_footer.go': (F,''),
 'core/table/table_row.go': (F,''), 'core/table/table_concrete.go': (F,''), 'core/table/table.go': (F,''), 'core/table/table_resolvable.go': (F,''),
 'core/table/table_state.go': (P,'applyTableRequestLifecycle'),
 'core/table/table_definition.go': (P,'NewTable, Driver/DriverFn, actionModelDriver, Header/Bulk/Grouped/RowActions, Filters, Click* helpers'),
 'core/table/table_instance.go': (P,'Component'),
 'core/table/action/table_actions.go': (F,''), 'core/table/action/row_grouped_actions_resolvers.go': (F,''),
 'core/table/action/row_grouped_actions_resolvable.go': (P,'struct, constructor, setters, Resolve'),
 'core/table/column/column_instance.go': (P,'cell attribute merge'),
 'core/table/column/components/select_column_resolvable.go': (F,'hand-written part; generated builders skimmed'),
 'core/table/column/components/select_column_resolvers.go': (F,''),
 'core/table/filter/time_filter_concrete.go': (F,''), 'core/table/filter/tab_filter_concrete.go': (F,''), 'core/table/filter/filter_field_resolvable.go': (F,''),
 'core/table/filter/switch_filter_concrete.go': (P,'Component'), 'core/table/filter/text_filter_concrete.go': (P,'Component'), 'core/table/filter/select_filter_concrete.go': (P,'Component'),
 'core/table/filter/switch_filter_resolvable.go': (P,'Resolve'), 'core/table/filter/tab_filter_resolvable.go': (P,'Resolve'), 'core/table/filter/select_filter_resolvable.go': (P,'Resolve'),
 'core/table/filter/text_filter_resolvable.go': (P,'Resolve'), 'core/table/filter/time_filter_resolvable.go': (P,'Resolve'),
 # actions
 'core/action/actions/action_resolvers.go': (F,''), 'core/action/actions/action_routing.go': (F,''),
 'core/action/actions/action_resolvable.go': (P,'constructors, Callback/Can/registration, ModalForm, Copy'),
 'core/action/actions/menu_action_resolvable.go': (P,'constructor, Copy, Callback'),
 # bootstrap
 'bootstrap/registry.go': (P,'static/named view registration, RegisterAction, context factories, typed view resolution, Must* fallbacks'),
 'bootstrap/auth/gate/gates.go': (F,''), 'bootstrap/auth/policy/policies.go': (P,'registry, lookup'),
 # notifications / panel / pages / resource
 'core/notification/slicestore/store.go': (F,''),
 'core/notification/notification.go': (P,'New, Send, Notify, NotifyTo'), 'core/notification/notify.go': (P,'generateNotifyCmd'),
 'core/panel/persisted_notifications.go': (F,''), 'core/panel/panel_resolvable.go': (P,'nav top menu attribute merge'),
 'core/page/base_page.go': (P,'AuthMiddleware'),
 'core/page/panel/resolvers.go': (P,'record/form/custom/table page resolvers, resolveBasePanelPage, buildPageTabs'),
 'core/page/panel/panel_form_record_page.go': (P,'constructor, CanAccess, Slug'),
 'core/page/panel/IPanel/interface.go': (P,'ResolveNavElementConcrete, ResolvePageTabConcrete, RegisterNavResolvers'),
 'core/resource/resource.go': (P,'NewResource, GetNavigationDestination, Pages'),
 'core/routes/types.go': (F,''), 'core/routes/util.go': (F,''),
 # context
 'core/context/context.go': (P,'User/UserPtr, HXRedirect, Reload, AppendHXTrigger'),
 'core/context/ctxForm/form_submit.go': (P,'Halt, Record, Save, constructors'), 'core/context/ctxForm/field.go': (P,'Get/Set helpers'),
 'core/context/ctxTable/table_bulk_action.go': (F,''),
 # forms
 'core/form/form_net.go': (F,''), 'core/form/decoder.go': (F,''), 'core/form/file_net.go': (F,''), 'core/form/halt.go': (F,''),
 'core/form/form_resolvers.go': (P,'context factory, fill/live/action resolvers'),
 'core/form/form_resolvable.go': (P,'constructor, routes, ResolveSlugs, resolvers'),
 'core/form/lifecycle.go': (P,'CanonicalizeBrowserState, halt, AutoBindArrays, array grouping, live lifecycle, createFieldLevelContext, resolveNodes, currentFormModel, syncDisplayValues, FillState tracking'),
 'core/form/form_state_transport.go': (P,'switch normalization, submission policy, browser value helpers, attachFormState'),
 'core/formstate/submission_meta.go': (F,''),
 'core/formstate/checkpoint.go': (P,'failures, header parse, Open, decodeState'),
 'core/formstate/checkpoint_payload.go': (P,'identity decode'),
 # fields
 'core/field/components/select_resolvers.go': (P,'select resolver, search resolver, option helpers'),
 'core/field/components/select_resolvable.go': (P,'constructor, options setters, SearchResultsUsing'),
 'core/field/components/time_resolvable.go': (P,'timezone/location, state parameters, ParseState'),
 'core/field/components/time_concrete.go': (P,'Timezone/Location, Visible'),
 'core/field/components/time_resolvers.go': (P,'live attributes'),
 'core/field/components/input_resolvable.go': (P,'Number/Integer, MinValue/MaxValue, LiveFn'),
 'core/field/components/input_concrete.go': (P,'GenerateImplicitRules'),
 'core/field/components/file_upload_resolvers.go': (P,'live attributes'),
 'core/field/attributes/live.go': (F,''),
 'core/field/base_form_field_resolvable.go': (P,'CanRunLiveCallback'),
 'core/field/fieldUtil/columns.go': (F,''),
 'core/blocks/bfield/select_resolvable.go': (G,'default label callback'),
 # rules
 'core/rules/helpers.go': (F,''), 'core/rules/numbers.go': (P,'Numeric, Integer, Decimals, NumberBetween, comparators, Step'),
 'core/rules/strings.go': (G,'regex compile paths'),
 # server / layout / assets / files / widgets
 'core/iridium/iridium.go': (F,''), 'core/iridium/app.go': (F,''),
 'core/layout/menu/config.go': (F,''), 'core/layout/menu/menu_concrete.go': (F,''), 'core/layout/menu/menu_resolvable.go': (F,''),
 'core/layout/navigation/interfaces.go': (F,''), 'core/layout/navigation/nav_bar.go': (F,''), 'core/layout/navigation/nav_link.go': (F,''),
 'core/layout/navigation/nav_link_group.go': (F,''), 'core/layout/navigation/nav_top_menu.go': (F,''),
 'core/asset/asset.go': (F,''), 'core/asset/head.go': (F,''), 'core/asset/registry.go': (F,''),
 'core/files/interfaces.go': (F,''), 'core/files/local_file_upload.go': (G,'function list'),
 'core/widget/table/table_widget_resolvers.go': (F,''),
 'i18n/translator.go': (P,'catalog, T, Error, translate, locale resolution, supportedLocale'),
 # layouts section (2026-09-25)
 'core/field/layout/card_concrete.go': (F,''), 'core/field/layout/card_resolvers.go': (F,''), 'core/field/layout/card_resolvable.go': (F,'hand-written part'),
 'core/field/layout/fieldset_concrete.go': (F,''), 'core/field/layout/fieldset_resolvers.go': (F,''), 'core/field/layout/fieldset_resolvable.go': (F,'hand-written part'),
 'core/field/layout/grid_concrete.go': (F,''), 'core/field/layout/grid_resolver.go': (F,''), 'core/field/layout/grid_resolvable.go': (F,'hand-written part'),
 'core/field/layout/repeater/repeater_resolvable.go': (F,'hand-written part'), 'core/field/layout/repeater/repeater_resolvers.go': (F,''),
 'core/field/layout/repeater/repeater_concrete.go': (F,''), 'core/field/layout/repeater/repeater_card_concrete.go': (F,''),
 'core/field/layout/repeater/repeater_card_resolvable.go': (F,''), 'core/field/layout/repeater/repeater_card_resolvers.go': (F,''),
 'core/field/layout/tabs/tab_resolvers.go': (G,'resolver shape'),
 'core/field/layout/wizard/wizard_resolvable.go': (F,'hand-written part'), 'core/field/layout/wizard/wizard_resolvers.go': (F,''),
 'core/field/layout/wizard/wizard_step_resolvable.go': (G,'builders'),
 'core/field/fieldUtil/model_path.go': (F,''),
 'core/formstate/state.go': (P,'Initialize, validatePath, collection add/remove/reorder entry points'),
 # read during the cross-cutting sweeps (2026-09-25)
 'core/field/base_field_resolvers.go': (P,'base field resolver, lookupFieldValue'),
 'core/field/base_field_resolvable.go': (P,'struct, constructor defaults, Copy'),
 'core/field/base_form_field_resolver.go': (F,''),
 'core/field/base_form_field_layout_resolvers.go': (F,''),
 'core/field/base_form_field_layout_resolvable.go': (P,'SetSchemaArr, SetSchemaMap, GetFields, Resolve'),
 'core/field/base_form_field_layout_concrete.go': (P,'field accessors'),
 'core/field/rule_adapt.go': (F,''),
 'core/field/layout/tabs/tab_container_concrete.go': (F,''),
 'core/field/layout/tabs/tab_concrete.go': (F,''),
 'core/field/layout/tabs/tab_container_resolvers.go': (F,''),
 'core/field/layout/tabs/tab_container_resolvable.go': (F,'hand-written part'),
 'core/field/layout/tabs/tab_resolvable.go': (F,'hand-written part'),
 'core/field/layout/wizard/wizard_concrete.go': (F,''),
 'core/field/components/select_concrete.go': (P,'constructor, Options, DefaultValue'),
 'core/field/components/time_concrete.go': (P,'Timezone/Location, Visible'),
 'core/field/components/file_upload_resolvers.go': (P,'live attributes, initial files'),
 'core/field/components/time_resolvers.go': (P,'resolver, live attributes'),
 'core/field/components/radio_resolvers.go': (P,'option maps'),
 'core/form/node.go': (F,''), 'core/form/root.go': (F,''),
 'core/form/form_definition_resolvable.go': (P,'Schema, FillModel'),
 'core/context/helper/helper.go': (F,''),
 'core/context/ctxForm/field.go': (P,'struct, ParseState, SerializeState, GetTyped'),
 'core/rules/types.go': (P,'CustomRule.Validate'),
 'core/types/value.go': (P,'Parse, parseReflection, parseSingleReflect'),
 'core/internal/routeparam/routeparam.go': (F,''),
 'core/internal/recordlookup/recordlookup.go': (F,''),
 'core/files/janitor.go': (F,''),
 'core/security/csp/csp.go': (P,'WithHTMXNonce, withNonce'),
 'core/blocks/bfield/time_concrete.go': (P,'GetCustomConfig'),
 'core/blocks/bfield/select_concrete.go': (P,'constructor, contextFor'),
 'core/attributes/action.go': (F,''),
 'core/table/column/components/text_column_instance.go': (F,''),
 'core/table/filter/tab_filter_resolvable.go': (P,'Resolve'),
 'core/widget/base_widget.go': (F,''), 'core/widget/widget_concrete.go': (F,''),
 'core/widget/widget_resolvable.go': (F,'hand-written part'), 'core/widget/widget_resolvers.go': (F,''),
 'core/widget/unavailable.go': (F,''),
 'core/widget/table/table_widget_resolvable.go': (F,'hand-written part'),
 'core/widget/form/form_widget_resolvable.go': (F,'hand-written part'), 'core/widget/form/form_widget_resolver.go': (F,''),
 'core/widget/form/form_widget_instance.go': (F,''),
 'core/page/panel/panel_page_resolvable.go': (P,'sub-page tabs, Resolve'),
 'bootstrap/batch/register_once.go': (F,''),
 'bootstrap/views/defaults/defaults.go': (F,''), 'bootstrap/views/defaults/widgets.go': (F,''),
 'bootstrap/views/defaults/hooks/hooks.go': (F,''),
 'network/http.go': (G,'embedded FS assert'),
}
other = {
 'static/js/components/table.js': (P,'state init/restore, table reload, pagination keyboard, reconcile'),
 'static/js/components/notifications.js': (P,'handleNotify, showToast'),
 'static/js/components/confirm_dialog.js': (P,'form confirmation handler'),
 'static/js/iridium.core.js': (P,'htmx error toasts'),
 'view/core/table/paginator.templ': (F,''),
 'view/core/field/layout/tab_container.templ': (F,''),
 'view/core/field/layout/card.templ': (F,''), 'view/core/field/layout/fieldset.templ': (F,''),
 'view/core/field/layout/grid.templ': (F,''), 'view/core/field/layout/tab.templ': (F,''),
 'view/core/field/layout/repeater.templ': (F,''), 'view/core/field/layout/repeater_card.templ': (F,''),
 'static/js/components/wizard.js': (F,''), 'static/js/components/form_card.js': (F,''),
 'static/js/components/tab_button.js': (P,'validation reveal'), 'static/js/components/validation_message.js': (F,''),
 'static/js/components/layouts/repeater.js': (F,''),
 'static/js/components/form_state.js': (P,'command queue, request failure/accept handling, pending dispatch'),
 'view/core/field/layout/wizard.templ': (F,''), 'view/core/field/layout/wizard_step.templ': (F,''),
 'view/core/widgets/form_widget.templ': (F,''),
 'view/root/page/panel_page.templ': (P,'header/footer widgets'),
 'view/blocks/fields/radio.templ': (P,'read-only attributes'),
 'view/blocks/fields/field_wrapper.templ': (P,'ValidationMessages'),
}
SKIP_DIRS=('/node_modules','/.git','/.claude','/.worktrees','/test_files','/static/assets')
def go_files():
    out=[]
    for d,_,fs in os.walk(ROOT):
        if any(x in d for x in SKIP_DIRS): continue
        for f in fs:
            if f.endswith('.go') and not f.endswith('_test.go') and not f.endswith('_templ.go'):
                p=os.path.relpath(os.path.join(d,f),ROOT)
                out.append(p)
    return sorted(out)
files=go_files()
existing=set(files)
missing=[k for k in read if k not in existing]
lines={}; gen={}
for p in files:
    txt=open(p,errors='ignore').read()
    lines[p]=txt.count('\n')
    m=txt.find('GENERATED METHODS - DO NOT EDIT')
    gen[p]= (m>=0)
tot=collections.Counter()
for p in files:
    st=read.get(p,('Not read',''))[0]; tot[st]+=lines[p]
by_pkg=collections.OrderedDict()
for p in files: by_pkg.setdefault(os.path.dirname(p),[]).append(p)
o=[]
o.append('# Iridium-core Audit Coverage Ledger\n')
o.append('What the hardening audit (`AUDIT.md`) has actually read, file by file, so later passes can reach full coverage.')
o.append('Generated by `python3 scripts/audit_coverage.py` from the file tree; update the read-map in that script as coverage grows.\n')
o.append('Status: **Full** — every hand-written line read · **Partial** — only the listed functions read · **Grep only** — searched for risky patterns, not read · **Not read**.')
o.append('Scope: non-test `.go` files, excluding `*_templ.go` (generated from `.templ`). "Gen" marks files that contain a `GENERATED METHODS` builder section (produced by `tools/generate_builders`; review the generator instead of each copy).\n')
o.append('Behavioural coverage beyond reading: fuzzing of `core/formstate` parsers; HTTP-level probes of form fill/live/action routes, repeater structural commands, table actions and table pagination; `go test -race ./...`.\n')
o.append('Pattern coverage beyond reading: the cross-cutting sweeps X1–X19 in `AUDIT.md` searched **every** non-test Go file (and templ views where relevant) for each bug pattern found so far. A file marked Not read here has still been checked for those patterns.\n')
o.append('## Totals (lines of non-test Go)\n')
o.append('Partial counts the whole file, so it overstates how much was read; treat it as "touched".\n')
o.append('| Status | Lines | Share |'); o.append('|---|---|---|')
allsum=sum(tot.values())
for st in ('Full','Partial','Grep only','Not read'):
    o.append(f'| {st} | {tot[st]} | {100*tot[st]/allsum:.0f}% |')
o.append(f'| **Total** | {allsum} | |\n')
o.append('## By package\n')
for pkg,ps in by_pkg.items():
    pl=sum(lines[p] for p in ps)
    stats=collections.Counter(read.get(p,('Not read',''))[0] for p in ps)
    if len(stats)==1: pstat=list(stats)[0]
    else: pstat='Mixed'
    o.append(f'### `{pkg}/` — {pl} lines — {pstat}\n')
    o.append('| File | Lines | Gen | Status | Read |'); o.append('|---|---|---|---|---|')
    for p in ps:
        st,note=read.get(p,('Not read',''))
        o.append(f'| {os.path.basename(p)} | {lines[p]} | {"yes" if gen[p] else ""} | {st} | {note} |')
    o.append('')
o.append('## Non-Go sources\n')
o.append('Every `.templ` view and every hand-written `static/js` file (the built bundle in `static/assets` is excluded).\n')
def src_files(base, ext):
    out=[]
    for d,_,fs in os.walk(base):
        if any(x in d for x in SKIP_DIRS) or d.endswith('/assets'): continue
        for f in fs:
            if f.endswith(ext): out.append(os.path.relpath(os.path.join(d,f),ROOT))
    return sorted(out)
nongo=src_files('view','.templ')+src_files('static/js','.js')
missing+= [k for k in other if k not in set(nongo)]
ntot=collections.defaultdict(collections.Counter)
nlines={}
for p in nongo:
    nlines[p]=open(p,errors='ignore').read().count('\n')
    kind='templ' if p.endswith('.templ') else 'js'
    ntot[kind][other.get(p,('Not read',''))[0]]+=nlines[p]
o.append('| Kind | Full | Partial | Grep only | Not read | Total lines |'); o.append('|---|---|---|---|---|---|')
for kind,label in (('templ','`view/**/*.templ`'),('js','`static/js/**/*.js`')):
    c=ntot[kind]; t=sum(c.values())
    o.append(f"| {label} | {c['Full']} | {c['Partial']} | {c['Grep only']} | {c['Not read']} | {t} |")
o.append('')
o.append('| File | Lines | Status | Read |'); o.append('|---|---|---|---|')
for p in nongo:
    st,note=other.get(p,('Not read',''))
    o.append(f'| {p} | {nlines[p]} | {st} | {note} |')
o.append('')
open('AUDIT_COVERAGE.md','w').write('\n'.join(o)+'\n')
print('missing mappings:', missing)
print(tot, allsum)
