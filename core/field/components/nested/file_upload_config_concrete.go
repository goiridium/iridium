package nested

type FileUploadConfigConcrete struct {
	MultipleBool              bool
	MaxFilenameLengthInt      int
	MaxFileSizeBytesInt       int64
	MaxStorageFileCountInt    int
	MaxTempFileCountInt       int
	MaxStorageDirSizeBytesInt int64
	MaxTempDirBytesInt        int64
	AllowedMimeTypesArr       []string
	BlockedExtensionsArr      []string
	AllowedExtensionsArr      []string
}
