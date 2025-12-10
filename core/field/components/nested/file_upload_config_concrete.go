package nested

type FileUploadConfigConcrete struct {
	MultipleBool         bool
	MaxFilenameLengthInt uint
	MaxFileSizeBytesInt  uint64
	MaxFileCountInt      uint
	MinFileCountInt      uint
	AllowedMimeTypesArr  []string
	BlockedExtensionsArr []string
	AllowedExtensionsArr []string
}
