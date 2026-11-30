package simple

func NewFoo() *Foo { // want "should be placed after the struct declaration"
	return &Foo{}
}

func New() Foo { // want "should be placed after the struct declaration"
	return Foo{}
}

func MustFoo() *Foo { // want "should be placed after the struct declaration"
	return &Foo{}
}

func Must() Foo { // want "should be placed after the struct declaration"
	return Foo{}
}

type Foo struct{}
