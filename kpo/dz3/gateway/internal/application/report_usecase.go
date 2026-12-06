package application

import (
	"context"
	"sync"
	"time"
)

// ReportUseCase — сценарий преподавателя: сводка по заданию у сервиса проверки.
type ReportUseCase struct {
	builds BuildService
}

// NewReportUseCase собирает сценарий.
func NewReportUseCase(builds BuildService) *ReportUseCase {
	return &ReportUseCase{builds: builds}
}

// GetAssignmentReports возвращает сводку по заданию.
func (u *ReportUseCase) GetAssignmentReports(ctx context.Context, assignmentID string) (AssignmentSummaryDTO, error) {
	return u.builds.GetAssignmentReports(ctx, assignmentID)
}

// HealthUseCase — состояние системы: шлюз жив, а соседи опрашиваются параллельно.
type HealthUseCase struct {
	storage ArtifactStorage
	builds  BuildService
	timeout time.Duration
}

// NewHealthUseCase собирает сценарий; timeout — сколько ждать ответа каждого соседа.
func NewHealthUseCase(storage ArtifactStorage, builds BuildService, timeout time.Duration) *HealthUseCase {
	return &HealthUseCase{storage: storage, builds: builds, timeout: timeout}
}

// Check опрашивает storage и analysis; если кто-то недоступен, статус degraded.
func (u *HealthUseCase) Check(ctx context.Context) HealthDTO {
	ctx, cancel := context.WithTimeout(ctx, u.timeout)
	defer cancel()
	pings := map[string]func(context.Context) error{
		"storage":  u.storage.Ping,
		"analysis": u.builds.Ping,
	}
	health := HealthDTO{Status: "ok", Services: map[string]string{"gateway": "ok"}}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for name, ping := range pings {
		wg.Add(1)
		go func(name string, ping func(context.Context) error) {
			defer wg.Done()
			state := "ok"
			if err := ping(ctx); err != nil {
				state = err.Error()
			}
			mu.Lock()
			defer mu.Unlock()
			health.Services[name] = state
			if state != "ok" {
				health.Status = "degraded"
			}
		}(name, ping)
	}
	wg.Wait()
	return health
}
