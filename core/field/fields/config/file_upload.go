package config

type FileUploadCapture string

const (
	UserCapture        FileUploadCapture = "user"
	EnvironmentCapture FileUploadCapture = "environment"
)

func (fc FileUploadCapture) String() string {
	return string(fc)
}
