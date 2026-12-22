package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"sort"
	"strings"
	"text/template"

	"github.com/goiridium/iridium/internal/cmd/genbuilders/templates"
	"github.com/goiridium/iridium/internal/cmd/genbuilders/templates/rules"
)

// Config for each field type that needs generated methods
type FieldConfig struct {
	Name         string // e.g., "Input", "Select", "Textarea"
	FilePath     string // Path to the file to update
	TemplateType string
	Option1      string
	Option2      string
	Option3      string
	RuleGroups   []string // e.g., []string{"general", "bool"}
	ExcludeRules []string // e.g., []string{"AcceptedIf"}
	// ExcludeBuilders omits specific shared builders from the concrete form
	// field block. Use it when a component hand-writes a richer variant of a
	// generated builder (e.g. Select's DefaultValue resolves option labels).
	ExcludeBuilders []string
	// RuleTypeParams overrides the default [T] receiver used by rule
	// templates. Inline field columns carry driver query type parameters too.
	RuleTypeParams string
	// RuleFieldPrefix forwards generated rule storage to a composed field while
	// keeping the outer builder's fluent return type.
	RuleFieldPrefix string
	// NavContext is the user-facing context type of the generated Navigation*/
	// PageTab* Fn variants. Navigation metadata is resolved per user (not per
	// record), so this is always *ctxpanel.PanelPage even for record pages,
	// whose other Fn variants (TitleFn etc.) use their natural Option1 context.
	NavContext string
	// StateCheck is the type a form field's state must read as for ctx.Set to
	// take a value ("bool" for a switch). Empty for a field that takes any
	// text, or that writes its own CheckValueState.
	StateCheck string
	// State is the type the field's typed state builders read its state as,
	// when it isn't a string: "bool" for a switch.
	State string
}

// NaturalState is the type a form field's typed state builders (DefaultValue,
// AfterStateUpdated, ...) read its state as: a string, unless State says
// otherwise. Each has an As twin, a generic method that reads the state as
// the type its argument names.
func (c FieldConfig) NaturalState() string {
	if c.State != "" {
		return c.State
	}
	return "string"
}

// ExcludedBuilder reports whether the named shared builder method should be
// omitted from a concrete component's generated block. Usable directly from
// templates: {{if not .ExcludedBuilder "DefaultValue"}}.
func (c FieldConfig) ExcludedBuilder(name string) bool {
	for _, e := range c.ExcludeBuilders {
		if e == name {
			return true
		}
	}
	return false
}

// templates map holds all parsed templates, keyed by their constant.
var templateMap = map[string]*template.Template{
	TemplateResolvableFormFields:   template.Must(template.New("resolvable_form_fields").Parse(templates.ResolvableFormFieldsTemplate)),
	TemplateConcreteFormFields:     template.Must(template.New("concrete_form_fields").Parse(templates.ConcreteFormFieldsTemplate)),
	TemplateConcreteFormBuilders:   template.Must(template.New("concrete_form_builders").Parse(templates.ConcreteFormFieldsBuildersTemplate)),
	TemplateResolvableFormLayouts:  template.Must(template.New("resolvable_form_layouts").Parse(templates.ResolvableFormLayoutsTemplate)),
	TemplateResolvableTableColumns: template.Must(template.New("resolvable_table_columns").Parse(templates.ResolvableTableColumnsTemplate)),
	TemplatePanelPages:             template.Must(template.New("template_panel_pages").Parse(templates.PanelPages)),
	TemplateTableFilters:           template.Must(template.New("template_table_filters").Parse(templates.TableFilters)),
	TemplateWidgets:                template.Must(template.New("template_widgets").Parse(templates.Widgets)),
	TemplateDisplayFields:          template.Must(template.New("resolvable_display_fields").Parse(templates.ResolvableDisplayFieldsTemplate)),
}

const (
	TemplateResolvableFormFields   = "resolvable_form_fields"
	TemplateConcreteFormFields     = "concrete_form_fields"
	TemplateConcreteFormBuilders   = "concrete_form_builders"
	TemplateResolvableFormLayouts  = "resolvable_form_layouts"
	TemplateResolvableTableColumns = "resolvable_table_columns"
	TemplatePanelPages             = "template_panel_pages"
	TemplateTableFilters           = "template_table_filters"
	TemplateWidgets                = "template_widgets"
	TemplateDisplayFields          = "resolvable_display_fields"
)

const (
	startMarker = "// GENERATED METHODS - DO NOT EDIT MANUALLY"
	endMarker   = "// END GENERATED METHODS"
)

// This command is used to generate shared methods for certain types like Inputs, Grids, Columns etc.
// Since Iridium uses a builder pattern for configuring these components, we need to re-create the following methods
// multiple times across different base classes (there's no PHP traits with self to make this easy for example).
// These methods are unique to the targeted class, they're shared and originate from the embedded structs they all share.
// (Generic Mixins were a possibility option here, but too much complexity - we're trying to favour explicitness if possible)
func main() {
	var dryRun, check bool
	flag.BoolVar(&dryRun, "dry-run", false, "Print changes without writing files")
	flag.BoolVar(&check, "check", false, "Exit non-zero if any generated block is out of date, without writing files")
	flag.Parse()

	if check {
		stale, err := staleFiles(builderConfigs())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if len(stale) > 0 {
			fmt.Fprintf(os.Stderr, "generated builders are out of date; run `go generate ./...`:\n  %s\n", strings.Join(stale, "\n  "))
			os.Exit(1)
		}
		fmt.Println("✓ Generated builders are up to date")
		return
	}

	for _, cfg := range builderConfigs() {
		if err := processFile(cfg, dryRun); err != nil {
			fmt.Fprintf(os.Stderr, "Error processing %s: %v\n", cfg.FilePath, err)
			os.Exit(1)
		}
	}

	fmt.Println("✓ Successfully generated all builder methods")
}

// builderConfigs lists every file with a generated builder block.
func builderConfigs() []FieldConfig {
	// Configure all field types here.
	// Each entry generates builder methods (Label, Disabled, ColumnSpan, etc.) and
	// validation rule convenience methods (Required, Email, etc.) from the RuleGroups.
	//
	// RuleGroups reference keys in rules.RuleRegistry: "general", "string", "number", "bool", "array", "date"
	// ExcludeRules omit specific rules from a group (e.g., Input excludes Email/Integer because it has typed sub-inputs).
	// File rules (MaxFileSize, AllowedExtensions, etc.) use a different type (*FileRule) and are set directly on the resolvable.
	return []FieldConfig{
		// ── Form Fields ──────────────────────────────────────────────────
		{Name: "Input", FilePath: "core/field/fields/input_resolvable.go", TemplateType: TemplateResolvableFormFields, RuleGroups: []string{"general", "string", "number"}, ExcludeRules: []string{"Email", "Integer", "MaxLength", "MinLength"}},
		{Name: "Time", FilePath: "core/field/fields/time_resolvable.go", TemplateType: TemplateResolvableFormFields, State: "time.Time", RuleGroups: []string{"general", "date"}, ExcludeRules: []string{"HourIncrement", "MinuteIncrement", "Single", "Unique"}},
		{Name: "FileUpload", FilePath: "core/field/fields/file_upload_resolvable.go", TemplateType: TemplateResolvableFormFields, RuleGroups: []string{"general"}, ExcludeRules: []string{"MaxLength", "MinLength", "ExactLength", "LengthBetween", "Single", "Is", "Unique"}},
		{Name: "Radio", FilePath: "core/field/fields/radio_resolvable.go", TemplateType: TemplateResolvableFormFields, RuleGroups: []string{"general", "array"}},
		{Name: "Range", FilePath: "core/field/fields/range_resolvable.go", TemplateType: TemplateResolvableFormFields, StateCheck: "float64", State: "float64", RuleGroups: []string{"general", "number"}, ExcludeRules: []string{"Step"}},
		// A colour is always #rrggbb in lower case: rules on letters, case,
		// length or other formats can't tell colours apart (each always fails
		// or always passes).
		{Name: "Color", FilePath: "core/field/fields/color_resolvable.go", TemplateType: TemplateResolvableFormFields, RuleGroups: []string{"general", "string"}, ExcludeRules: []string{"Email", "MaxLength", "MinLength", "ExactLength", "LengthBetween", "Alpha", "AlphaNumeric", "AlphaDash", "Ascii", "IPAddress", "IPAddressWithPort", "JSON", "Lowercase", "Uppercase"}},
		{Name: "Select", FilePath: "core/field/fields/select_resolvable.go", TemplateType: TemplateResolvableFormFields, RuleGroups: []string{"general", "array", "string"}, ExcludeRules: []string{"ArrayCountBetween"}, ExcludeBuilders: []string{"Attributes"}}, // hand-written: ArrayCountBetween also sets the client selection guard; Attributes says where a class goes
		{Name: "Switch", FilePath: "core/field/fields/switch_resolvable.go", TemplateType: TemplateResolvableFormFields, StateCheck: "bool", State: "bool", RuleGroups: []string{"general", "bool"}, ExcludeRules: []string{"Unique"}},
		{Name: "TextArea", FilePath: "core/field/fields/text_area_resolvable.go", TemplateType: TemplateResolvableFormFields, RuleGroups: []string{"general", "string"}, ExcludeRules: []string{"MaxLength", "MinLength"}},

		// ── Concrete Form Fields ───────────────────────────────────────────
		// Shared base builders (Label, Disabled, ColumnSpan, etc.) for the
		// resolved components. Component-specific builders (Placeholder,
		// options, icons, etc.) are hand-written next to the generated block.
		{Name: "Input", FilePath: "core/field/fields/input_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "Select", FilePath: "core/field/fields/select_concrete.go", TemplateType: TemplateConcreteFormBuilders, ExcludeBuilders: []string{"DefaultValue", "Attributes"}},
		{Name: "SelectNative", FilePath: "core/field/fields/select_native_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "Switch", FilePath: "core/field/fields/switch_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "Radio", FilePath: "core/field/fields/radio_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "Range", FilePath: "core/field/fields/range_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "Color", FilePath: "core/field/fields/color_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "Time", FilePath: "core/field/fields/time_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "TextArea", FilePath: "core/field/fields/text_area_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "FileUpload", FilePath: "core/field/fields/file_upload_concrete.go", TemplateType: TemplateConcreteFormBuilders},
		{Name: "Custom", FilePath: "core/field/fields/custom_concrete.go", TemplateType: TemplateConcreteFormBuilders},

		// Resolvable Layouts
		{Name: "Text", FilePath: "core/field/display/text.go", TemplateType: TemplateDisplayFields},
		{Name: "Badge", FilePath: "core/field/display/badge.go", TemplateType: TemplateDisplayFields},
		{Name: "Icon", FilePath: "core/field/display/icon.go", TemplateType: TemplateDisplayFields, ExcludeBuilders: []string{"Copyable"}},
		{Name: "Image", FilePath: "core/field/display/image.go", TemplateType: TemplateDisplayFields, ExcludeBuilders: []string{"Copyable"}},
		{Name: "Color", FilePath: "core/field/display/color.go", TemplateType: TemplateDisplayFields},

		{Name: "Grid", FilePath: "core/field/layout/grid_resolvable.go", TemplateType: TemplateResolvableFormLayouts},
		{Name: "Card", FilePath: "core/field/layout/card_resolvable.go", TemplateType: TemplateResolvableFormLayouts},
		{Name: "FieldSet", FilePath: "core/field/layout/fieldset_resolvable.go", TemplateType: TemplateResolvableFormLayouts},
		{Name: "Tab", FilePath: "core/field/layout/tabs/tab_resolvable.go", TemplateType: TemplateResolvableFormLayouts},
		{Name: "TabContainer", FilePath: "core/field/layout/tabs/tab_container_resolvable.go", TemplateType: TemplateResolvableFormLayouts},
		{Name: "Repeater", FilePath: "core/field/layout/repeater/repeater_resolvable.go", TemplateType: TemplateResolvableFormLayouts},
		// A key-value row is always a key column and a value column.
		{Name: "KeyValue", FilePath: "core/field/layout/repeater/key_value_resolvable.go", TemplateType: TemplateResolvableFormLayouts, ExcludeBuilders: []string{"SchemaColumns"}},
		{Name: "Wizard", FilePath: "core/field/layout/wizard/wizard_resolvable.go", TemplateType: TemplateResolvableFormLayouts},
		{Name: "WizardStep", FilePath: "core/field/layout/wizard/wizard_step_resolvable.go", TemplateType: TemplateResolvableFormLayouts},

		// Resolvable Columns
		{Name: "TextColumn", FilePath: "core/table/column/columns/text_column_resolvable.go", TemplateType: TemplateResolvableTableColumns},
		{Name: "ImageColumn", FilePath: "core/table/column/columns/image_column_resolvable.go", TemplateType: TemplateResolvableTableColumns},
		{Name: "IconColumn", FilePath: "core/table/column/columns/icon_column_resolvable.go", TemplateType: TemplateResolvableTableColumns},
		{Name: "CustomColumn", FilePath: "core/table/column/columns/custom_column_resolvable.go", TemplateType: TemplateResolvableTableColumns},
		{Name: "BadgeColumn", FilePath: "core/table/column/columns/badge_column_resolvable.go", TemplateType: TemplateResolvableTableColumns},
		{Name: "SelectColumn", FilePath: "core/table/column/columns/select_column_resolvable.go", TemplateType: TemplateResolvableTableColumns, RuleGroups: []string{"general", "array", "string"}, ExcludeRules: []string{"Unique"}, RuleTypeParams: "T", RuleFieldPrefix: "SelectField."},

		// Pages
		{Name: "CustomPanelPage", FilePath: "core/page/pages/custom_panel_page.go", TemplateType: TemplatePanelPages, Option1: "*ctxpanel.PanelPage", Option2: "any", NavContext: "*ctxpanel.PanelPage"},
		{Name: "PanelTablePage[T]", FilePath: "core/page/pages/panel_table_page.go", TemplateType: TemplatePanelPages, Option1: "*ctxpanel.PanelPage", Option2: "T", NavContext: "*ctxpanel.PanelPage"},
		{Name: "PanelFormPage[T]", FilePath: "core/page/pages/panel_form_page.go", TemplateType: TemplatePanelPages, Option1: "*ctxpanel.PanelPage", Option2: "T", NavContext: "*ctxpanel.PanelPage"},
		{Name: "PanelFormRecordPage[T]", FilePath: "core/page/pages/panel_form_record_page.go", TemplateType: TemplatePanelPages, Option1: "*ctxpanel.PanelPageRecord[T]", Option2: "T", Option3: "*actions.ActionResolvable[*ctxpanel.PanelPageRecord[T], *ctxpanel.PanelPageRecord[T], T]", NavContext: "*ctxpanel.PanelPage"},

		// Filters: shared resolvable methods generated onto the *Resolvable types.
		// (Tab is hand-written because it has no bfield block.)
		{Name: "SelectFilter", FilePath: "core/table/filters/select_filter_resolvable.go", TemplateType: TemplateTableFilters},
		{Name: "SwitchFilter", FilePath: "core/table/filters/switch_filter_resolvable.go", TemplateType: TemplateTableFilters},
		{Name: "TextFilter", FilePath: "core/table/filters/text_filter_resolvable.go", TemplateType: TemplateTableFilters},
		{Name: "TimeFilter", FilePath: "core/table/filters/time_filter_resolvable.go", TemplateType: TemplateTableFilters},

		// Widgets. Option1 is the receiver's generic type-parameter clause (Stats
		// is not generic, so it is empty) and Option2 the context the Fn
		// variants receive: the chart's own Context, the widget context for
		// the others.
		{Name: "ChartWidget", FilePath: "core/widget/chart/chart_widget_resolvable.go", TemplateType: TemplateWidgets, Option1: "[Context]", Option2: "Context"},
		{Name: "TableWidget", FilePath: "core/widget/tablewidget/table_widget_resolvable.go", TemplateType: TemplateWidgets, Option1: "[M]", Option2: "*ctxwidget.Widget"},
		{Name: "FormWidget", FilePath: "core/widget/formwidget/form_widget_resolvable.go", TemplateType: TemplateWidgets, Option1: "[M]", Option2: "*ctxwidget.Widget"},
		{Name: "StatsWidget", FilePath: "core/widget/stats/stats_widget_resolvable.go", TemplateType: TemplateWidgets, Option1: "", Option2: "*ctxwidget.Widget"},
	}
}

// staleFiles returns the files whose generated block differs from what the
// generator would write. Hand edits inside a generated block show up here
// instead of being silently discarded on the next run.
func staleFiles(configs []FieldConfig) ([]string, error) {
	var stale []string
	for _, cfg := range configs {
		content, err := os.ReadFile(cfg.FilePath)
		if err != nil {
			return nil, err
		}
		formatted, err := render(cfg, content)
		if err != nil {
			return nil, err
		}
		if !bytes.Equal(content, formatted) {
			stale = append(stale, cfg.FilePath)
		}
	}
	return stale, nil
}

func processFile(cfg FieldConfig, dryRun bool) error {
	content, err := os.ReadFile(cfg.FilePath)
	if err != nil {
		return err
	}
	formatted, err := render(cfg, content)
	if err != nil {
		return err
	}

	if dryRun {
		fmt.Printf("\n=== Would update %s ===\n", cfg.FilePath)
		fmt.Println(string(formatted))
		return nil
	}

	// Write back to file
	if err := os.WriteFile(cfg.FilePath, formatted, 0644); err != nil {
		return fmt.Errorf("writing file: %w", err)
	}

	fmt.Printf("✓ Updated %s\n", cfg.FilePath)
	return nil
}

// render returns the file content with its generated block rebuilt.
func render(cfg FieldConfig, content []byte) ([]byte, error) {

	// 1. Get base template
	tmpl, ok := templateMap[cfg.TemplateType]
	if !ok {
		return nil, fmt.Errorf("no template: %q", cfg.TemplateType)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, cfg); err != nil {
		return nil, err
	}

	// 2. Generate and append validation rules
	ruleMethods, err := generateRuleMethods(cfg)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", cfg.FilePath, err)
	}
	generatedMethods := buf.String() + ruleMethods
	// Replace or insert the generated methods
	newContent := replaceOrInsertGenerated(string(content), generatedMethods)

	// Format the code
	formatted, err := format.Source([]byte(newContent))
	if err != nil {
		// Provide more context on formatting error
		return nil, fmt.Errorf("formatting code for %s: %w\n--- Generated Code ---\n%s", cfg.FilePath, err, newContent)
	}
	return formatted, nil
}

func generateRuleMethods(cfg FieldConfig) (string, error) {
	var sb strings.Builder
	excluded := make(map[string]bool)
	for _, e := range cfg.ExcludeRules {
		excluded[e] = true
	}

	// isExcluded treats a dynamic "<Rule>Fn" variant as excluded whenever its
	// base rule is excluded, so a config only needs to list e.g. "Email" or
	// "MaxLength" once to drop both the static method and its Fn counterpart.
	isExcluded := func(ruleName string) bool {
		if excluded[ruleName] {
			return true
		}
		if base, ok := strings.CutSuffix(ruleName, "Fn"); ok && excluded[base] {
			return true
		}
		return false
	}

	for _, groupName := range cfg.RuleGroups {
		group, ok := rules.RuleRegistry[groupName]
		if !ok {
			continue
		}

		// Sort keys so generated output is deterministic across runs.
		keys := make([]string, 0, len(group))
		for k := range group {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		for _, ruleName := range keys {
			ruleTemplate := group[ruleName]
			if isExcluded(ruleName) {
				continue
			}

			t, err := template.New(ruleName).Parse(ruleTemplate)
			if err != nil {
				return "", fmt.Errorf("rule %s: %w", ruleName, err)
			}
			var buf bytes.Buffer
			if err := t.Execute(&buf, cfg); err != nil {
				return "", fmt.Errorf("rule %s: %w", ruleName, err)
			}
			generated := buf.String()
			if cfg.RuleTypeParams != "" {
				generated = strings.ReplaceAll(
					generated,
					cfg.Name+"Resolvable[T]",
					cfg.Name+"Resolvable["+cfg.RuleTypeParams+"]",
				)
			}
			if cfg.RuleFieldPrefix != "" {
				for _, receiver := range []string{"r", "ir"} {
					for _, fieldName := range []string{"ValidationRulesArr", "CustomValidationRulesArr", "RequiredBool", "ImplicitRulesBool"} {
						generated = strings.ReplaceAll(
							generated,
							receiver+"."+fieldName,
							receiver+"."+cfg.RuleFieldPrefix+fieldName,
						)
					}
				}
			}
			sb.WriteString(generated)
		}
	}
	return sb.String(), nil
}

func replaceOrInsertGenerated(content, generated string) string {
	// 1. Strip markers from 'generated' to ensure we never double-wrap
	clean := strings.ReplaceAll(generated, startMarker, "")
	clean = strings.ReplaceAll(clean, endMarker, "")
	clean = strings.TrimSpace(clean)

	newBlock := fmt.Sprintf("%s\n%s\n%s", startMarker, clean, endMarker)

	startIdx := strings.Index(content, startMarker)
	endIdx := strings.Index(content, endMarker)

	if startIdx != -1 && endIdx != -1 && endIdx > startIdx {
		// Slice everything BEFORE the first marker and AFTER the second
		before := strings.TrimRight(content[:startIdx], "\n")
		after := strings.TrimLeft(content[endIdx+len(endMarker):], "\n")
		return before + "\n\n" + newBlock + "\n\n" + after
	}

	// 2. Append if not found
	return strings.TrimRight(content, "\n") + "\n\n" + newBlock + "\n"
}
