package console

import (
	"context"
	"fmt"
)

// demoScript — сквозной сценарий: студенты и критерии → оценки → итог → экспорт
// Включает заведомо неверные команды, чтобы показать защиту инвариантов.
var demoScript = []string{
	`student add Иванов Иван Иванович`,
	`student add Петрова Анна`,
	`criterion add "Домашние задания" 10 3`,
	`criterion add "Работа на семинарах" 10 2`,
	`criterion add "Контрольная" 20 5`,
	`criterion list`,
	`grade set S1 C1 8 Хорошая работа`,
	`grade set S1 C2 9`,
	`grade set S1 C3 15 Ошибка в задаче 3`,
	`grade set S2 C1 10`,
	`grade set S2 C3 12`,
	`grade set S2 C2 11`, // балл выше максимума критерия
	`grade set S1 C9 5`,  // критерия нет в рубрикаторе
	`grade set S1 C1 7`,  // повторная оценка по той же паре
	`grade set S9 C1 5`,  // студента нет
	`grade correct E1 9 Пересмотрено после апелляции`,
	`grade cancel E5`,
	`grade list S1`,
	`final S1`,
	`final all`,
	`export csv out/final.csv`,
	`export json out/final.json`,
}

func (c *Console) Demo(ctx context.Context) {
	students, err1 := c.facade.ListStudents()
	criteria, err2 := c.facade.ListCriteria()
	if err1 != nil || err2 != nil || len(students) > 0 || len(criteria) > 0 {
		fmt.Fprintln(c.out, "Демонстрация запускается только на пустых данных: перезапустите программу (или go run . -demo).")
		return
	}
	fmt.Fprintln(c.out, "=== Демонстрация: сквозной сценарий ===")
	for _, line := range demoScript {
		if ctx.Err() != nil {
			fmt.Fprintln(c.out, "=== Демонстрация прервана ===")
			return
		}
		fmt.Fprintln(c.out, "pos>", line)
		c.Execute(line)
	}
	fmt.Fprintln(c.out, "=== Конец демонстрации ===")
}
