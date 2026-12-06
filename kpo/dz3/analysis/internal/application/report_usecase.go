package application

import (
	"context"
	"sort"

	"dz3/analysis/internal/domain"
)

// ReportUseCase — сценарий преподавателя: сводка по заданию. Засчитывается последняя попытка студента,
// а ever_passed показывает, был ли у него зелёный билд хоть раз.
type ReportUseCase struct {
	submissions domain.SubmissionRepository
}

// NewReportUseCase собирает сценарий.
func NewReportUseCase(submissions domain.SubmissionRepository) *ReportUseCase {
	return &ReportUseCase{submissions: submissions}
}

// SummarizeAssignment собирает сводку; по заданию без сдач — пустая сводка, а не ошибка.
func (u *ReportUseCase) SummarizeAssignment(ctx context.Context, assignmentID string) (AssignmentSummaryDTO, error) {
	assignment, err := domain.NewAssignmentID(assignmentID)
	if err != nil {
		return AssignmentSummaryDTO{}, err
	}
	submissions, err := u.submissions.FindByAssignment(ctx, assignment)
	if err != nil {
		return AssignmentSummaryDTO{}, err
	}

	summary := AssignmentSummaryDTO{
		AssignmentID: assignment.GetValue(),
		Total:        len(submissions),
		Students:     []StudentSummaryDTO{},
		Submissions:  make([]SubmissionDTO, 0, len(submissions)),
	}
	byStudent := make(map[string]*StudentSummaryDTO)
	// Сдачи приходят от старых к новым, поэтому последняя записанная попытка и есть последняя.
	for _, s := range submissions {
		dto := toSubmissionDTO(s)
		if dto.Report.Success {
			summary.Passed++
		} else {
			summary.Failed++
		}
		student, ok := byStudent[dto.StudentID]
		if !ok {
			student = &StudentSummaryDTO{StudentID: dto.StudentID}
			byStudent[dto.StudentID] = student
		}
		student.Attempts++
		student.EverPassed = student.EverPassed || dto.Report.Success
		student.Latest = dto
		summary.Submissions = append(summary.Submissions, dto)
	}
	for _, student := range byStudent {
		if student.Latest.Report.Success {
			summary.StudentsPassed++
		}
		summary.Students = append(summary.Students, *student)
	}
	sort.Slice(summary.Students, func(i, j int) bool {
		return summary.Students[i].StudentID < summary.Students[j].StudentID
	})
	// Преподавателю интереснее свежие сдачи — показываем их первыми.
	sort.SliceStable(summary.Submissions, func(i, j int) bool {
		return summary.Submissions[i].SubmittedAt.After(summary.Submissions[j].SubmittedAt)
	})
	return summary, nil
}
