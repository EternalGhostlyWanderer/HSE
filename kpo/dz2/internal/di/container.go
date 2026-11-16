package di

import (
	"fmt"
	"reflect"
)

// Container хранит фабрики зависимостей и создает синглтоны
type Container struct {
	providers  map[reflect.Type]func(*Container) any
	singletons map[reflect.Type]any
	resolving  map[reflect.Type]bool
}

func New() *Container {
	return &Container{
		providers:  make(map[reflect.Type]func(*Container) any),
		singletons: make(map[reflect.Type]any),
		resolving:  make(map[reflect.Type]bool),
	}
}

func typeOf[T any]() reflect.Type { return reflect.TypeOf((*T)(nil)).Elem() }

// Provide регистрирует фабрику для типа T
func Provide[T any](c *Container, factory func(*Container) T) {
	c.providers[typeOf[T]()] = func(c *Container) any { return factory(c) }
}

// Resolve возвращает экземпляр T (создает при первом обращении)
func Resolve[T any](c *Container) T {
	t := typeOf[T]()
	if v, ok := c.singletons[t]; ok {
		return v.(T)
	}
	factory, ok := c.providers[t]
	if !ok {
		panic(fmt.Sprintf("di: не зарегистрирован тип %v", t))
	}
	if c.resolving[t] {
		panic(fmt.Sprintf("di: циклическая зависимость для %v", t))
	}
	c.resolving[t] = true
	v := factory(c)
	delete(c.resolving, t)
	c.singletons[t] = v
	return v.(T)
}
