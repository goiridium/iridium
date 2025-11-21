package bootstrap

type InterfaceA interface {
	A()
}
type InterfaceB interface {
	B()
}

type StructA struct{}

func (*StructA) A() {}

type StructB struct{}

func (*StructB) B() {}
