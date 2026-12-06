package domain

import (
	"path"
	"slices"
	"strings"
)

// SourceFile — файл внутри сдачи: путь от корня архива и содержимое.
type SourceFile struct {
	path    string
	content []byte
}

// NewSourceFile нормализует путь: обратные слеши Windows → прямые, без «./» и ведущего «/».
func NewSourceFile(filePath string, content []byte) SourceFile {
	cleaned := path.Clean("/" + strings.ReplaceAll(filePath, "\\", "/"))
	return SourceFile{path: strings.TrimPrefix(cleaned, "/"), content: content}
}

// GetPath возвращает путь файла.
func (f SourceFile) GetPath() string {
	return f.path
}

// GetContent возвращает содержимое.
func (f SourceFile) GetContent() []byte {
	return f.content
}

// GetBase возвращает имя файла без папок.
func (f SourceFile) GetBase() string {
	return path.Base(f.path)
}

// GetExt возвращает расширение в нижнем регистре («.go»).
func (f SourceFile) GetExt() string {
	return strings.ToLower(path.Ext(f.path))
}

// IsIgnored — служебный мусор, который не участвует в проверках: папки IDE и систем контроля версий,
// node_modules, кэши Python и «._»-файлы, которые macOS кладёт в zip. Например, «__MACOSX/._main.go»
// — не исходник, и разбирать его как Go нельзя.
func (f SourceFile) IsIgnored() bool {
	base := f.GetBase()
	if strings.HasPrefix(base, "._") || base == ".DS_Store" || base == "Thumbs.db" {
		return true
	}
	for _, dir := range strings.Split(path.Dir(f.path), "/") {
		if slices.Contains(ignoredDirs, dir) {
			return true
		}
	}
	return false
}

// IsBuildOutput — результат сборки, который не нужно класть в сдачу.
func (f SourceFile) IsBuildOutput() bool {
	if slices.Contains(buildOutputExts, f.GetExt()) {
		return true
	}
	for _, dir := range strings.Split(path.Dir(f.path), "/") {
		if slices.Contains(buildOutputDirs, dir) || strings.HasPrefix(dir, "cmake-build-") {
			return true
		}
	}
	return false
}

var (
	ignoredDirs     = []string{"__MACOSX", ".git", ".idea", ".vscode", ".vs", "node_modules", "__pycache__", ".venv", "venv"}
	buildOutputDirs = []string{"bin", "obj", "target", "out", "dist"}
	buildOutputExts = []string{".exe", ".o", ".obj", ".class", ".pyc", ".dll", ".so", ".dylib", ".a", ".lib"}
)

// SourceTree — содержимое сдачи после распаковки.
type SourceTree struct {
	files []SourceFile
}

// NewSourceTree создаёт дерево из списка файлов.
func NewSourceTree(files []SourceFile) SourceTree {
	copied := make([]SourceFile, len(files))
	copy(copied, files)
	return SourceTree{files: copied}
}

// GetFiles возвращает копию списка файлов.
func (t SourceTree) GetFiles() []SourceFile {
	copied := make([]SourceFile, len(t.files))
	copy(copied, t.files)
	return copied
}

// Len возвращает число файлов.
func (t SourceTree) Len() int {
	return len(t.files)
}

// WithoutIgnored возвращает дерево без служебного мусора — именно его проверяют правила.
func (t SourceTree) WithoutIgnored() SourceTree {
	var kept []SourceFile
	for _, f := range t.files {
		if !f.IsIgnored() {
			kept = append(kept, f)
		}
	}
	return SourceTree{files: kept}
}

// FindByBase ищет файлы по имени без учёта регистра; «*.csproj» — по расширению.
func (t SourceTree) FindByBase(names ...string) []SourceFile {
	var found []SourceFile
	for _, f := range t.files {
		for _, name := range names {
			if matchesName(f, name) {
				found = append(found, f)
				break
			}
		}
	}
	return found
}

// FilterByExt возвращает файлы с одним из расширений.
func (t SourceTree) FilterByExt(exts ...string) []SourceFile {
	var found []SourceFile
	for _, f := range t.files {
		if slices.Contains(exts, f.GetExt()) {
			found = append(found, f)
		}
	}
	return found
}

func matchesName(f SourceFile, pattern string) bool {
	if strings.HasPrefix(pattern, "*.") {
		return f.GetExt() == strings.ToLower(pattern[1:])
	}
	return strings.EqualFold(f.GetBase(), pattern)
}
