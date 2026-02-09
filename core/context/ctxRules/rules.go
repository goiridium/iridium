package ctxRules

type ICtxRule interface {
	Get(path string) (string, error)
	GetArr(path string) ([]string, error)
	GetRaw(path string) (string, error)
	GetRawArr(path string) ([]string, error)
	WillValidate() bool
}
