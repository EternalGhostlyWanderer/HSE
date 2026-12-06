package domain_test

import (
	"errors"
	"strings"
	"testing"

	"dz3/analysis/internal/domain"
)

const (
	goMod     = "module hello\n\ngo 1.21\n"
	goMain    = "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"привет\")\n}\n"
	goBroken  = "package main\n\nfunc main() {\n\tfmt.Println(\"нет скобки\"\n}\n"
	goLibrary = "package hello\n\nfunc Hello() string { return \"hi\" }\n"
	cppMain   = "#include <iostream>\n\nint main() {\n    std::cout << \"hi\";\n}\n"
)

// tree собирает дерево из пар «путь, содержимое».
func tree(pairs ...string) domain.SourceTree {
	var files []domain.SourceFile
	for i := 0; i+1 < len(pairs); i += 2 {
		files = append(files, domain.NewSourceFile(pairs[i], []byte(pairs[i+1])))
	}
	return domain.NewSourceTree(files)
}

func artifactOfSize(t *testing.T, size int64) domain.ArtifactRef {
	t.Helper()
	artifact, err := domain.NewArtifactRef("art_1", "dz.zip", size, strings.Repeat("a", 64))
	if err != nil {
		t.Fatal(err)
	}
	return artifact
}

func verdictOf(report domain.BuildReport, rule string) domain.Verdict {
	for _, c := range report.GetChecks() {
		if c.GetRule() == rule {
			return c.GetVerdict()
		}
	}
	return ""
}

func TestBuildChecker(t *testing.T) {
	checker := domain.NewDefaultBuildChecker()
	tests := []struct {
		name         string
		size         int64
		tree         domain.SourceTree
		unpackErr    error
		wantStatus   domain.BuildStatus
		wantLanguage string
		wantVerdicts map[string]domain.Verdict
	}{
		{
			name: "пустой файл", size: 0, tree: tree(),
			wantStatus: domain.StatusFailed, wantLanguage: domain.LanguageUnknown,
			wantVerdicts: map[string]domain.Verdict{domain.RuleNotEmpty: domain.VerdictFailed, domain.RuleReadable: ""},
		},
		{
			name: "битый архив", size: 10, unpackErr: errors.New("zip: not a valid zip file"),
			wantStatus: domain.StatusFailed, wantLanguage: domain.LanguageUnknown,
			wantVerdicts: map[string]domain.Verdict{domain.RuleReadable: domain.VerdictFailed},
		},
		{
			name: "архив из одного README", size: 10, tree: tree("dz/README.md", "# ДЗ", "dz/logo.png", "png"),
			wantStatus: domain.StatusFailed, wantLanguage: domain.LanguageUnknown,
			wantVerdicts: map[string]domain.Verdict{domain.RuleHasSources: domain.VerdictFailed, domain.RuleEntryPoint: ""},
		},
		{
			name: "пустой архив", size: 22, tree: tree(),
			wantStatus: domain.StatusFailed, wantLanguage: domain.LanguageUnknown,
			wantVerdicts: map[string]domain.Verdict{domain.RuleHasSources: domain.VerdictFailed},
		},
		{
			name: "Go: всё хорошо", size: 100, tree: tree("dz/go.mod", goMod, "dz/main.go", goMain, "dz/README.md", "# hi"),
			wantStatus: domain.StatusPassed, wantLanguage: "Go",
			wantVerdicts: map[string]domain.Verdict{
				domain.RuleBuildFile: domain.VerdictPassed, domain.RuleSyntax: domain.VerdictPassed,
				domain.RuleEntryPoint: domain.VerdictPassed, domain.RuleReadme: domain.VerdictPassed,
				domain.RuleNoJunk: domain.VerdictPassed,
			},
		},
		{
			name: "Go: синтаксическая ошибка", size: 100, tree: tree("go.mod", goMod, "main.go", goBroken),
			wantStatus: domain.StatusFailed, wantLanguage: "Go",
			wantVerdicts: map[string]domain.Verdict{domain.RuleSyntax: domain.VerdictFailed, domain.RuleEntryPoint: domain.VerdictPassed},
		},
		{
			name: "Go: нет go.mod", size: 100, tree: tree("main.go", goMain),
			wantStatus: domain.StatusFailed, wantLanguage: "Go",
			wantVerdicts: map[string]domain.Verdict{domain.RuleBuildFile: domain.VerdictFailed, domain.RuleReadme: domain.VerdictWarning},
		},
		{
			name: "Go: библиотека без main", size: 100, tree: tree("go.mod", goMod, "hello.go", goLibrary),
			wantStatus: domain.StatusFailed, wantLanguage: "Go",
			wantVerdicts: map[string]domain.Verdict{domain.RuleEntryPoint: domain.VerdictFailed},
		},
		{
			name: "Go: мусор macOS не ломает разбор", size: 100,
			tree:       tree("go.mod", goMod, "main.go", goMain, "__MACOSX/._main.go", "\x00\x05\x16\x07", "app.exe", "MZ"),
			wantStatus: domain.StatusPassed, wantLanguage: "Go",
			wantVerdicts: map[string]domain.Verdict{domain.RuleSyntax: domain.VerdictPassed, domain.RuleNoJunk: domain.VerdictWarning},
		},
		{
			name: "C++: CMake и main", size: 100, tree: tree("CMakeLists.txt", "project(x)", "src/main.cpp", cppMain),
			wantStatus: domain.StatusPassed, wantLanguage: "C/C++",
			wantVerdicts: map[string]domain.Verdict{domain.RuleBuildFile: domain.VerdictPassed, domain.RuleEntryPoint: domain.VerdictPassed},
		},
		{
			name: "C++: нет main", size: 100, tree: tree("Makefile", "all:", "lib.cpp", "int add(int a, int b) { return a + b; }"),
			wantStatus: domain.StatusFailed, wantLanguage: "C/C++",
			wantVerdicts: map[string]domain.Verdict{domain.RuleEntryPoint: domain.VerdictFailed},
		},
		{
			name: "Java: Maven", size: 100,
			tree:       tree("pom.xml", "<project/>", "src/Main.java", "public class Main { public static void main(String[] args) {} }"),
			wantStatus: domain.StatusPassed, wantLanguage: "Java",
		},
		{
			name: "C#: csproj и Program.cs", size: 100,
			tree:       tree("App/App.csproj", "<Project/>", "App/Program.cs", "Console.WriteLine(\"hi\");"),
			wantStatus: domain.StatusPassed, wantLanguage: "C#",
		},
		{
			name: "Python: один файл без requirements", size: 100,
			tree:       tree("solution.py", "def solve():\n    pass\n\nif __name__ == \"__main__\":\n    solve()\n"),
			wantStatus: domain.StatusPassed, wantLanguage: "Python",
			wantVerdicts: map[string]domain.Verdict{domain.RuleBuildFile: domain.VerdictWarning, domain.RuleEntryPoint: domain.VerdictPassed},
		},
		{
			name: "Python: нет точки входа", size: 100, tree: tree("utils.py", "def f(): pass\n"),
			wantStatus: domain.StatusFailed, wantLanguage: "Python",
			wantVerdicts: map[string]domain.Verdict{domain.RuleEntryPoint: domain.VerdictFailed},
		},
		{
			name: "TypeScript: только замечания", size: 100, tree: tree("src/app.tsx", "export {}"),
			wantStatus: domain.StatusPassed, wantLanguage: "JavaScript/TypeScript",
			wantVerdicts: map[string]domain.Verdict{domain.RuleBuildFile: domain.VerdictWarning, domain.RuleEntryPoint: domain.VerdictWarning},
		},
		{
			name: "язык по большинству файлов", size: 100,
			tree:       tree("CMakeLists.txt", "", "main.cpp", cppMain, "a.cpp", "", "b.h", "", "gen.py", "print(1)"),
			wantStatus: domain.StatusPassed, wantLanguage: "C/C++",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			report := checker.Check(artifactOfSize(t, tc.size), tc.tree, tc.unpackErr)
			if report.GetStatus() != tc.wantStatus {
				t.Errorf("статус %s, ожидался %s; проверки: %+v", report.GetStatus(), tc.wantStatus, report.GetChecks())
			}
			if report.GetLanguage() != tc.wantLanguage {
				t.Errorf("язык %q, ожидался %q", report.GetLanguage(), tc.wantLanguage)
			}
			for rule, want := range tc.wantVerdicts {
				if got := verdictOf(report, rule); got != want {
					t.Errorf("правило %s: вердикт %q, ожидался %q", rule, got, want)
				}
			}
		})
	}
}

func TestCheckerReportsSize(t *testing.T) {
	checker := domain.NewDefaultBuildChecker()
	for size, want := range map[int64]string{512: "512 Б", 2048: "2.00 КБ", 3 << 20: "3.00 МБ"} {
		report := checker.Check(artifactOfSize(t, size), tree("main.py", "print(1)"), nil)
		if msg := report.GetChecks()[0].GetMessage(); !strings.Contains(msg, want) {
			t.Errorf("размер %d: сообщение %q, ожидалось «%s»", size, msg, want)
		}
	}
}

func TestSourceFile(t *testing.T) {
	file := domain.NewSourceFile(".\\dz\\Src\\Main.GO", []byte("x"))
	if file.GetPath() != "dz/Src/Main.GO" || file.GetBase() != "Main.GO" || file.GetExt() != ".go" {
		t.Errorf("путь %q, имя %q, расширение %q", file.GetPath(), file.GetBase(), file.GetExt())
	}
	if domain.NewSourceFile("../../etc/passwd", nil).GetPath() != "etc/passwd" {
		t.Error("путь с «..» должен нормализоваться внутрь корня")
	}

	ignored := []string{"__MACOSX/a.go", "dz/.idea/workspace.xml", "._main.go", "web/node_modules/x/index.js", ".DS_Store"}
	for _, p := range ignored {
		if !domain.NewSourceFile(p, nil).IsIgnored() {
			t.Errorf("%s должен считаться служебным мусором", p)
		}
	}
	output := []string{"bin/app", "obj/Debug/a.dll", "Main.class", "cmake-build-debug/x", "a.exe"}
	for _, p := range output {
		if !domain.NewSourceFile(p, nil).IsBuildOutput() {
			t.Errorf("%s должен считаться результатом сборки", p)
		}
	}
	if domain.NewSourceFile("src/main.go", nil).IsIgnored() || domain.NewSourceFile("src/main.go", nil).IsBuildOutput() {
		t.Error("обычный исходник не должен считаться мусором")
	}

	files := tree("App/App.CSPROJ", "", "README.md", "")
	if len(files.FindByBase("*.csproj")) != 1 || len(files.FindByBase("readme.md")) != 1 {
		t.Error("поиск по имени должен быть без учёта регистра и понимать «*.расширение»")
	}
	if got := files.GetFiles(); len(got) != 2 {
		t.Errorf("файлов %d, ожидалось 2", len(got))
	}
}
