package di

import "reflect"

type Container map[reflect.Type]any

func Bind[T any](c Container, v T) { c[reflect.TypeFor[T]()] = v }
func Get[T any](c Container) T     { return c[reflect.TypeFor[T]()].(T) }
