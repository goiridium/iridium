package ctxRules

type ICtxRule interface {
	Get(path string) (string, error)
	GetArr(path string) ([]string, error)
	WillValidate() bool
}
