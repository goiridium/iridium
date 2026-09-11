package files

type FileReadData struct {
	Name      string
	Size      int64
	MIME      string
	Extension string
}

func (f *FileReadData) GetExtension() string {
	return f.Extension
}

func (f *FileReadData) GetName() string {
	return f.Name
}

func (f *FileReadData) GetSize() int64 {
	return f.Size
}

func (f *FileReadData) GetMIMEType() string {
	return f.MIME
}
