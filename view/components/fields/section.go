package fields

import (
	"github.com/asosick/iridium/core/field"
)

type Section struct {
	field.BaseConcreteField
	title       string
	description string
	footer      string
	schema      []field.Field
	columns     int
	collapsible bool
	expanded    bool
}

func NewSection(title string) *Section {
	return &Section{
		title:    title,
		columns:  1,
		expanded: true,
	}
}

func (s *Section) Description(description string) *Section {
	s.description = description
	return s
}

func (s *Section) Footer(footer string) *Section {
	s.footer = footer
	return s
}

func (s *Section) Columns(columns int) *Section {
	s.columns = columns
	return s
}

func (s *Section) Collapsible(collapsible bool) *Section {
	s.collapsible = collapsible
	return s
}

func (s *Section) Expanded(expanded bool) *Section {
	s.expanded = expanded
	return s
}

func (s *Section) Schema(fields ...field.Field) *Section {
	s.schema = fields
	return s
}

func (s *Section) GetType() string {
	return "section"
}

func (s *Section) GetTitle() string {
	return s.title
}

func (s *Section) GetDescription() string {
	return s.description
}

func (s *Section) GetSchema() []field.Field {
	return s.schema
}

func (s *Section) GetColumns() int {
	return s.columns
}

func (s *Section) IsCollapsible() bool {
	return s.collapsible
}

func (s *Section) IsExpanded() bool {
	return s.expanded
}

// Override
func (s *Section) ColumnSpan(spans interface{}) *Section {
	s.BaseConcreteField.ColumnSpan(spans)
	return s
}

//func (s *Section) Render(ctx context.Context) templ.Component {
//	return SectionComponent(s)
//}
