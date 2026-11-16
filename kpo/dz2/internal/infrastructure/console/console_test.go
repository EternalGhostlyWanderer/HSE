// Тесты консоли через весь стек: консоль собирается из настоящего DI-контейнера,
// ввод подаётся строкой, вывод пишется в буфер вместо экрана.
//
// Пакет console_test (внешний), а не console: тесту нужен di.Build, а пакет di
// сам импортирует console — из внутреннего тестового пакета был бы цикл импортов.
package console_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"dz2/internal/di"
	"dz2/internal/infrastructure/console"
)

// newConsole собирает консоль с вводом input; весь вывод попадает в out.
func newConsole(t *testing.T, input string) (*console.Console, *strings.Builder) {
	t.Helper()
	c, err := di.Build(di.Config{Strategy: "all", Decimals: 2})
	if err != nil {
		t.Fatal(err)
	}
	out := &strings.Builder{}
	return di.NewConsole(c, strings.NewReader(input), out), out
}

// inTempDir переводит тест во временную папку, чтобы экспорт не мусорил в проекте.
func inTempDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })
	return dir
}

func mustContain(t *testing.T, out string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(out, p) {
			t.Errorf("в выводе нет %q\n--- вывод ---\n%s", p, out)
		}
	}
}

func TestDemoRunsToTheEnd(t *testing.T) {
	inTempDir(t)
	ui, out := newConsole(t, "")

	ui.Demo(context.Background())

	mustContain(t, out.String(),
		"=== Демонстрация: сквозной сценарий ===",
		"Студент добавлен: S1",
		"Критерий добавлен: C3",
		"балл выходит за пределы критерия", // инвариант: балл не больше максимума
		"критерия нет в рубрикаторе",       // инвариант: только критерии из рубрикатора
		"уже выставлена оценка",            // инвариант: одна оценка на пару
		"студент не найден",
		"Оценка E1 исправлена",
		"Итого:",
		"Итоги выгружены: 2 студ.",
		"=== Конец демонстрации ===",
	)
	for _, f := range []string{"out/final.csv", "out/final.json"} {
		if info, err := os.Stat(f); err != nil || info.Size() == 0 {
			t.Errorf("демо должно выгрузить %s: %v", f, err)
		}
	}
}

func TestDemoRefusesNonEmptyData(t *testing.T) {
	inTempDir(t)
	ui, out := newConsole(t, "")

	ui.Demo(context.Background())
	out.Reset()
	ui.Demo(context.Background()) // второй запуск на уже заполненных данных

	mustContain(t, out.String(), "только на пустых данных")
	if strings.Contains(out.String(), "Конец демонстрации") {
		t.Error("повторное демо не должно выполняться")
	}
}

func TestDemoStopsOnCancelledContext(t *testing.T) {
	inTempDir(t)
	ui, out := newConsole(t, "")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // как будто Ctrl+C нажали до начала

	ui.Demo(ctx)

	mustContain(t, out.String(), "Демонстрация прервана")
}

func TestRunFinishes(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"команда exit", "help\nexit\n", "До свидания!"},
		{"конец ввода (Ctrl+D)", "help\n", "Ввод закончен."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui, out := newConsole(t, tc.input)
			ui.Run(context.Background())
			mustContain(t, out.String(), "Команды:", tc.want)
		})
	}
}

func TestRunStopsOnSignal(t *testing.T) {
	ui, out := newConsole(t, "help\n")
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // сигнал завершения пришёл раньше, чем пользователь что-то ввёл

	ui.Run(ctx)

	mustContain(t, out.String(), "Получен сигнал завершения.")
}

func TestExecuteCommands(t *testing.T) {
	ui, out := newConsole(t, "")
	run := func(line string) string {
		out.Reset()
		if ui.Execute(line) {
			t.Fatalf("%q не должна завершать работу", line)
		}
		return out.String()
	}

	// пустая строка ничего не выводит
	if got := run("   "); got != "" {
		t.Errorf("пустая строка: %q", got)
	}

	// название в кавычках — одно слово-аргумент
	mustContain(t, run(`criterion add "Домашние задания" 10 3`), "«Домашние задания»")
	mustContain(t, run(`criterion add "ДЗ 2" 10 оч`), "вес", "не число")
	mustContain(t, run(`criterion add "Без конца 10 3`), "не закрыта кавычка")

	// студенты
	mustContain(t, run("student add Иванов Иван Иванович"), "Студент добавлен: S1  Иванов Иван Иванович")
	mustContain(t, run("student add Иванов"), "Ошибка:")
	mustContain(t, run("student rename S1 Петров Пётр"), "Переименован: S1  Петров Пётр")
	mustContain(t, run("student list"), "ID", "ФИО", "Петров Пётр")

	// оценки и подсказки
	mustContain(t, run("grade set S1 C1 8 молодец"), "Оценка E1 выставлена")
	mustContain(t, run("grade set S1 C1 9"), "уже выставлена оценка", "Подсказка:", "grade correct")
	mustContain(t, run("grade set S1 C1 abc"), "балл", "не число")
	mustContain(t, run("grade list S1"), "Домашние задания (C1)", "молодец")
	mustContain(t, run("criterion remove C1"), "по критерию уже выставлены оценки", "grade cancel")
	mustContain(t, run("final S1"), "Итого: 80.00%")
	mustContain(t, run("grade cancel E1"), "Оценка E1 отменена.")
	mustContain(t, run("grade list S1"), "оценок пока нет")

	// ошибки ввода
	mustContain(t, run("final S9"), "студент не найден", "student list")
	mustContain(t, run("export xml a.xml"), "неизвестный формат экспорта")
	mustContain(t, run("grade"), "неверные аргументы")
	mustContain(t, run("foo"), "неизвестная команда", "help")

	// удаление
	mustContain(t, run("student remove S1"), "удалён вместе с его оценками")
	mustContain(t, run("final all"), "Студентов пока нет.")

	// exit — единственная команда, которая завершает работу
	if !ui.Execute("exit") {
		t.Error("exit должна завершать работу")
	}
}
