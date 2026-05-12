package formConfig

const (
	// NestedDelimiter separates segments in TREE paths - the Iridium-
	// internal addresses used for live updates, Set/Get, and FieldsMap
	// keys.
	NestedDelimiter = "::"
	// DataPathDelimiter separates segments in DATA paths - the gorilla/
	// form-shaped paths used as HTML <input name=…> attributes and as
	// the keys gorilla decodes by. Only data-shaping layouts (the
	// repeater) contribute to data paths.
	DataPathDelimiter = "."
	RelationDelimiter = ","
)
