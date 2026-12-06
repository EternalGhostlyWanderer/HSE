package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"dz3/analysis/internal/domain"
)

// SubmissionUseCase — сценарий сдачи: забрать файл → распаковать → проверить → сохранить сдачу с отчётом.
type SubmissionUseCase struct {
	submissions domain.SubmissionRepository
	factory     *domain.SubmissionFactory
	checker     *domain.BuildChecker
	artifacts   ArtifactSource
	unpacker    Unpacker
}

// NewSubmissionUseCase собирает сценарий.
func NewSubmissionUseCase(submissions domain.SubmissionRepository, factory *domain.SubmissionFactory,
	checker *domain.BuildChecker, artifacts ArtifactSource, unpacker Unpacker) *SubmissionUseCase {
	return &SubmissionUseCase{submissions: submissions, factory: factory, checker: checker,
		artifacts: artifacts, unpacker: unpacker}
}

// Submit проверяет сдачу синхронно и сохраняет её. Если хранилище недоступно, ничего не сохраняется.
func (u *SubmissionUseCase) Submit(ctx context.Context, cmd SubmitCommand) (SubmissionDTO, error) {
	student, err := domain.NewStudentID(cmd.StudentID)
	if err != nil {
		return SubmissionDTO{}, err
	}
	assignment, err := domain.NewAssignmentID(cmd.AssignmentID)
	if err != nil {
		return SubmissionDTO{}, err
	}
	if cmd.ArtifactID == "" {
		return SubmissionDTO{}, fmt.Errorf("%w: не указан artifact_id", domain.ErrInvalidArtifactRef)
	}
	file, err := u.artifacts.Download(ctx, cmd.ArtifactID)
	if err != nil {
		return SubmissionDTO{}, err
	}
	// Сумму считаем сами, а не берём у хранилища: так в отчёте точно то, что проверяли.
	sum := sha256.Sum256(file.Content)
	artifact, err := domain.NewArtifactRef(domain.ArtifactID(cmd.ArtifactID), file.Name,
		int64(len(file.Content)), hex.EncodeToString(sum[:]))
	if err != nil {
		return SubmissionDTO{}, err
	}
	tree, unpackErr := u.unpacker.Unpack(file.Name, file.Content)
	report := u.checker.Check(artifact, tree, unpackErr)
	submission, err := u.factory.Create(ctx, student, assignment, artifact, report)
	if err != nil {
		return SubmissionDTO{}, err
	}
	if err := u.submissions.Add(ctx, submission); err != nil {
		return SubmissionDTO{}, err
	}
	return toSubmissionDTO(submission), nil
}

// Get возвращает сдачу с отчётом.
func (u *SubmissionUseCase) Get(ctx context.Context, id string) (SubmissionDTO, error) {
	submission, err := u.submissions.FindByID(ctx, domain.SubmissionID(id))
	if err != nil {
		return SubmissionDTO{}, err
	}
	return toSubmissionDTO(submission), nil
}
