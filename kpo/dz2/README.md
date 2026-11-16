# ПОС — Преподавательская Оценка Студентов

КПО, домашнее задание №2. Язык — Go 1.21+, стандартная библиотека.

## Запуск

```bash
go run . -demo                       # сквозной сценарий: студенты и критерии → оценки → итог → экспорт
go run .                             # интерактивный режим (help — список команд)
go run . -strategy=graded -decimals=1
go test ./...                        # юнит-тесты инвариантов, Domain Service и сквозной сценарий
```

Флаги:

| Флаг | Значение | По умолчанию |
|---|---|---|
| `-strategy` | правило итога: `all` — неоценённый критерий считается нулём, `graded` — учитываются только оценённые | `all` |
| `-decimals` | округление итога до N знаков | `2` |
| `-demo` | прогнать сквозной сценарий и выйти | выключен |

Команды консоли:

| Команда | Что делает |
|---|---|
| `student add <Фамилия> <Имя> [Отчество]` / `list` / `rename <id> <Фамилия> <Имя> [Отчество]` / `remove <id>` | студенты; отчество необязательно |
| `criterion add "<название>" <max> <вес>` / `list` / `remove <id>` | рубрикатор |
| `grade set <студент> <критерий> <балл> [комментарий]` | выставить оценку |
| `grade correct <оценка> <балл> [комментарий]` / `cancel <оценка>` / `list <студент>` | исправить, отменить, посмотреть |
| `final <студент\|all>` | итог с разбивкой по критериям |
| `export <csv\|json> <путь>` | выгрузка итогов |
| `demo`, `help`, `exit` | демонстрация, справка, выход (Ctrl+C и Ctrl+D тоже завершают работу) |

## 1. Ключевые решения

- Я выбрала Go и архитектуру **Ports & Adapters**: неявные интерфейсы Go позволяют объявлять порты в ядре и адаптеры подключатся довольно просто.
- Выделила **три агрегата** — `Student`, `Rubric`, `Statement` — связала их только по id. Все оценки лежат в `Statement`: инвариант "одна оценка на пару (студент, критерий)"" виден только там, где видны все оценки сразу.
- **Итог (`FinalGrade`) — Value Object, он нигде не хранится.** По ТЗ итог "получен из оценок", поэтому его всегда пересчитывает Domain Service.
- **Создание оценки закрыто фабрикой**: поля `Evaluation` неэкспортируемые, поэтому невалидная оценка не может появиться ни из одного места в коде.
- **Числа предметной области — отдельные типы** (`Score`, `MaxScore`, `Weight`, `Percent`): каждый проверяет своё правило в конструкторе.

## 2. Архитектура: Ports & Adapters (облегчённая)

```
dz2/
├── main.go                     точка входа: флаги, Ctrl+C, запуск консоли
└── internal/
    ├── domain/                 ядро: entity, Value Object, агрегаты, Domain Service, фабрика, стратегии, порты хранилищ
    ├── application/            use cases, фасад, DTO, маппер, входной и выходные порты
    ├── infrastructure/         адаптеры
    │   ├── console/            консольный UI (входной адаптер)
    │   ├── memory/             хранилища в памяти
    │   ├── export/             выгрузка в CSV и JSON
    │   └── system/             часы и генератор id
    └── di/                     DI-контейнер и composition root
```

```mermaid
flowchart LR
    I["infrastructure<br/>console, memory, export, system"] --> A["application<br/>use cases, facade, DTO, порты"]
    A --> D["domain<br/>entity, Value Object, domain service, порты хранилищ"]
    I -. "реализует порты" .-> D
    I -. "реализует порты" .-> A
    DI["di — composition root"] --> I
    DI --> A
    DI --> D
```

| Слой | Папка | Что внутри |
|---|---|---|
| Domain | `internal/domain` | сущности, Value Object, агрегаты, `FinalGradeCalculator`, `EvaluationFactory`, стратегии итога, порты `StudentRepository`, `RubricRepository`, `StatementRepository`. Ни консоли, ни файлов |
| Application | `internal/application` | use cases, `PosFacade`, DTO и маппер; входной порт `PosService`, выходные порты `Clock`, `IDGenerator`, `FinalGradeExporter` |
| Infrastructure | `internal/infrastructure` | консоль, хранилища в памяти, экспорт CSV/JSON, системные часы, генератор id |
| Composition root | `internal/di`, `main.go` | DI-контейнер и сборка графа объектов — единственное место, где известны конкретные типы |

**Зависимости направлены внутрь:** `domain` не импортирует ничего из проекта, `application` импортирует только `domain`, `infrastructure` зависит от портов. Консоль вызывает входной порт `PosService` (его реализует `PosFacade`), а хранилища, экспорт, часы и генератор id подключаются к выходным портам. Каждая папка в `infrastructure` — отдельный адаптер к своему порту: чтобы перейти на БД, достаточно добавить новый адаптер, не трогая домен и приложение.

## 3. Карта DDD


**Ubiquitous Language** — в коде те же слова, что у заказчика:

| Термин | Тип в коде |
|---|---|
| студент | `Student` |
| критерий (максимум и вес) | `Criterion` |
| рубрикатор | `Rubric` |
| оценка | `Evaluation` |
| ведомость | `Statement` |
| итог | `FinalGrade` |

```mermaid
classDiagram
direction LR

class Student {
    <<Entity, агрегат>>
    -id StudentID
    -name FullName
    +Rename(FullName)
}

class Rubric {
    <<Aggregate Root>>
    -title string
    -criteria List~Criterion~
    +AddCriterion(id, name, MaxScore, Weight) Criterion
    +RemoveCriterion(id)
    +RequireCriterion(id) Criterion
}
class Criterion {
    <<Entity>>
    -id CriterionID
    -name string
    -maxScore MaxScore
    -weight Weight
    +CheckScore(Score)
}

class Statement {
    <<Aggregate Root>>
    -evaluations List~Evaluation~
    +Grade(rubric, id, studentID, criterionID, Score, Comment, at) Evaluation
    +Correct(rubric, id, Score, Comment, at) Evaluation
    +Cancel(id)
    +EvaluationsOf(studentID) List~Evaluation~
    +RemoveAllOf(studentID)
    +HasEvaluationsFor(criterionID) bool
}
class Evaluation {
    <<Entity>>
    -id EvaluationID
    -studentID StudentID
    -criterionID CriterionID
    -score Score
    -comment Comment
    -gradedAt time
}
class EvaluationFactory {
    <<GoF Factory>>
    +Create(rubric, id, studentID, criterionID, Score, Comment, at) Evaluation
}

class FinalGradeCalculator {
    <<Domain Service>>
    -strategy ScoringStrategy
    +Calculate(studentID, rubric, evaluations) FinalGrade
}
class ScoringStrategy {
    <<interface, GoF Strategy>>
    +Compute(List~CriterionResult~) Percent
    +GetName() string
}
class WeightedAverageStrategy {
    неоценённый = 0
}
class GradedOnlyStrategy {
    только оценённые
}
class RoundingStrategy {
    <<GoF Decorator>>
    -inner ScoringStrategy
    -decimals int
}

class FinalGrade {
    <<Value Object>>
    -percent Percent
    -breakdown List~CriterionResult~
    -gradedCount int
    -totalCriteria int
}
class CriterionResult {
    <<Value Object>>
    -score Score
    -graded bool
    -maxScore MaxScore
    -weight Weight
}
class ValueObjects {
    <<Value Objects>>
    Score ≥ 0
    MaxScore > 0
    Weight > 0
    Percent 0..100
    FullName фамилия, имя, [отчество]
    Comment ≤ 500 символов
    StudentID, CriterionID, EvaluationID
}

class StudentRepository {
    <<Port>>
}
class RubricRepository {
    <<Port>>
}
class StatementRepository {
    <<Port>>
}

Rubric "1" *-- "0..*" Criterion
Statement "1" *-- "0..*" Evaluation
Statement --> EvaluationFactory : создаёт оценки через
EvaluationFactory ..> Rubric : RequireCriterion
EvaluationFactory ..> Criterion : CheckScore
Evaluation ..> Student : ссылка по id
Evaluation ..> Criterion : ссылка по id

FinalGradeCalculator --> ScoringStrategy
FinalGradeCalculator ..> FinalGrade : возвращает
FinalGrade *-- CriterionResult
ScoringStrategy <|.. WeightedAverageStrategy
ScoringStrategy <|.. GradedOnlyStrategy
ScoringStrategy <|.. RoundingStrategy
RoundingStrategy o-- ScoringStrategy : оборачивает

StudentRepository ..> Student
RubricRepository ..> Rubric
StatementRepository ..> Statement
```

Три агрегата — `Student`, `Rubric`, `Statement` — связаны только по id. Геттеры на схеме опущены, чтобы она оставалась читаемой; рамка `ValueObjects` — сводка мелких VO, а не отдельный класс в коде.

**Агрегаты** (ссылки между ними только по id):
- `Student` — отдельный агрегат-справочник.
- `Rubric` (корень) → `Criterion`. Инварианты: названия критериев уникальны без учёта регистра, максимум и вес больше нуля.
- `Statement` (корень) → `Evaluation`. Инвариант: не больше одной оценки на пару (студент, критерий).

**Entity и Value Object:**
- **Entity** — `Student`, `Criterion`, `Evaluation`: у них есть id и жизненный цикл (их переименовывают, исправляют, отменяют).
- **Value Object** — `Score`, `MaxScore`, `Weight`, `Percent`, `FullName`, `Comment`, `StudentID`, `CriterionID`, `EvaluationID`, `FinalGrade`, `CriterionResult`: без идентичности, неизменяемые, сравниваются по значению.
- Value Object с правилом сделаны структурами с приватным полем и конструктором (`type Score struct{ value float64 }`), поэтому обойти проверку извне пакета нельзя. Идентификаторы — простые типы на основе строки (`type StudentID string`): правила у них нет, нужна только типобезопасность.

**Где охраняются инварианты:**

| Правило | Где |
|---|---|
| балл ≥ 0, максимум > 0, вес > 0, процент в [0, 100] | конструкторы Value Object |
| ФИО: фамилия и имя обязательны, отчество — по желанию; части из букв, внутри допустимы дефис и апостроф | `NewFullName` |
| балл не выше максимума критерия | `Criterion.CheckScore` (вызывается из `EvaluationFactory` и `Statement.Correct`) |
| оценка только по критерию из рубрикатора | `Rubric.RequireCriterion` (вызывается из `EvaluationFactory`) |
| одна оценка на пару (студент, критерий) | `Statement.Grade` |
| нельзя удалить критерий, по которому есть оценки | `RubricUseCase.RemoveCriterion` (правило на стыке агрегатов) |
| оценку ставят только существующему студенту | `GradingUseCase` (правило на стыке агрегатов) |
| итог согласован с текущими оценками | `FinalGradeCalculator` (Domain Service) |

Путь команды `grade set S1 C1 8` — видно, на каком шаге ловится каждое нарушение правил:

```mermaid
sequenceDiagram
    participant C as Console
    participant F as PosFacade
    participant U as GradingUseCase
    participant R as Репозитории
    participant S as Statement
    participant EF as EvaluationFactory
    participant RB as Rubric

    C->>F: SetGrade("S1", "C1", 8, "")
    F->>U: Set(...)
    U->>R: FindByID(S1) — студент существует?
    U->>U: NewScore(8), NewComment("") — балл ≥ 0?
    U->>R: загрузить рубрикатор и ведомость
    U->>S: Grade(rubric, E1, S1, C1, score, comment, now)
    S->>S: нет ли уже оценки (S1, C1)?
    S->>EF: Create(...)
    EF->>RB: RequireCriterion(C1) — критерий в рубрикаторе?
    EF->>EF: criterion.CheckScore(score) — балл ≤ максимума?
    EF-->>S: Evaluation
    S-->>U: Evaluation
    U->>R: Save(statement)
    U-->>F: EvaluationDTO
    F-->>C: EvaluationDTO → вывод
```

**Repository (порты):** `StudentRepository`, `RubricRepository`, `StatementRepository` объявлены в `domain`, реализованы в `infrastructure/memory`.

**Domain Service:** `FinalGradeCalculator` — расчёт итога не принадлежит ни студенту, ни критерию, ни оценке: ему нужны рубрикатор и оценки одновременно.

## 4. Паттерны GoF

| Группа | Паттерн | Где | Какую боль закрывает |
|---|---|---|---|
| Порождающий | Factory | `domain.EvaluationFactory` | единая точка создания оценки: проверяет, что критерий есть в рубрикаторе и балл в его пределах |
| Структурный | Decorator | `domain.RoundingStrategy` | округление поверх любой стратегии итога без правки базовых; так же добавляются штрафы и бонусы |
| Структурный | Facade | `application.PosFacade` | консоль обращается к одной точке входа и не склеивает сценарии сама |
| Поведенческий | Strategy | `domain.ScoringStrategy`: `WeightedAverageStrategy`, `GradedOnlyStrategy` | сменяемое правило итога: неоценённый критерий считается нулём или не учитывается (флаг `-strategy`) |

Пример разницы стратегий: ДЗ 10/10 (вес 3), семинары не оценены (вес 2), контрольная 12/20 (вес 5).
`WeightedAverageStrategy`: (3·1 + 2·0 + 5·0,6) / 10 = 60%. `GradedOnlyStrategy`: (3·1 + 5·0,6) / 8 = 75%.

## 5. DI-контейнер

`internal/di/container.go` — небольшой контейнер: `Provide[T]` регистрирует фабрику, `Resolve[T]` создаёт единственный экземпляр и обнаруживает циклические зависимости. Граф собирается в `di.Build` (`wiring.go`); потребители получают интерфейсы , а не конкретные реализации.

## 6. Тесты

28 тестов во всех слоях; запуск — `go test ./...`, покрытие кода — около 87%.

| Файл | Что проверяет |
|---|---|
| `internal/domain/domain_test.go` | инварианты VO, проверку ФИО и названий критериев, рубрикатор, фабрику оценок, ведомость (выставление, исправление, отмена), Domain Service с обеими стратегиями и декоратором округления |
| `internal/application/usecases_test.go` | сценарии приложения: добавление, переименование и удаление студента вместе с его оценками; ошибки рубрикатора и запрет удалить критерий с оценками; выставление, исправление и отмена оценки; итог при полном и неполном наборе оценок; экспорт |
| `internal/infrastructure/console/console_test.go` | консоль через весь стек: демонстрация доходит до конца и создаёт файлы CSV/JSON, повторный запуск демо отклоняется, работа завершается по `exit`, концу ввода и сигналу; команды, подсказки и сообщения об ошибках |
| `internal/infrastructure/console/tokenize_test.go` | разбор строки команды: пробелы, кавычки, апостроф внутри слова, незакрытая кавычка; разбор чисел, в том числе с запятой |
| `internal/di/di_test.go` | сквозной сценарий через DI-контейнер, экспорт CSV/JSON, выбор стратегии итога, ошибки контейнера |

Как устроены тесты:

- **Тесты приложения не трогают консоль и диск.** Use case'ы собираются из хранилищ в памяти, а вместо системных часов и записи в файл подставляются тестовые реализации тех же портов (`Clock`, `FinalGradeExporter`). Так проверяется логика сценариев, и заодно видно, что порты действительно позволяют заменять адаптеры.
- **Тесты консоли пишут вывод в буфер**, а не на экран: консоль получает `io.Writer` снаружи, поэтому в тесте вместо `os.Stdout` передаётся `strings.Builder`. Демонстрация запускается во временной папке, чтобы экспорт не оставлял файлов в проекте.
- **У консоли два тестовых файла.** `tokenize` — внутренняя функция, её тест лежит в пакете `console`. Тест демонстрации собирает консоль через `di.Build`, а пакет `di` сам импортирует `console`, поэтому этот тест вынесен во внешний пакет `console_test`, чтобы не было цикла импортов.

Полезные команды:

```bash
go test -v ./...                 # тесты с подробным выводом
go test -coverpkg=./... -coverprofile=cover.out ./...
```

## 7. Консоль и надёжность

- Ошибки домена содержат контекст (балл, максимум, критерий, id существующей оценки), а консоль добавляет подсказку, что делать дальше.
- Списки выводятся таблицами с заголовками; в оценках видны названия критериев и дата выставления.
- Ctrl+C или SIGTERM — мягкое завершение (текущая команда доделывается), повторный Ctrl+C завершает процесс сразу. Ctrl+D тоже корректно завершает работу.
- Кодстайл единый: код отформатирован `gofmt`, геттеры называются `Get…` (`GetID`, `GetName`, `GetValue`), логические — `Is…` (`IsGraded`), действия — глаголами предметной области (`Rename`, `Grade`, `Correct`, `Cancel`).
- Экспорт атомарный: запись во временный файл и переименование, поэтому прерывание не оставляет недописанный файл. В CSV добавлен BOM, чтобы Excel правильно открывал кириллицу.

## 8. Допущения и ограничения

- Один курс, один рубрикатор, одна ведомость.
- Хранилище в памяти: данные живут до выхода из программы, итоги сохраняются экспортом в CSV/JSON.
- Итог — взвешенное среднее в процентах, дополнительно показывается по десятибалльной шкале.
- ФИО вводится как «Фамилия Имя» или «Фамилия Имя Отчество»; составные части пишутся через дефис (Анна-Мария), ФИО из четырёх и более слов не поддерживается.
- Названия с пробелами берутся в двойные кавычки: `criterion add "Домашние задания" 10 3`.

Известные ограничения (осознанные в рамках ТЗ):
- `RubricRepository.Get()` и `StatementRepository.Get()` без id — для нескольких курсов порты получат `CourseID`;
- `Statement` — один агрегат на все оценки: для БД и конкурентного доступа его стоило бы разбить;
- id выдаёт счётчик в памяти: для постоянного хранилища понадобятся UUID;
- удаление студента — два сохранения (`Student` и `Statement`) без транзакции: с БД понадобился бы Unit of Work.

## 9. Как расширять

- **Пересдачи:** `Evaluation` получает номер попытки, инвариант `Statement` меняется на «одна оценка на попытку», а выбор попытки для итога — новая стратегия.
- **Несколько курсов:** `Rubric` и `Statement` привязываются к `CourseID`.
- **Новое правило итога:** новая реализация `ScoringStrategy` или декоратор и одна строка в `di.Build`.
- **Новое хранилище или формат выгрузки:** новый адаптер к существующему порту, домен не меняется.
- **Импорт ведомостей:** порт импорта в `application` и адаптеры CSV/JSON — здесь уместен Template Method (общий каркас, разный парсинг).

## 10. Роль ИИ

ИИ (Claude) я использовала как инструмент на всех этапах, за понимание и качество решения отвечаю сама.


**Чем помогал ИИ:**
- написал тестовые файлы;
- помогал писать README;
- помогал писать код для UML схем
- проверял код: находил ошибки сборки и несоответствия после моих переименований;
- объяснял тонкости работы Go (срезы, интерфейсы, `defer`, получатели методов, сравнение с C++) и принципы использованных паттернов.
