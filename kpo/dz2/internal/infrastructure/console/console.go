// Package console — адаптер UI
package console

import (
	"bufio"
	"context"
	"dz2/internal/application"
	"dz2/internal/domain"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"
	"unicode"
)

type Console struct {
	facade application.PosService
	in     io.Reader
	out    io.Writer
	ctx    context.Context
}

func New(f application.PosService, in io.Reader, out io.Writer) *Console {
	return &Console{facade: f, in: in, out: out, ctx: context.Background()}
}

const help = "Команды:\n" +
	"  student add <Фамилия> <Имя> [Отчество]\n" +
	"  student list                    список студентов\n" +
	"  student rename <id> <Фамилия> <Имя> [Отчество]\n" +
	"  student remove <id>             удалить студента (и его оценки)\n" +
	"  criterion add \"<название>\" <max> <вес>\n" +
	"  criterion list                  рубрикатор\n" +
	"  criterion remove <id>           удалить критерий (если нет оценок)\n" +
	"  grade set <студент> <критерий> <балл> [комментарий]\n" +
	"  grade correct <оценка> <балл> [комментарий]\n" +
	"  grade cancel <оценка>\n" +
	"  grade list <студент>\n" +
	"  final <студент|all>             итог\n" +
	"  export <csv|json> <путь>        выгрузка итогов\n" +
	"  demo                            сквозной сценарий\n" +
	"  help | exit                     (Ctrl+C / Ctrl+D тоже завершают работу)"

const farewell = "Данные хранятся только в памяти; чтобы сохранить итоги, используйте export."

// Run — интерактивный цикл. Завершается по exit, концу ввода (Ctrl+D)
// или отмене ctx (Ctrl+C / SIGTERM): текущая команда при этом доделывается
func (c *Console) Run(ctx context.Context) {
	c.ctx = ctx
	fmt.Fprintln(c.out, "ПОС — Преподавательская Оценка Студентов.")
	fmt.Fprintln(c.out, "Правило итога:", c.facade.GetStrategyName())
	fmt.Fprintln(c.out, "Введите help для списка команд.")

	lines := make(chan string)
	go func() {
		defer close(lines)
		sc := bufio.NewScanner(c.in)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
	}()

	for {
		if ctx.Err() != nil {
			c.bye("Получен сигнал завершения.")
			return
		}
		fmt.Fprint(c.out, "pos> ")
		select {
		case <-ctx.Done():
			c.bye("Получен сигнал завершения.")
			return
		case line, ok := <-lines:
			if !ok {
				c.bye("Ввод закончен.")
				return
			}
			if c.Execute(line) {
				c.bye("До свидания!")
				return
			}
		}
	}
}

func (c *Console) bye(reason string) {
	fmt.Fprintln(c.out, "\n"+reason, farewell)
}

// Execute выполняет одну строку; возвращает true, если нужно выйти
func (c *Console) Execute(line string) (quit bool) {
	tokens, err := tokenize(line)
	if err != nil {
		c.fail(err)
		return false
	}
	if len(tokens) == 0 {
		return false
	}
	var cmdErr error
	switch strings.ToLower(tokens[0]) {
	case "exit", "quit":
		return true
	case "help":
		fmt.Fprintln(c.out, help)
	case "student":
		cmdErr = c.student(tokens[1:])
	case "criterion":
		cmdErr = c.criterion(tokens[1:])
	case "grade":
		cmdErr = c.grade(tokens[1:])
	case "final":
		cmdErr = c.final(tokens[1:])
	case "export":
		cmdErr = c.export(tokens[1:])
	case "demo":
		c.Demo(c.ctx)
	default:
		cmdErr = fmt.Errorf("неизвестная команда %q", tokens[0])
		fmt.Fprintln(c.out, "Ошибка:", cmdErr)
		fmt.Fprintln(c.out, "  Подсказка: help — список команд")
		return false
	}
	if cmdErr != nil {
		c.fail(cmdErr)
	}
	return false
}

// ошибки и подсказки

var errUsage = errors.New("неверные аргументы")

func usage(format string) error { return fmt.Errorf("%w. Формат: %s", errUsage, format) }

func (c *Console) fail(err error) {
	fmt.Fprintln(c.out, "Ошибка:", err)
	if h := c.hint(err); h != "" {
		fmt.Fprintln(c.out, "  Подсказка:", h)
	}
}

func (c *Console) hint(err error) string {
	switch {
	case errors.Is(err, domain.ErrCriterionNotFound):
		if list, e := c.facade.ListCriteria(); e == nil && len(list) == 0 {
			return "рубрикатор пуст, сначала добавьте критерий: criterion add \"<название>\" <max> <вес>"
		}
		return "список критериев: criterion list"
	case errors.Is(err, domain.ErrStudentNotFound):
		return "список студентов: student list"
	case errors.Is(err, domain.ErrDuplicateEvaluation):
		return "чтобы изменить балл: grade correct <оценка> <балл>"
	case errors.Is(err, domain.ErrEvaluationNotFound):
		return "оценки студента: grade list <студент>"
	case errors.Is(err, domain.ErrCriterionInUse):
		return "сначала отмените оценки по этому критерию: grade cancel <оценка>"
	case errors.Is(err, domain.ErrScoreOutOfRange):
		return "максимум по критерию: criterion list"
	}
	return ""
}

// вывод таблиц

func (c *Console) table(headers []string, rows [][]string) {
	tw := tabwriter.NewWriter(c.out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "  "+strings.Join(headers, "\t"))
	for _, r := range rows {
		fmt.Fprintln(tw, "  "+strings.Join(r, "\t"))
	}
	tw.Flush()
}

func f2(v float64) string { return fmt.Sprintf("%.2f", v) }

// команды

func (c *Console) student(a []string) error {
	if len(a) == 0 {
		return usage("student add|list|rename|remove")
	}
	switch a[0] {
	case "add":
		if len(a) < 2 {
			return usage("student add <Фамилия> <Имя> [Отчество]")
		}
		s, err := c.facade.AddStudent(strings.Join(a[1:], " "))
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Студент добавлен: %s  %s\n", s.ID, s.Name)
	case "list":
		list, err := c.facade.ListStudents()
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Fprintln(c.out, "Студентов пока нет. Добавьте: student add <Фамилия> <Имя> [Отчество]")
			return nil
		}
		rows := make([][]string, 0, len(list))
		for _, s := range list {
			rows = append(rows, []string{s.ID, s.Name})
		}
		c.table([]string{"ID", "ФИО"}, rows)
	case "rename":
		if len(a) < 3 {
			return usage("student rename <id> <Фамилия> <Имя> [Отчество]")
		}
		s, err := c.facade.RenameStudent(a[1], strings.Join(a[2:], " "))
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Переименован: %s  %s\n", s.ID, s.Name)
	case "remove":
		if len(a) != 2 {
			return usage("student remove <id>")
		}
		if err := c.facade.RemoveStudent(a[1]); err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Студент %s удалён вместе с его оценками.\n", a[1])
	default:
		return usage("student add|list|rename|remove")
	}
	return nil
}

func (c *Console) criterion(a []string) error {
	if len(a) == 0 {
		return usage("criterion add|list|remove")
	}
	switch a[0] {
	case "add":
		if len(a) != 4 {
			return usage("criterion add \"<название>\" <max> <вес>")
		}
		max, err := parseNumber(a[2], "максимум")
		if err != nil {
			return err
		}
		w, err := parseNumber(a[3], "вес")
		if err != nil {
			return err
		}
		cr, err := c.facade.AddCriterion(a[1], max, w)
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Критерий добавлен: %s  «%s» (максимум %s, вес %s)\n", cr.ID, cr.Name, f2(cr.MaxScore), f2(cr.Weight))
	case "list":
		list, err := c.facade.ListCriteria()
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Fprintln(c.out, "Рубрикатор пуст. Добавьте: criterion add \"<название>\" <max> <вес>")
			return nil
		}
		rows := make([][]string, 0, len(list))
		for _, cr := range list {
			rows = append(rows, []string{cr.ID, cr.Name, f2(cr.MaxScore), f2(cr.Weight)})
		}
		c.table([]string{"ID", "Критерий", "Максимум", "Вес"}, rows)
	case "remove":
		if len(a) != 2 {
			return usage("criterion remove <id>")
		}
		if err := c.facade.RemoveCriterion(a[1]); err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Критерий %s удалён.\n", a[1])
	default:
		return usage("criterion add|list|remove")
	}
	return nil
}

func (c *Console) grade(a []string) error {
	if len(a) == 0 {
		return usage("grade set|correct|cancel|list")
	}
	switch a[0] {
	case "set":
		if len(a) < 4 {
			return usage("grade set <студент> <критерий> <балл> [комментарий]")
		}
		score, err := parseNumber(a[3], "балл")
		if err != nil {
			return err
		}
		ev, err := c.facade.SetGrade(a[1], a[2], score, strings.Join(a[4:], " "))
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Оценка %s выставлена: студент %s, критерий «%s», балл %s\n",
			ev.ID, ev.StudentID, ev.CriterionName, f2(ev.Score))
	case "correct":
		if len(a) < 3 {
			return usage("grade correct <оценка> <балл> [комментарий]")
		}
		score, err := parseNumber(a[2], "балл")
		if err != nil {
			return err
		}
		ev, err := c.facade.CorrectGrade(a[1], score, strings.Join(a[3:], " "))
		if err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Оценка %s исправлена: критерий «%s», новый балл %s\n", ev.ID, ev.CriterionName, f2(ev.Score))
	case "cancel":
		if len(a) != 2 {
			return usage("grade cancel <оценка>")
		}
		if err := c.facade.CancelGrade(a[1]); err != nil {
			return err
		}
		fmt.Fprintf(c.out, "Оценка %s отменена.\n", a[1])
	case "list":
		if len(a) != 2 {
			return usage("grade list <студент>")
		}
		list, err := c.facade.ListGrades(a[1])
		if err != nil {
			return err
		}
		if len(list) == 0 {
			fmt.Fprintf(c.out, "У студента %s оценок пока нет.\n", a[1])
			return nil
		}
		rows := make([][]string, 0, len(list))
		for _, e := range list {
			rows = append(rows, []string{
				e.ID,
				fmt.Sprintf("%s (%s)", e.CriterionName, e.CriterionID),
				f2(e.Score),
				e.GradedAt.Format("02.01.2006 15:04"),
				e.Comment,
			})
		}
		c.table([]string{"Оценка", "Критерий", "Балл", "Выставлена", "Комментарий"}, rows)
	default:
		return usage("grade set|correct|cancel|list")
	}
	return nil
}

func (c *Console) final(a []string) error {
	if len(a) != 1 {
		return usage("final <студент|all>")
	}
	if strings.EqualFold(a[0], "all") {
		all, err := c.facade.CalculateAllFinals()
		if err != nil {
			return err
		}
		if len(all) == 0 {
			fmt.Fprintln(c.out, "Студентов пока нет.")
			return nil
		}
		rows := make([][]string, 0, len(all))
		incomplete := false
		for _, g := range all {
			if g.Graded < g.Total {
				incomplete = true
			}
			rows = append(rows, []string{
				g.StudentID, g.StudentName,
				f2(g.Percent) + "%", f2(g.OutOfTen),
				fmt.Sprintf("%d из %d", g.Graded, g.Total),
			})
		}
		c.table([]string{"ID", "ФИО", "Итог", "Из 10", "Оценено критериев"}, rows)
		c.incompleteNote(incomplete)
		return nil
	}

	g, err := c.facade.CalculateFinal(a[0])
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "Итог студента %s (%s):\n", g.StudentID, g.StudentName)
	rows := make([][]string, 0, len(g.Breakdown))
	for _, b := range g.Breakdown {
		score := "не оценён"
		if b.Graded {
			score = fmt.Sprintf("%s из %s", f2(b.Score), f2(b.MaxScore))
		}
		rows = append(rows, []string{b.CriterionName, score, f2(b.Weight)})
	}
	c.table([]string{"Критерий", "Балл", "Вес"}, rows)
	fmt.Fprintf(c.out, "  Итого: %s%% (%s из 10), оценено критериев: %d из %d\n",
		f2(g.Percent), f2(g.OutOfTen), g.Graded, g.Total)
	c.incompleteNote(g.Graded < g.Total)
	return nil
}

func (c *Console) incompleteNote(incomplete bool) {
	if incomplete {
		fmt.Fprintln(c.out, "  Внимание: оценены не все критерии. Правило подсчёта:", c.facade.GetStrategyName())
	}
}

func (c *Console) export(a []string) error {
	if len(a) != 2 {
		return usage("export <csv|json> <путь>")
	}
	n, err := c.facade.ExportFinals(strings.ToLower(a[0]), a[1])
	if err != nil {
		return err
	}
	fmt.Fprintf(c.out, "Итоги выгружены: %d студ. → %s\n", n, a[1])
	return nil
}

//разбор ввода

func parseNumber(s, what string) (float64, error) {
	v, err := strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64)
	if err != nil {
		return 0, fmt.Errorf("%s: %q — не число", what, s)
	}
	return v, nil
}

// tokenize делит строку по пробелам, учитывая двойные кавычки
func tokenize(line string) ([]string, error) {
	var tokens []string
	var cur strings.Builder
	inQuote, has := false, false
	flush := func() {
		if has {
			tokens = append(tokens, cur.String())
			cur.Reset()
			has = false
		}
	}
	for _, r := range line {
		switch {
		case r == '"':
			inQuote = !inQuote
			has = true
		case unicode.IsSpace(r) && !inQuote:
			flush()
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if inQuote {
		return nil, errors.New("не закрыта кавычка")
	}
	flush()
	return tokens, nil
}
