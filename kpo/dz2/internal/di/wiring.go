package di

import (
	"dz2/internal/application"
	"dz2/internal/domain"
	"dz2/internal/infrastructure/console"
	"dz2/internal/infrastructure/export"
	"dz2/internal/infrastructure/memory"
	"dz2/internal/infrastructure/system"
	"fmt"
	"io"
)

// Config — настройки сборки (флаги командной строки)
type Config struct {
	Strategy string // all — неоцененный критерий = 0; graded — только оцененные
	Decimals int    // до скольки знаков округлять итог
}

// Build — единственное место, где знают о конкретных типах
func Build(cfg Config) (*Container, error) {
	c := New()

	// адаптеры портов
	Provide[application.Clock](c, func(*Container) application.Clock { return system.Clock{} })
	Provide[application.IDGenerator](c, func(*Container) application.IDGenerator {
		return system.NewSequentialIDGenerator()
	})
	Provide[domain.StudentRepository](c, func(*Container) domain.StudentRepository {
		return memory.NewStudentRepository()
	})
	Provide[domain.RubricRepository](c, func(*Container) domain.RubricRepository {
		return memory.NewRubricRepository(domain.NewRubric("Преподавательская оценка студентов"))
	})
	Provide[domain.StatementRepository](c, func(*Container) domain.StatementRepository {
		return memory.NewStatementRepository(domain.NewStatement())
	})
	Provide[[]application.FinalGradeExporter](c, func(*Container) []application.FinalGradeExporter {
		return []application.FinalGradeExporter{export.CSVExporter{}, export.JSONExporter{}}
	})

	//домен: стратегия + декоратор + domain service
	var base domain.ScoringStrategy
	switch cfg.Strategy {
	case "all", "":
		base = domain.WeightedAverageStrategy{}
	case "graded":
		base = domain.GradedOnlyStrategy{}
	default:
		return nil, fmt.Errorf("неизвестная стратегия %q (all | graded)", cfg.Strategy)
	}
	rounded, err := domain.NewRoundingStrategy(base, cfg.Decimals)
	if err != nil {
		return nil, err
	}
	calculator, err := domain.NewFinalGradeCalculator(rounded)
	if err != nil {
		return nil, err
	}
	Provide[*domain.FinalGradeCalculator](c, func(*Container) *domain.FinalGradeCalculator { return calculator })

	//приложение
	Provide[*application.StudentsUseCase](c, func(c *Container) *application.StudentsUseCase {
		return application.NewStudentsUseCase(
			Resolve[domain.StudentRepository](c),
			Resolve[domain.StatementRepository](c),
			Resolve[application.IDGenerator](c),
		)
	})
	Provide[*application.RubricUseCase](c, func(c *Container) *application.RubricUseCase {
		return application.NewRubricUseCase(
			Resolve[domain.RubricRepository](c),
			Resolve[domain.StatementRepository](c),
			Resolve[application.IDGenerator](c),
		)
	})
	Provide[*application.GradingUseCase](c, func(c *Container) *application.GradingUseCase {
		return application.NewGradingUseCase(
			Resolve[domain.StudentRepository](c),
			Resolve[domain.RubricRepository](c),
			Resolve[domain.StatementRepository](c),
			Resolve[application.Clock](c),
			Resolve[application.IDGenerator](c),
		)
	})
	Provide[*application.FinalGradeUseCase](c, func(c *Container) *application.FinalGradeUseCase {
		return application.NewFinalGradeUseCase(
			Resolve[domain.StudentRepository](c),
			Resolve[domain.RubricRepository](c),
			Resolve[domain.StatementRepository](c),
			Resolve[*domain.FinalGradeCalculator](c),
			Resolve[[]application.FinalGradeExporter](c),
		)
	})
	Provide[*application.PosFacade](c, func(c *Container) *application.PosFacade {
		return application.NewPosFacade(
			Resolve[*application.StudentsUseCase](c),
			Resolve[*application.RubricUseCase](c),
			Resolve[*application.GradingUseCase](c),
			Resolve[*application.FinalGradeUseCase](c),
		)
	})
	// входной порт приложения указывает на фасад
	Provide[application.PosService](c, func(c *Container) application.PosService {
		return Resolve[*application.PosFacade](c)
	})
	return c, nil
}

// NewConsole достает фасад из контейнера и строит консольный UI
func NewConsole(c *Container, in io.Reader, out io.Writer) *console.Console {
	return console.New(Resolve[application.PosService](c), in, out)
}
