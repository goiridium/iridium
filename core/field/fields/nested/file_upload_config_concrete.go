package nested

type FileUploadConfigConcrete struct {
	MultipleBool              bool
	MaxFilenameLengthInt      int
	MaxFileSizeBytesInt       int64
	MaxStorageFileCountInt    int
	MaxTempFileCountInt       int
	MaxStorageDirSizeBytesInt int64
	MaxTempDirBytesInt        int64
	AllowedMIMETypesArr       []string
	AcceptLabelsArr           []string
	BlockedExtensionsArr      []string
	AllowedExtensionsArr      []string
}
