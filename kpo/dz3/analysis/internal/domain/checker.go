package domain

import (
	"fmt"
	"strings"
)

// Коды правил: по ним отчёт читают программы, а люди — по пояснениям.
const (
	RuleNotEmpty   = "not_empty"
	RuleReadable   = "readable"
	RuleHasSources = "has_sources"
	RuleBuildFile  = "build_file"
	RuleEntryPoint = "entry_point"
	RuleSyntax     = "syntax"
	RuleReadme     = "readme"
	RuleNoJunk     = "no_junk"
)

// LanguageUnknown — язык не определён: проверка остановилась раньше.
const LanguageUnknown = "не определён"

// LanguageRules — GoF Strategy: правила «собираемости» одного языка.
// Чтобы научить проверку новому языку или новому правилу, достаточно новой стратегии — BuildChecker не меняется.
type LanguageRules interface {
	GetLanguage() string
	IsSource(file SourceFile) bool
	Check(tree SourceTree) []CheckResult
}

// BuildChecker — Domain Service: прогоняет общие правила и правила языка и собирает отчёт.
// Порядок важен: пустой файл не распаковывают, а архив без кода не ищут точку входа.
type BuildChecker struct {
	languages []LanguageRules
}

// NewBuildChecker создаёт проверку с заданными стратегиями; при равенстве голосов побеждает первая.
func NewBuildChecker(languages ...LanguageRules) *BuildChecker {
	return &BuildChecker{languages: languages}
}

// NewDefaultBuildChecker — проверка со всеми языками, которые сдают на ФКН.
func NewDefaultBuildChecker() *BuildChecker {
	return NewBuildChecker(GoRules{}, CppRules(), JavaRules(), CSharpRules(), PythonRules(), JavaScriptRules())
}

// Check проверяет сдачу. unpackErr — ошибка распаковки: битый архив — это не сбой сервиса, а красный билд.
func (c *BuildChecker) Check(artifact ArtifactRef, tree SourceTree, unpackErr error) BuildReport {
	var checks []CheckResult
	finish := func(language string) BuildReport {
		// Ошибка невозможна: к этому моменту в отчёте всегда есть хотя бы одна проверка.
		report, _ := NewBuildReport(language, checks)
		return report
	}

	if artifact.GetSize() == 0 {
		checks = append(checks, Fail(RuleNotEmpty, "Файл пустой (0 байт): собирать нечего"))
		return finish(LanguageUnknown)
	}
	checks = append(checks, Pass(RuleNotEmpty, "Размер файла: "+formatSize(artifact.GetSize())))

	if unpackErr != nil {
		checks = append(checks, Fail(RuleReadable, "Файл не удалось прочитать: "+unpackErr.Error()))
		return finish(LanguageUnknown)
	}
	checks = append(checks, Pass(RuleReadable, fmt.Sprintf("Прочитано файлов: %d", tree.Len())))

	project := tree.WithoutIgnored()
	rules, sources := c.detect(project)
	if rules == nil {
		checks = append(checks, Fail(RuleHasSources, "Исходного кода не найдено: "+describeFiles(project)))
		return finish(LanguageUnknown)
	}
	checks = append(checks, Pass(RuleHasSources, fmt.Sprintf("Язык — %s, файлов с кодом: %d", rules.GetLanguage(), sources)))
	checks = append(checks, rules.Check(project)...)
	checks = append(checks, checkReadme(project), checkJunk(tree))
	return finish(rules.GetLanguage())
}

// detect выбирает язык по большинству файлов с кодом.
func (c *BuildChecker) detect(tree SourceTree) (LanguageRules, int) {
	var best LanguageRules
	bestCount := 0
	for _, rules := range c.languages {
		count := 0
		for _, f := range tree.GetFiles() {
			if rules.IsSource(f) {
				count++
			}
		}
		if count > bestCount {
			best, bestCount = rules, count
		}
	}
	return best, bestCount
}

func checkReadme(tree SourceTree) CheckResult {
	for _, f := range tree.GetFiles() {
		if strings.HasPrefix(strings.ToLower(f.GetBase()), "readme") {
			return Pass(RuleReadme, "README на месте: "+f.GetPath())
		}
	}
	return Warn(RuleReadme, "Нет README: проверяющему будет сложнее понять, как запускать работу")
}

func checkJunk(tree SourceTree) CheckResult {
	var junk []string
	for _, f := range tree.GetFiles() {
		if f.IsIgnored() || f.IsBuildOutput() {
			junk = append(junk, f.GetPath())
		}
	}
	if len(junk) == 0 {
		return Pass(RuleNoJunk, "Лишних файлов нет")
	}
	return Warn(RuleNoJunk, fmt.Sprintf("Лишние файлы (%d): %s — их не нужно класть в сдачу", len(junk), firstN(junk, 3)))
}

func describeFiles(tree SourceTree) string {
	if tree.Len() == 0 {
		return "архив пустой"
	}
	names := make([]string, 0, tree.Len())
	for _, f := range tree.GetFiles() {
		names = append(names, f.GetPath())
	}
	return "в сдаче только " + firstN(names, 5)
}

func firstN(values []string, n int) string {
	if len(values) <= n {
		return strings.Join(values, ", ")
	}
	return fmt.Sprintf("%s и ещё %d", strings.Join(values[:n], ", "), len(values)-n)
}

func formatSize(size int64) string {
	switch {
	case size >= 1<<20:
		return fmt.Sprintf("%.2f МБ", float64(size)/(1<<20))
	case size >= 1<<10:
		return fmt.Sprintf("%.2f КБ", float64(size)/(1<<10))
	default:
		return fmt.Sprintf("%d Б", size)
	}
}
