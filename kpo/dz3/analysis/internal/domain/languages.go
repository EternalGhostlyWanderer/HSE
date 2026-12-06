package domain

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"slices"
	"strings"
)

// GoRules — стратегия для Go: go.mod, package main с func main() и настоящий разбор синтаксиса
// стандартным go/parser. Для Go это уже не эвристика, а «компиляция-лайт».
type GoRules struct{}

// GetLanguage возвращает название языка.
func (GoRules) GetLanguage() string {
	return "Go"
}

// IsSource сообщает, что файл — исходник на Go.
func (GoRules) IsSource(file SourceFile) bool {
	return file.GetExt() == ".go"
}

// Check проверяет сборочный файл, синтаксис всех .go и точку входа.
func (GoRules) Check(tree SourceTree) []CheckResult {
	results := []CheckResult{checkBuildFile(tree, []string{"go.mod"}, VerdictFailed)}
	goFiles := tree.FilterByExt(".go")
	fileSet := token.NewFileSet()
	var syntaxErrors []string
	entry := ""
	for _, f := range goFiles {
		parsed, err := parser.ParseFile(fileSet, f.GetPath(), f.GetContent(), 0)
		if err != nil {
			syntaxErrors = append(syntaxErrors, err.Error())
		}
		// Даже при синтаксической ошибке парсер отдаёт частичное дерево: func main в нём обычно есть,
		// и студент увидит одну настоящую ошибку, а не две.
		if parsed == nil || parsed.Name == nil {
			continue
		}
		if entry == "" && parsed.Name.Name == "main" && hasMainFunc(parsed) && !strings.HasSuffix(f.GetPath(), "_test.go") {
			entry = f.GetPath()
		}
	}
	if len(syntaxErrors) > 0 {
		results = append(results, Fail(RuleSyntax, fmt.Sprintf("Синтаксические ошибки в %d из %d файлов .go: %s",
			len(syntaxErrors), len(goFiles), firstN(syntaxErrors, 3))))
	} else {
		results = append(results, Pass(RuleSyntax, fmt.Sprintf("Все файлы .go (%d) разобраны без ошибок", len(goFiles))))
	}
	if entry != "" {
		results = append(results, Pass(RuleEntryPoint, "Точка входа: "+entry))
	} else {
		results = append(results, Fail(RuleEntryPoint, "Нет файла с package main и func main(): программу нечем запустить"))
	}
	return results
}

func hasMainFunc(file *ast.File) bool {
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" {
			return true
		}
	}
	return false
}

// heuristicRules — стратегия «по признакам» для языков, у которых нет парсера в стандартной библиотеке Go:
// сборочный файл ищется по имени, точка входа — по имени файла или по шаблону в коде.
type heuristicRules struct {
	language         string
	extensions       []string
	buildFiles       []string
	buildFileVerdict Verdict
	entryFiles       []string
	entryPattern     *regexp.Regexp
	entryHint        string
	entryVerdict     Verdict
}

// CppRules — C и C++: CMakeLists.txt или Makefile и функция main.
func CppRules() LanguageRules {
	return heuristicRules{
		language:         "C/C++",
		extensions:       []string{".c", ".cc", ".cpp", ".cxx", ".h", ".hpp"},
		buildFiles:       []string{"CMakeLists.txt", "Makefile", "makefile"},
		buildFileVerdict: VerdictFailed,
		entryPattern:     regexp.MustCompile("\\b(int|auto)\\s+main\\s*\\("),
		entryHint:        "функция int main(",
		entryVerdict:     VerdictFailed,
	}
}

// JavaRules — Java: Maven или Gradle и public static void main.
func JavaRules() LanguageRules {
	return heuristicRules{
		language:         "Java",
		extensions:       []string{".java"},
		buildFiles:       []string{"pom.xml", "build.gradle", "build.gradle.kts"},
		buildFileVerdict: VerdictFailed,
		entryPattern:     regexp.MustCompile("\\bstatic\\s+(public\\s+)?void\\s+main\\s*\\("),
		entryHint:        "метод public static void main(",
		entryVerdict:     VerdictFailed,
	}
}

// CSharpRules — C#: .csproj или .sln и метод Main либо Program.cs с top-level statements.
func CSharpRules() LanguageRules {
	return heuristicRules{
		language:         "C#",
		extensions:       []string{".cs"},
		buildFiles:       []string{"*.csproj", "*.sln"},
		buildFileVerdict: VerdictFailed,
		entryFiles:       []string{"Program.cs"},
		entryPattern:     regexp.MustCompile("\\bstatic\\s+(async\\s+)?(void|int|Task|Task<int>)\\s+Main\\s*\\("),
		entryHint:        "Program.cs или метод static void Main(",
		entryVerdict:     VerdictFailed,
	}
}

// PythonRules — Python: интерпретируемый, поэтому без requirements.txt — только замечание,
// а вот точка входа нужна.
func PythonRules() LanguageRules {
	return heuristicRules{
		language:         "Python",
		extensions:       []string{".py"},
		buildFiles:       []string{"requirements.txt", "pyproject.toml", "setup.py"},
		buildFileVerdict: VerdictWarning,
		entryFiles:       []string{"main.py", "__main__.py"},
		entryPattern:     regexp.MustCompile("__name__\\s*==\\s*[\"']__main__[\"']"),
		entryHint:        "main.py или if __name__ == \"__main__\"",
		entryVerdict:     VerdictFailed,
	}
}

// JavaScriptRules — JavaScript и TypeScript: без package.json и index.js — только замечания.
func JavaScriptRules() LanguageRules {
	return heuristicRules{
		language:         "JavaScript/TypeScript",
		extensions:       []string{".js", ".mjs", ".cjs", ".jsx", ".ts", ".tsx"},
		buildFiles:       []string{"package.json"},
		buildFileVerdict: VerdictWarning,
		entryFiles:       []string{"index.js", "index.ts", "main.js", "main.ts", "server.js", "app.js"},
		entryHint:        "index.js, main.js или аналог",
		entryVerdict:     VerdictWarning,
	}
}

// GetLanguage возвращает название языка.
func (r heuristicRules) GetLanguage() string {
	return r.language
}

// IsSource сообщает, что у файла расширение этого языка.
func (r heuristicRules) IsSource(file SourceFile) bool {
	return slices.Contains(r.extensions, file.GetExt())
}

// Check проверяет сборочный файл и точку входа.
func (r heuristicRules) Check(tree SourceTree) []CheckResult {
	return []CheckResult{
		checkBuildFile(tree, r.buildFiles, r.buildFileVerdict),
		r.checkEntryPoint(tree),
	}
}

func (r heuristicRules) checkEntryPoint(tree SourceTree) CheckResult {
	if found := tree.FindByBase(r.entryFiles...); len(found) > 0 {
		return Pass(RuleEntryPoint, "Точка входа: "+found[0].GetPath())
	}
	if r.entryPattern != nil {
		for _, f := range tree.FilterByExt(r.extensions...) {
			if r.entryPattern.Match(f.GetContent()) {
				return Pass(RuleEntryPoint, "Точка входа: "+f.GetPath())
			}
		}
	}
	return withVerdict(r.entryVerdict, RuleEntryPoint, "Не найдена точка входа: ожидалась "+r.entryHint)
}

func checkBuildFile(tree SourceTree, names []string, missing Verdict) CheckResult {
	if found := tree.FindByBase(names...); len(found) > 0 {
		return Pass(RuleBuildFile, "Сборочный файл: "+found[0].GetPath())
	}
	return withVerdict(missing, RuleBuildFile, "Нет сборочного файла: ожидался один из "+strings.Join(names, ", "))
}

func withVerdict(verdict Verdict, rule, message string) CheckResult {
	if verdict == VerdictFailed {
		return Fail(rule, message)
	}
	return Warn(rule, message)
}
