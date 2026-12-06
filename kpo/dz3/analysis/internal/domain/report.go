package domain

import "fmt"

// Verdict — итог одного правила.
type Verdict string

const (
	// VerdictPassed — правило выполнено.
	VerdictPassed Verdict = "passed"
	// VerdictWarning — замечание, на статус билда не влияет.
	VerdictWarning Verdict = "warning"
	// VerdictFailed — правило нарушено, билд красный.
	VerdictFailed Verdict = "failed"
)

// BuildStatus — итог проверки сдачи: зелёный или красный билд.
type BuildStatus string

const (
	// StatusPassed — все обязательные правила выполнены.
	StatusPassed BuildStatus = "passed"
	// StatusFailed — хотя бы одно правило нарушено.
	StatusFailed BuildStatus = "failed"
)

// CheckResult — итог одного правила: код правила, вердикт и пояснение для студента.
type CheckResult struct {
	rule    string
	verdict Verdict
	message string
}

// NewCheckResult проверяет вердикт; нужен при восстановлении отчёта из базы.
func NewCheckResult(rule string, verdict Verdict, message string) (CheckResult, error) {
	if verdict != VerdictPassed && verdict != VerdictWarning && verdict != VerdictFailed {
		return CheckResult{}, fmt.Errorf("%w: «%s»", ErrUnknownVerdict, verdict)
	}
	if rule == "" {
		return CheckResult{}, fmt.Errorf("%w: у проверки нет имени", ErrUnknownVerdict)
	}
	return CheckResult{rule: rule, verdict: verdict, message: message}, nil
}

// Pass — правило выполнено.
func Pass(rule, message string) CheckResult {
	return CheckResult{rule: rule, verdict: VerdictPassed, message: message}
}

// Warn — замечание без влияния на статус.
func Warn(rule, message string) CheckResult {
	return CheckResult{rule: rule, verdict: VerdictWarning, message: message}
}

// Fail — правило нарушено.
func Fail(rule, message string) CheckResult {
	return CheckResult{rule: rule, verdict: VerdictFailed, message: message}
}

// GetRule возвращает код правила (not_empty, entry_point, …).
func (c CheckResult) GetRule() string {
	return c.rule
}

// GetVerdict возвращает вердикт.
func (c CheckResult) GetVerdict() Verdict {
	return c.verdict
}

// GetMessage возвращает пояснение.
func (c CheckResult) GetMessage() string {
	return c.message
}

// IsFailed сообщает, что правило нарушено.
func (c CheckResult) IsFailed() bool {
	return c.verdict == VerdictFailed
}

// BuildReport — отчёт о проверке (Value Object): язык, проверки и статус.
// Статус не задаётся снаружи, а выводится из проверок, поэтому «зелёный билд с проваленной проверкой» невозможен.
type BuildReport struct {
	language string
	checks   []CheckResult
	status   BuildStatus
}

// NewBuildReport собирает отчёт; статус — passed, только если ни одна проверка не провалена.
func NewBuildReport(language string, checks []CheckResult) (BuildReport, error) {
	if len(checks) == 0 {
		return BuildReport{}, ErrEmptyReport
	}
	status := StatusPassed
	for _, check := range checks {
		if check.IsFailed() {
			status = StatusFailed
		}
	}
	copied := make([]CheckResult, len(checks))
	copy(copied, checks)
	return BuildReport{language: language, checks: copied, status: status}, nil
}

// GetLanguage возвращает определённый язык проекта.
func (r BuildReport) GetLanguage() string {
	return r.language
}

// GetChecks возвращает копию проверок: отчёт неизменяем.
func (r BuildReport) GetChecks() []CheckResult {
	copied := make([]CheckResult, len(r.checks))
	copy(copied, r.checks)
	return copied
}

// GetStatus возвращает статус билда.
func (r BuildReport) GetStatus() BuildStatus {
	return r.status
}

// IsSuccess — флаг «успешная проверка» из условия.
func (r BuildReport) IsSuccess() bool {
	return r.status == StatusPassed
}
