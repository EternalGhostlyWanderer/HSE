package container_test

import (
	"errors"
	"testing"

	"dz3/platform/container"
)

type greeter interface{ Greet() string }

type russianGreeter struct{ name string }

func (g *russianGreeter) Greet() string { return "Привет, " + g.name }

type nameSource interface{ Name() string }

type fixedName struct{}

func (fixedName) Name() string { return "Анна" }

func TestResolveBuildsGraphLazilyOnce(t *testing.T) {
	c := container.New()
	created := 0
	container.Provide(c, func(*container.Container) (nameSource, error) {
		created++
		return fixedName{}, nil
	})
	container.Provide(c, func(c *container.Container) (greeter, error) {
		return &russianGreeter{name: container.MustResolve[nameSource](c).Name()}, nil
	})
	if created != 0 {
		t.Fatalf("фабрика вызвана до Resolve: %d раз", created)
	}
	first, err := container.Resolve[greeter](c)
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	second := container.MustResolve[greeter](c)
	if first != second {
		t.Error("Resolve должен возвращать один и тот же синглтон")
	}
	if first.Greet() != "Привет, Анна" || created != 1 {
		t.Errorf("Greet() = %q, фабрика вызвана %d раз; ожидалось «Привет, Анна» и 1", first.Greet(), created)
	}
}

func TestResolveErrors(t *testing.T) {
	c := container.New()
	if _, err := container.Resolve[greeter](c); !errors.Is(err, container.ErrNotProvided) {
		t.Errorf("ошибка %v, ожидалась ErrNotProvided", err)
	}

	factoryErr := errors.New("нет подключения")
	container.Provide(c, func(*container.Container) (nameSource, error) { return nil, factoryErr })
	if _, err := container.Resolve[nameSource](c); !errors.Is(err, factoryErr) {
		t.Errorf("ошибка %v, ожидалась ошибка фабрики", err)
	}
}

func TestResolveDetectsCycle(t *testing.T) {
	c := container.New()
	container.Provide(c, func(c *container.Container) (greeter, error) {
		_, err := container.Resolve[nameSource](c)
		return nil, err
	})
	container.Provide(c, func(c *container.Container) (nameSource, error) {
		_, err := container.Resolve[greeter](c)
		return nil, err
	})
	if _, err := container.Resolve[greeter](c); !errors.Is(err, container.ErrCycle) {
		t.Errorf("ошибка %v, ожидалась ErrCycle", err)
	}
}

func TestNestedFailureBecomesError(t *testing.T) {
	c := container.New()
	dbDown := errors.New("база недоступна")
	container.Provide(c, func(*container.Container) (nameSource, error) { return nil, dbDown })
	container.Provide(c, func(c *container.Container) (greeter, error) {
		return &russianGreeter{name: container.MustResolve[nameSource](c).Name()}, nil
	})
	if _, err := container.Resolve[greeter](c); !errors.Is(err, dbDown) {
		t.Errorf("ошибка %v, ожидалась ошибка вложенной фабрики", err)
	}
}

func TestForeignPanicIsNotSwallowed(t *testing.T) {
	c := container.New()
	container.Provide(c, func(*container.Container) (greeter, error) { panic("баг в фабрике") })
	defer func() {
		if recover() == nil {
			t.Error("чужая паника в фабрике не должна превращаться в ошибку")
		}
	}()
	_, _ = container.Resolve[greeter](c)
}

func TestMustResolvePanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustResolve без фабрики должен паниковать")
		}
	}()
	container.MustResolve[greeter](container.New())
}
