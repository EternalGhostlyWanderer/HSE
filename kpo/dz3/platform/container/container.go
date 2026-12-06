// Package container — DI-контейнер на generics, общий для трёх сервисов: ленивые синглтоны и обнаружение циклов.
package container

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
)

// ErrNotProvided — для типа не зарегистрирована фабрика.
var ErrNotProvided = errors.New("тип не зарегистрирован в контейнере")

// ErrCycle — граф зависимостей замкнулся сам на себя.
var ErrCycle = errors.New("обнаружен цикл зависимостей")

// Container хранит фабрики и уже созданные объекты; ключ — тип, обычно интерфейс-порт.
// Граф собирается один раз в одном потоке, поэтому мьютекс не нужен.
type Container struct {
	providers map[reflect.Type]func(*Container) (any, error)
	instances map[reflect.Type]any
	resolving []reflect.Type
}

// New создаёт пустой контейнер.
func New() *Container {
	return &Container{
		providers: make(map[reflect.Type]func(*Container) (any, error)),
		instances: make(map[reflect.Type]any),
	}
}

// Provide регистрирует фабрику для типа T; объект создаётся при первом Resolve и дальше переиспользуется.
func Provide[T any](c *Container, factory func(c *Container) (T, error)) {
	c.providers[typeOf[T]()] = func(c *Container) (any, error) {
		return factory(c)
	}
}

// Resolve возвращает синглтон типа T, при необходимости создавая его вместе с зависимостями.
func Resolve[T any](c *Container) (T, error) {
	var zero T
	key := typeOf[T]()
	if instance, ok := c.instances[key]; ok {
		return instance.(T), nil
	}
	provider, ok := c.providers[key]
	if !ok {
		return zero, fmt.Errorf("%w: %s", ErrNotProvided, key)
	}
	for i, t := range c.resolving {
		if t == key {
			return zero, fmt.Errorf("%w: %s", ErrCycle, describeChain(c.resolving[i:], key))
		}
	}
	c.resolving = append(c.resolving, key)
	instance, err := c.create(provider)
	c.resolving = c.resolving[:len(c.resolving)-1]
	if err != nil {
		return zero, fmt.Errorf("создание %s: %w", key, err)
	}
	c.instances[key] = instance
	return instance.(T), nil
}

// MustResolve — Resolve для фабрик внутри контейнера, чтобы не проверять ошибку на каждой зависимости.
// Ошибка вложенной зависимости (например, база недоступна) доходит до внешнего Resolve как обычная ошибка;
// паника остаётся, только если MustResolve вызван вне фабрики, — это ошибка сборки графа.
func MustResolve[T any](c *Container) T {
	instance, err := Resolve[T](c)
	if err != nil {
		panic(resolveFailure{err: err})
	}
	return instance
}

type resolveFailure struct {
	err error
}

// create вызывает фабрику и превращает панику вложенного MustResolve обратно в ошибку.
func (c *Container) create(provider func(*Container) (any, error)) (instance any, err error) {
	defer func() {
		if v := recover(); v != nil {
			failure, ok := v.(resolveFailure)
			if !ok {
				panic(v)
			}
			err = failure.err
		}
	}()
	return provider(c)
}

func typeOf[T any]() reflect.Type {
	return reflect.TypeOf((*T)(nil)).Elem()
}

func describeChain(chain []reflect.Type, last reflect.Type) string {
	names := make([]string, 0, len(chain)+1)
	for _, t := range chain {
		names = append(names, t.String())
	}
	names = append(names, last.String())
	return strings.Join(names, " → ")
}
