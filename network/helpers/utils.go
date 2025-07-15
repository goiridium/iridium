package helpers

func WrapFilterName(name string) string {
	return "filter[" + name + "]"
}

func UnWrapFilterName(name string) string {
	return name[len("filter[") : len(name)-1]
}

func WrapSortName(name string) string {
	return "sort[" + name + "]"
}

func UnWrapSortName(name string) string {
	return name[len("sort[") : len(name)-1]
}
