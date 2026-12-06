# ВышBuild — ДЗ №3 по КПО

**«Если зелёное — можно спать».** Серверная часть для проверки сдач «на сборку»: файл сохраняется, синхронно проверяется, по нему формируется отчёт. Преподаватель видит сводку по заданию: зелёные билды, красные, архивы из одного README.

Стек: три сервиса на Go 1.21, PostgreSQL 16, Docker Compose, синхронный REST/JSON.

| Карточка зелёного билда | Карточка красного билда | Табло задания |
|---|---|---|
| ![зелёная карточка](docs/card-passed.png) | ![красная карточка](docs/card-failed.png) | ![табло](docs/board.png) |

## Содержание

1. [Запуск](#1-запуск)
2. [Архитектура и ответственность сервисов](#2-архитектура-и-ответственность-сервисов)
3. [Сценарий сдачи end-to-end](#3-сценарий-сдачи-end-to-end)
4. [Что происходит, если storage или analysis недоступен](#4-что-происходит-если-storage-или-analysis-недоступен)
5. [Алгоритм «проверки на сборку» и почему он такой](#5-алгоритм-проверки-на-сборку-и-почему-он-такой)
6. [Карта DDD](#6-карта-ddd)
7. [Паттерны GoF](#7-паттерны-gof)
8. [DI-контейнер](#8-di-контейнер)
9. [Тесты](#9-тесты)
10. [Надёжность и кодстайл](#10-надёжность-и-кодстайл)
11. [Допущения и известные ограничения](#11-допущения-и-известные-ограничения)
12. [Как расширять (для защиты)](#12-как-расширять-для-защиты)
13. [Роль ИИ](#13-роль-ии)

---

## 1. Запуск

### Через Docker (основной способ)

```powershell
go mod tidy                 # один раз: скачает драйвер lib/pq и создаст go.sum (его нужно закоммитить)
docker compose up --build
```

После старта:

| Что | Адрес |
|---|---|
| Swagger UI | http://localhost:8080/docs |
| Спецификация OpenAPI | http://localhost:8080/openapi.yaml (файл — `api/openapi.yaml`) |
| Табло задания | http://localhost:8080/assignments/dz-3/board |
| Состояние системы | http://localhost:8080/health |

Наружу открыт только gateway; storage и analysis доступны лишь внутри сети compose.

### Без Docker

Нужен только Go, данные хранятся в памяти (`-db=memory` по умолчанию). Три терминала:

```powershell
go run ./storage
go run ./analysis
go run ./gateway
```

#### Пример сдачи из консоли

```powershell
curl.exe -F student_id=aaivanova -F assignment_id=dz-3 -F file=@samples/ok-go.zip http://localhost:8080/submissions
```

### Postman

API покрыто Postman-коллекцией `api/vyshbuild.postman_collection.json` (требование задания, наряду со Swagger). Папки 1–5 содержат 22 запроса с автотестами: при запуске на чистой базе все тесты проходят. Красные билды в папке 1 — ожидаемый результат проверки, тесты на них тоже проходят. Папка 6 «Сбои» запускается вручную при остановленном analysis или storage: ответ 503 с понятным текстом.

| Папка | Что показывает |
|---|---|
| 1. Студент: сдачи | 8 сдач: зелёные Go, C++ (tar.gz) и одиночный Python; красные — синтаксическая ошибка Go, пустой файл, архив из одного README, битый zip, Java без `main` |
| 2. Защита инвариантов | логин кириллицей, почта не ВШЭ, неверный код задания, нет файла, нет поля формы, несуществующая сдача, неверный метод |
| 3. Преподаватель | сдача с отчётом, сводка по заданию, скачивание исходника |
| 4. Визуализация | карточка билда, SVG-бейдж, табло задания |
| 5. Мониторинг | `/health` |
| 6. Сбои (вручную) | сдача при остановленном analysis и при остановленном storage, `/health` в состоянии degraded |

### Публичное API (gateway, :8080)

| Метод и путь | Кто | Что делает |
|---|---|---|
| `POST /submissions` | студент | сдать работу: multipart с полями `student_id`, `assignment_id`, `file` → 201 со сдачей, отчётом и ссылками |
| `GET /submissions/{id}` | оба | сдача с отчётом |
| `GET /submissions/{id}/file` | преподаватель | скачать исходник |
| `GET /assignments/{id}/reports` | преподаватель | сводка: все сдачи, последняя попытка каждого студента, счётчики |
| `GET /submissions/{id}/card` | оба | HTML-карточка билда |
| `GET /submissions/{id}/badge.svg` | оба | бейдж «ВышBuild \| passed» |
| `GET /assignments/{id}/board` | преподаватель | HTML-табло задания |
| `GET /health` | мониторинг | состояние шлюза и соседей |
| `GET /docs`, `GET /openapi.yaml` | все | Swagger UI и спецификация |

### Настройки

Значение флага по умолчанию берётся из переменной окружения: compose настраивает сервисы без аргументов.

| Переменная | Флаг | Сервис | По умолчанию | Что задаёт |
|---|---|---|---|---|
| `ADDR` | `-addr` | все | `:8081` / `:8082` / `:8080` | адрес HTTP-сервера |
| `DB` | `-db` | storage, analysis | `memory` | `memory` или `postgres` |
| `DATABASE_URL` | `-database-url` | storage, analysis | — | строка подключения к PostgreSQL |
| `DATA_DIR` | `-data-dir` | storage | `data/storage` (`/data` в Docker) | папка для содержимого файлов |
| `MAX_UPLOAD_MB` | `-max-upload-mb` | все | `20` | лимит размера файла |
| `STORAGE_URL` | `-storage-url` | analysis, gateway | `http://localhost:8081` | адрес storage |
| `ANALYSIS_URL` | `-analysis-url` | gateway | `http://localhost:8082` | адрес analysis |
| `STORAGE_TIMEOUT` | `-storage-timeout` | analysis, gateway | `10s` | сколько ждать storage |
| `ANALYSIS_TIMEOUT` | `-analysis-timeout` | gateway | `30s` | сколько ждать analysis |

---

## 2. Архитектура и ответственность сервисов
- **Три сервиса.** Storage хранит файлы, analysis — сдачи, проверки и отчёты, gateway — точка входа и оркестрация. Сдача в analysis: сводка = сдачи + отчёты, один сервис собирает её одним запросом.

### 2.1. Кто за что отвечает

| | storage (File Storing) | analysis (File Analysis / Build) | gateway (API Gateway) |
|---|---|---|---|
| **Делает** | принимает файл, считает размер и SHA-256, отдаёт метаданные и содержимое, удаляет | проверяет логин и задание, забирает файл, распаковывает, прогоняет правила, нумерует попытки, хранит сдачи с отчётами, считает сводку | единая точка входа; ведёт сценарий «сохранить → проверить», компенсирует несостоявшуюся сдачу, превращает сбои соседей в понятные ответы; рисует HTML и SVG; отдаёт Swagger |
| **Не делает** | ничего не знает о студентах, заданиях и проверках; пустой файл тоже принимает — решать, годится ли он, не его дело | не принимает файлы от клиента и не хранит их | не хранит данные и не знает правил формата логина (проверяет только, что поля заполнены) |
| **Данные** | база `storage` (таблица `artifacts`) и volume `storage-files` | база `analysis` (таблица `submissions`) | нет |


### 2.2. Схема

```mermaid
flowchart LR
    client([Студент / преподаватель<br/>Postman, Swagger, браузер])
    subgraph compose[docker compose]
        gateway[API Gateway :8080<br/>оркестрация, HTML, Swagger]
        storage[File Storing Service :8081<br/>только файлы]
        analysis[File Analysis Service :8082<br/>сдачи, проверка, отчёты]
        files[(volume<br/>storage-files)]
        subgraph pg[PostgreSQL 16]
            dbS[(база storage)]
            dbA[(база analysis)]
        end
    end
    client -->|HTTP| gateway
    gateway -->|"POST, GET, DELETE /artifacts"| storage
    gateway -->|"POST, GET /submissions<br/>GET /assignments/{id}/reports"| analysis
    analysis -->|"GET /artifacts/{id}/content"| storage
    storage --> files
    storage --> dbS
    analysis --> dbA
```

### 2.3. Структура проекта

```
dz3/
├── go.mod                       module dz3, go 1.21, единственная зависимость — lib/pq
├── docker-compose.yml           postgres + три сервиса, наружу только gateway
├── deploy/postgres/init.sql     две базы и две роли
├── api/                         openapi.yaml (встраивается в gateway), Postman-коллекция
├── samples/                     тестовые сдачи для Postman
├── docs/                        скриншоты для README
├── platform/                    общий код без предметной логики
│   ├── container/               DI-контейнер на generics
│   ├── httpx/                   роутер, формат ошибки, middleware, HTTP-клиент, запуск сервера
│   ├── postgres/                подключение с ожиданием готовности, применение схемы
│   └── system/                  часы, генератор id, переменные окружения
├── storage/                     File Storing Service
│   ├── main.go, Dockerfile
│   ├── di/                      composition root
│   └── internal/
│       ├── domain/              Artifact, FileName, Checksum, порты ArtifactRepository и BlobStore
│       ├── application/         ArtifactUseCase, DTO, порты
│       └── infrastructure/      httpapi, disk, postgres, memory
├── analysis/                    File Analysis Service
│   ├── main.go, Dockerfile
│   ├── di/
│   └── internal/
│       ├── domain/              Submission, BuildReport, CheckResult, StudentID, AssignmentID,
│       │                        SubmissionFactory, BuildChecker, стратегии языков, SourceTree
│       ├── application/         SubmissionUseCase, ReportUseCase, DTO, порты
│       └── infrastructure/      httpapi, archive, storageclient, postgres, memory
├── gateway/                     API Gateway
│   ├── main.go, Dockerfile
│   ├── di/
│   └── internal/
│       ├── application/         SubmissionUseCase (с компенсацией), ReportUseCase, HealthUseCase
│       └── infrastructure/      httpapi, storageclient, analysisclient, web (шаблоны)
└── e2e/                         сквозной тест: три сервиса в одном процессе
```

У gateway нет `domain`: своей предметной логики у шлюза нет.

`di` вынесен из `internal` для сквозного теста. Наружу виден только `Build(Config)` → `http.Handler`.

### 2.4. Слои внутри сервиса (Ports & Adapters)

```mermaid
flowchart TB
    main[main.go — флаги, сигналы] --> di[di — composition root]
    di --> infra[infrastructure — адаптеры]
    di --> app[application — сценарии, DTO, порты]
    infra --> app
    app --> domain[domain — агрегаты, VO, правила, порты хранилищ]
    infra --> domain
```

| Слой | Что лежит | Что импортирует |
|---|---|---|
| `domain` | сущности, VO, доменный сервис, фабрика, стратегии, порты хранилищ, ошибки | только стандартную библиотеку |
| `application` | сценарии (`XUseCase`), DTO, входные и выходные порты | `domain` |
| `infrastructure` | входной адаптер `httpapi` и выходные: `postgres`, `memory`, `disk`, `archive`, HTTP-клиенты | `application`, `domain`, `platform` |
| `di` | граф объектов; единственное место, где известны конкретные типы | всё |

Зависимости направлены внутрь: `infrastructure → application → domain`.

---

## 3. Сценарий сдачи end-to-end

1. Студент → gateway: `POST /submissions` (`student_id`, `assignment_id`, `file`).
2. Gateway проверяет заполненность полей → storage: `POST /artifacts`, файл идёт потоком (`io.Pipe`).
3. Storage: временный файл → SHA-256 на лету → `{id}.bin` → метаданные в базу → `201 {id: art_…}`.
4. Gateway → analysis: `POST /submissions {student_id, assignment_id, artifact_id}`.
5. Analysis проверяет логин и код задания до обращения к хранилищу.
6. Analysis → storage: `GET /artifacts/{id}/content`, имя из `Content-Disposition`.
7. Распаковка → `BuildChecker` → номер попытки от `SubmissionFactory` → сдача с отчётом одним `INSERT`.
8. Analysis → gateway: `201`; gateway добавляет ссылки на карточку, бейдж, табло → ответ студенту.

Файл забирает analysis (pull): шлюз передаёт только `artifact_id`, файл не идёт по сети дважды, проверяется ровно то, что лежит в хранилище.

```mermaid
sequenceDiagram
    autonumber
    actor S as Студент
    participant G as gateway
    participant St as storage
    participant A as analysis
    S->>G: POST /submissions (student_id, assignment_id, file)
    G->>St: POST /artifacts (multipart, поток)
    St->>St: временный файл → rename, SHA-256 на лету
    St-->>G: 201 {id: art_…, size, sha256}
    G->>A: POST /submissions {student_id, assignment_id, artifact_id}
    A->>A: StudentID, AssignmentID (VO)
    A->>St: GET /artifacts/{id}/content
    St-->>A: 200 байты + имя файла
    A->>A: распаковка → BuildChecker → SubmissionFactory
    A->>A: INSERT submissions (сдача + отчёт)
    A-->>G: 201 сдача с отчётом
    G-->>S: 201 сдача + ссылки card, badge, board
```

### Внутренние API (видны только внутри compose)

| Сервис | Метод и путь | Запрос → ответ |
|---|---|---|
| storage | `POST /artifacts` | multipart `file` → `201 {id, name, size, sha256, stored_at}` |
| storage | `GET /artifacts/{id}` | → `200` метаданные |
| storage | `GET /artifacts/{id}/content` | → `200` байты, `Content-Disposition` с именем, `X-Checksum-SHA256` |
| storage | `DELETE /artifacts/{id}` | → `204` (компенсация) |
| analysis | `POST /submissions` | `{student_id, assignment_id, artifact_id}` → `201` сдача с отчётом |
| analysis | `GET /submissions/{id}` | → `200` сдача с отчётом |
| analysis | `GET /assignments/{id}/reports` | → `200` сводка |
| все | `GET /health` | → `200 {status: ok}` или `503`, если недоступна база |

Формат ошибки общий для трёх сервисов: `{"error": {"code", "message", "hint", "service"}}`; `service` — кто не справился. `X-Request-ID` идёт gateway → analysis → storage: по одному id запрос виден в логах всех сервисов.

---

## 4. Что происходит, если storage или analysis недоступен

Ошибку соединения `httpx.Client` превращает в ответ с текстом: 503 «Сервис … недоступен», 504 «Сервис … не ответил за N с».

| Что упало | Ответ клиенту | Что остаётся в системе |
|---|---|---|
| storage на шаге 2 | `503 storage_unavailable` «Сервис хранения файлов недоступен» | ничего |
| analysis на шаге 4 | `503 analysis_unavailable` «Сервис проверки недоступен» | шлюз удаляет сохранённый файл, ничего не остаётся |
| storage на шаге 6 (упал между вызовами) | `503 storage_unavailable` (analysis передаёт ошибку дальше, `service: storage`) | analysis ничего не сохранил; шлюз пытается удалить файл |
| analysis отказал: 400 логин, 409 гонка попыток | исходная ошибка с текстом и подсказкой | файл удаляется |
| analysis не ответил вовремя (504) или ответил 500 | `504` / `500` | **файл остаётся** (см. ниже) |
| analysis лежит, а преподаватель смотрит сводку | `503 analysis_unavailable`; HTML-табло показывает страницу ошибки | — |
| `GET /health` при упавшем соседе | `200 {status: degraded, services: {analysis: "Сервис проверки недоступен"}}` | шлюз жив и это показывает |

**Когда удалять файл.** Если analysis не записал сдачу, шлюз удаляет уже сохранённый в storage файл, чтобы не оставлять мусор. Удаление — только при 4xx или 503 от analysis: сдача точно не записана. При 504 исход неизвестен — сдача могла сохраниться, удаление оставило бы её без исходника. Подсказка в 504: проверить сводку перед повторной сдачей.

```mermaid
sequenceDiagram
    actor S as Студент
    participant G as gateway
    participant St as storage
    participant A as analysis
    S->>G: POST /submissions
    G->>St: POST /artifacts
    St-->>G: 201 {id: art_1}
    G-xA: POST /submissions — соединение отклонено
    Note over G: 503 — analysis точно ничего не сохранил
    G->>St: DELETE /artifacts/art_1 (компенсация)
    St-->>G: 204
    G-->>S: 503 analysis_unavailable + подсказка
```

**Демонстрация сбоя:**

```powershell
docker compose stop analysis
curl.exe -F student_id=aaivanova -F assignment_id=dz-3 -F file=@samples/ok-go.zip http://localhost:8080/submissions
docker compose logs gateway    # «файл несостоявшейся сдачи удалён»
docker compose start analysis
```

Упавший сервис поднимает `restart: unless-stopped`; после `docker compose stop` он остаётся остановленным.

---

## 5. Алгоритм «проверки на сборку» и почему он такой

### Как работает проверка

Правила идут по порядку; провал правил 1–3 останавливает проверку (пустой файл не распаковывается, в архиве без кода точка входа не ищется).

| № | Код | Что проверяет | Провал |
|---|---|---|---|
| 1 | `not_empty` | файл не пустой (простейшая эвристика из условия) | **failed** и остановка |
| 2 | `readable` | архив читается: zip или tar.gz не повреждён, формат поддерживается, лимиты не превышены | **failed** и остановка |
| 3 | `has_sources` | в сдаче есть исходный код, а не только README и картинки; язык определяется по большинству файлов | **failed** и остановка |
| 4 | `build_file` | есть сборочный файл для языка | **failed** или замечание (см. таблицу языков) |
| 5 | `entry_point` | есть точка входа | **failed** или замечание |
| 6 | `syntax` | только Go: каждый `.go` разбирается стандартным `go/parser` | **failed** |
| 7 | `readme` | есть README | только замечание |
| 8 | `no_junk` | нет мусора: `.exe`, `.o`, `.class`, `bin/`, `node_modules/`, `.idea/`, `__MACOSX/` | только замечание |

**Статус билда** — `passed`, если нет ни одного `failed`; замечания не влияют. `success` = `status == passed`.

Красный билд — не ошибка запроса. Сдача сохранена и проверена, поэтому ответ 201 Created; 
результат проверки — внутри ответа: report.status = "failed", report.success = false. 
Код ошибки (4xx, 5xx) приходит, только если сдача не состоялась.

### Языки

Языки — стратегии (GoF Strategy, раздел 7).

| Язык | Расширения | Сборочный файл | Точка входа | Без сборочного файла |
|---|---|---|---|---|
| Go | `.go` | `go.mod` | `package main` с `func main()`, разбор `go/parser` | failed |
| C/C++ | `.c .cc .cpp .cxx .h .hpp` | `CMakeLists.txt`, `Makefile` | `int main(` | failed |
| Java | `.java` | `pom.xml`, `build.gradle(.kts)` | `static void main(` | failed |
| C# | `.cs` | `*.csproj`, `*.sln` | `Program.cs` или `static … Main(` | failed |
| Python | `.py` | `requirements.txt`, `pyproject.toml`, `setup.py` | `main.py` или `if __name__ == "__main__"` | замечание |
| JavaScript/TypeScript | `.js .ts .jsx .tsx .mjs .cjs` | `package.json` | `index.js`, `main.js` и т. п. | замечание (и для точки входа тоже) |

### Почему выбрана такая реализация

- **Отчёт по правилам, а не одно «да/нет».** Каждое правило — строка с причиной («нет go.mod», «только README.md»), чтобы студент видел, что исправить.
- **Код не компилируется и не запускается.** Запуск чужого кода на сервере без песочницы опасен. Эвристика ловит частые причины несборки: пустой или битый архив, не та папка, нет сборочного файла, нет `main`.
- **Для Go — настоящий разбор синтаксиса.** В стандартной библиотеке Go есть парсер, поэтому ошибка находится с файлом и строкой. `main` ищется и в файле с ошибкой, чтобы одна опечатка давала один провал, а не два.
- **Формат по расширению.** Так проще и предсказуемее для студента: `.zip`, `.tar.gz`/`.tgz` — архивы; `.rar`, `.7z` — «не поддерживается»; остальное — одиночный файл. `.zip`, который не открывается, — «повреждён».
- **Служебные файлы macOS пропускаются.** Архивы с Mac содержат `__MACOSX/._main.go`; это не код, и без исключения проверка выдала бы ложную синтаксическую ошибку.
- **Лимиты распаковки: 5000 файлов, 20 МБ на файл, 100 МБ всего.** Небольшой архив может распаковаться в гигабайты (zip-бомба) и уронить сервис. Чтение останавливается на лимите, лишнее в память не попадает.

---

## 6. Карта DDD

### Ubiquitous Language

| Термин из условия | В коде | Сервис | Что это |
|---|---|---|---|
| задание (assignment) | `AssignmentID` | analysis | код задания, `dz-3` |
| сдача (submission) | `Submission` | analysis | агрегат: кто, когда, по какому заданию, ссылка на файл, попытка, отчёт |
| попытка | `Submission.attempt` | analysis | номер сдачи студента по заданию, начиная с 1 |
| артефакт (artifact) | `Artifact` / `ArtifactRef` | storage / analysis | сохранённый файл / ссылка на него из сдачи |
| отчёт о проверке (build report) | `BuildReport` | analysis | VO: язык, проверки, статус, флаг успеха |
| проверка, правило | `CheckResult`, `Rule…` | analysis | итог одного правила |
| вердикт | `Verdict` | analysis | passed / warning / failed |
| статус билда | `BuildStatus` | analysis | passed / failed |
| студент | `StudentID` | analysis | логин ВШЭ |
| содержимое сдачи | `SourceTree`, `SourceFile` | analysis | файлы после распаковки |
| правила языка | `LanguageRules` | analysis | стратегия проверки |
| сводка по заданию | `AssignmentSummaryDTO` | analysis | отчётная проекция для преподавателя |

### Агрегаты

- **`Submission`** (analysis) — корень. `BuildReport` внутри как VO; одна строка `submissions`, проверки в JSONB.
- **`Artifact`** (storage) — агрегат другого сервиса. Сдача ссылается по id (`ArtifactRef`) и хранит снимок имени, размера и SHA-256.

### Entity и Value Object на примере

`Submission` — **Entity**: две сдачи одного архива — разные попытки (id, номер, время). `BuildReport` — **Value Object**: без идентичности, неизменяем; `GetChecks()` отдаёт копию, статус считается в конструкторе.

`SubmissionID`, `ArtifactID` — `type X string` ради типобезопасности. `StudentID`, `AssignmentID` вводятся людьми, поэтому это VO с проверкой в конструкторе и `GetValue()`.

### Логин студента

Логин ВШЭ: инициалы имени и отчества + фамилия латиницей (`aaivanova`), дефис для двойной фамилии, суффикс `_N` для тёзок. Почта `@edu.hse.ru` / `@hse.ru` приводится к логину в нижнем регистре: `AAIvanova@edu.hse.ru` и `aaivanova` — один студент.

### Модель домена analysis

```mermaid
classDiagram
    class Submission {
        <<Aggregate Root>>
        SubmissionID id
        StudentID student
        AssignmentID assignment
        ArtifactRef artifact
        int attempt
        time submittedAt
        BuildReport report
    }
    class BuildReport {
        <<Value Object>>
        string language
        CheckResult[] checks
        BuildStatus status
        IsSuccess() bool
    }
    class CheckResult {
        <<Value Object>>
        string rule
        Verdict verdict
        string message
    }
    class StudentID {
        <<Value Object>>
    }
    class AssignmentID {
        <<Value Object>>
    }
    class ArtifactRef {
        <<Value Object>>
    }
    class SubmissionFactory {
        <<GoF Factory>>
        Create() Submission
    }
    class BuildChecker {
        <<Domain Service>>
        Check() BuildReport
    }
    class LanguageRules {
        <<GoF Strategy>>
        Check(SourceTree) CheckResult[]
    }
    class SubmissionRepository {
        <<port>>
    }
    Submission *-- BuildReport
    BuildReport *-- CheckResult
    Submission --> StudentID
    Submission --> AssignmentID
    Submission --> ArtifactRef
    SubmissionFactory ..> Submission : создаёт
    SubmissionFactory --> SubmissionRepository : последняя попытка
    BuildChecker ..> BuildReport : собирает
    BuildChecker --> LanguageRules
    LanguageRules <|.. GoRules
    LanguageRules <|.. heuristicRules
```

### Где охраняется инвариант

| Инвариант | Где охраняется |
|---|---|
| имя файла без пути и служебных символов | `FileName` (storage); на диске файл лежит под id |
| логин ВШЭ, почта приводится к логину | `StudentID` |
| код задания безопасен для URL | `AssignmentID` |
| статус следует из проверок: «зелёный билд с проваленной проверкой» невозможен | конструктор `NewBuildReport` |
| отчёт неизменяем | `BuildReport`: приватные поля, копии списков, нет сеттеров |
| номер попытки = последний + 1 | `SubmissionFactory` (конструктор сдачи неэкспортируемый) + `UNIQUE` в базе против гонки → 409 |
| сдача и отчёт сохраняются вместе | одна строка `submissions` — агрегат целиком |
| нет файла без метаданных и наоборот | `ArtifactUseCase` откатывает файл; `disk` пишет атомарно |
| нет файла несостоявшейся сдачи | компенсация в `gateway/SubmissionUseCase` |
| zip-бомба не съест память | `archive.Limits` |
| сервис видит только свою базу | роли PostgreSQL в `deploy/postgres/init.sql` |
| неверный запрос не трогает хранилище | `SubmissionUseCase.Submit` проверяет VO до скачивания |

Правила на стыке сервисов (сдача ⇄ файл) — в сценарии шлюза: только он видит обе стороны.

---

## 7. Паттерны GoF

| Группа | Паттерн | Где | Какую проблему решает |
|---|---|---|---|
| Порождающий | **Factory** | `analysis/internal/domain/submission.go` — `SubmissionFactory` | Номер попытки зависит от прошлых сдач. Без фабрики каждый, кто создаёт сдачу, должен был бы помнить про репозиторий, часы и генератор id. Конструктор закрыт, поэтому обойти фабрику нельзя |
| Структурный | **Decorator** | `platform/httpx/middleware.go` — `RequestID`, `Logging`, `Recover` | Сквозная логика одинакова для трёх сервисов и не размазана по обработчикам. Каждый декоратор оборачивает `http.Handler` и сохраняет его интерфейс |
| Структурный | **Adapter** | `gateway/…/storageclient`, `gateway/…/analysisclient`, `analysis/…/storageclient` | Сценарий видит порт «сохранить / проверить / дай файл», а не URL, multipart и коды ответа. В тестах вместо HTTP подставляется заглушка |
| Поведенческий | **Strategy** | `analysis/internal/domain/languages.go` — `LanguageRules`: `GoRules`, `heuristicRules` (C/C++, Java, C#, Python, JS/TS) | Новый язык или новое правило — это новая стратегия; `BuildChecker` при этом не меняется |

Вне GoF: Ports & Adapters, Database per Service, Saga (компенсация), API Gateway.

---

## 8. DI-контейнер

Свой контейнер на generics, `platform/container`, общий для трёх сервисов.

- `Provide[T]` регистрирует фабрику, `Resolve[T]` отдаёт ленивый синглтон.
- Цикл `A → B → A` → `ErrCycle` с цепочкой типов.
- `MustResolve[T]` — для фабрик. Сбой вложенной зависимости (например, нет базы) возвращается внешним `Resolve` как ошибка, а не паника.
- Ключи — порты (`domain.SubmissionRepository`, `application.ArtifactSource`). Граф — в `<сервис>/di.Build(Config)`.
- `-db=memory` / `-db=postgres` меняет репозиторий в одном месте.

---

## 9. Тесты

```powershell
go test -race ./...                                              # все тесты
go test '-coverpkg=./...' '-coverprofile=cover.out' ./...        # покрытие всего проекта
go tool cover '-func=cover.out'
gofmt -l . ; go vet ./...
```

Покрытие — **85,4 %** (без Postgres-адаптеров и `main.go`). Интеграционные тесты — на PostgreSQL из compose, порт 5433:

```powershell
docker compose up -d postgres
$env:TEST_STORAGE_DATABASE_URL='postgres://storage:storage@localhost:5433/storage?sslmode=disable'
$env:TEST_ANALYSIS_DATABASE_URL='postgres://analysis:analysis@localhost:5433/analysis?sslmode=disable'
go test ./storage/internal/infrastructure/postgres/ ./analysis/internal/infrastructure/postgres/ -v
```

Без переменных они пропускаются (`t.Skip`).

| Файл | Что проверяет |
|---|---|
| `platform/container/container_test.go` | ленивые синглтоны, цикл, ошибка вложенной зависимости, чужая паника не глушится |
| `platform/httpx/httpx_test.go` | роутер (параметры, 404, 405, `Allow`), ошибки не раскрывают внутренности, строгий JSON, декораторы, клиент: 503, 504, 502, мягкая остановка, занятый порт |
| `platform/system`, `platform/postgres` | id, часы с точностью до микросекунд, переменные окружения; повторы подключения к базе |
| `storage/internal/domain/artifact_test.go` | `FileName`: `../../etc/passwd`, `\`, управляющие символы, 255 символов; `Checksum`; пустой файл допустим |
| `storage/internal/application/artifact_usecase_test.go` | SHA-256 на лету, откат файла при сбое метаданных и при обрыве загрузки, удаление |
| `storage/internal/infrastructure/disk/blobstore_test.go` | запись, чтение и удаление; отказ на `..` и `/` в id |
| `storage/internal/infrastructure/httpapi/handler_test.go` | жизненный цикл файла по HTTP, кириллица в имени, 400 и 413, `/health` |
| `storage/internal/infrastructure/postgres/artifacts_test.go` | интеграционный: CRUD на настоящей базе |
| `analysis/internal/domain/identity_test.go` | логин и почта ВШЭ (13 случаев), код задания |
| `analysis/internal/domain/submission_test.go` | фабрика нумерует попытки, статус следует из проверок, отчёт неизменяем |
| `analysis/internal/domain/checker_test.go` | 17 сценариев проверки по всем языкам, мусор macOS, синтаксис Go |
| `analysis/internal/infrastructure/archive/unpacker_test.go` | zip, tar.gz, одиночный файл, формат по расширению, битые архивы, RAR и 7z, лимиты zip-бомб |
| `analysis/internal/application/usecase_test.go` | сдача и попытки, отказ до скачивания, storage недоступен — ничего не сохранено, гонка попыток, сводка |
| `analysis/internal/infrastructure/httpapi/handler_test.go` | соответствие ошибок кодам 400, 404, 409, 500, ошибка storage передаётся с `service: storage` |
| `analysis/internal/infrastructure/storageclient`, `memory`, `postgres`, `di` | клиент к storage, порядок и уникальность попыток, интеграция с PostgreSQL, сборка графа |
| `gateway/internal/application/usecase_test.go` | компенсация: когда удалять файл, а когда нет (6 случаев); скачивание; `/health` в состоянии degraded |
| `gateway/internal/infrastructure/*/client_test.go` | multipart потоком, повторное удаление тихое, сосед недоступен |
| `gateway/internal/infrastructure/httpapi/handler_test.go` | все эндпоинты: JSON, HTML-карточка и табло, SVG-бейдж, страница ошибки, 413, Swagger |
| `e2e/e2e_test.go` | три сервиса в одном процессе на настоящем HTTP: 5 сдач, отказ с компенсацией (файлов на диске не прибавилось), сводка, скачивание, падение analysis и storage |

Внешние зависимости заменены тестовыми реализациями портов (`fixedClock`, `fakeStorage`, `spyStorage`, `stubBuilds`) и `httptest`; файлы — в `t.TempDir()`.

### Как проводилось тестирование

**1. Модульные и сквозной тесты** (Windows, PowerShell, корень проекта):

```powershell
go mod tidy
go build ./...
go vet ./...
go test ./...
```

Результат: все пакеты `ok`.

**2. Запуск системы** (WSL, Docker):

```bash
docker compose up --build
```

`GET http://localhost:8080/health` → `{"status": "ok", "services": {"analysis": "ok", "gateway": "ok", "storage": "ok"}}`.

**3. Postman** — коллекция `api/vyshbuild.postman_collection.json`, Runner, папки 1–5 на чистой базе: все автотесты пройдены.

![Результат прогона Postman](docs/postman.png)

**4. Падение сервиса** (WSL, второе окно):

```bash
docker compose stop analysis
curl -i -F student_id=aaivanova -F assignment_id=dz-3 -F file=@samples/ok-go.zip http://localhost:8080/submissions
docker compose start analysis
```

Ответ: `503` с `"code": "analysis_unavailable"`, `"message": "Сервис проверки недоступен"` и подсказкой; в логе шлюза — «файл несостоявшейся сдачи удалён».

**5. Интеграционные тесты с PostgreSQL** (WSL, при работающем compose):

```bash
export TEST_STORAGE_DATABASE_URL='postgres://storage:storage@localhost:5433/storage?sslmode=disable'
export TEST_ANALYSIS_DATABASE_URL='postgres://analysis:analysis@localhost:5433/analysis?sslmode=disable'
go test ./storage/internal/infrastructure/postgres/ ./analysis/internal/infrastructure/postgres/ -v
```

Результат: `TestArtifactRepository` и `TestSubmissionRepository` — `PASS` на настоящей базе через драйвер `lib/pq`.

---

## 10. Надёжность и кодстайл

**Надёжность:**
- Мягкая остановка по `SIGINT`/`SIGTERM` (`signal.NotifyContext`): начатые запросы завершаются, до 10 с.
- Таймауты у сервера и у клиентов (10 с к storage, 30 с к analysis).
- Ожидание PostgreSQL до 15 попыток; `healthcheck` в compose и Dockerfile'ах, `restart: unless-stopped`.
- Атомарная запись файла: временный файл → `rename`.
- Лимит размера (413), лимиты распаковки, защита от path traversal, контейнеры не от root.
- Гонка двух сдач одного студента: `UNIQUE (student_id, assignment_id, attempt)` → 409 «повторите».
- JSON-логи (`log/slog`) со сквозным `request_id`.


---

## 11. Допущения и известные ограничения

- **Сдача синхронная.** Analysis лежит — сдача не принимается, клиент сразу получает 503. «Принять сейчас, проверить потом» требует очереди.
- Кроме синтаксиса Go, ошибки компиляции не ловятся.
- **При 504 может остаться лишний файл** (раздел 4).
- **Один сервер PostgreSQL на две базы** — экономия для стенда; изоляция базами и ролями.
- **Авторизации нет** (разрешено в MVP)
- **Время сдачи** — момент записи в analysis (UTC).
- **Swagger UI грузит JS с unpkg** — нужен интернет; спецификация встроена в бинарник.
- **Драйвер `lib/pq`** — единственная внешняя зависимость: `pgx` требует Go 1.25. Заменяется в одном месте (`platform/postgres`).

---

## 12. Как расширять

- **«Добавить повторную сдачу».** Уже есть: номер попытки у каждой сдачи, в сводке — последняя попытка и `ever_passed`. Лучшая попытка вместо последней — одно условие в `ReportUseCase`.
- **«Перепроверить сдачу».** `POST /submissions/{id}/rebuild` в analysis: заново скачать файл, вызвать `BuildChecker.Check`, метод агрегата `Rebuild(report)`. Для истории — `reports []BuildReport`. Шлюз только маршрутизирует.
- **«Новый тип проверки».** Общее правило — функция в `checker.go` (как `checkJunk`), вызов в `Check`, константа `RuleX`. Правило языка — в `Check` его стратегии. Пример «нет файлов больше 5 МБ»: обход `tree.GetFiles()`, результат `Warn` или `Fail`. Тест — строка в таблице `checker_test.go`.
- **Новый язык.** Конфигурация `heuristicRules` (как `JavaRules()`) или своя стратегия + регистрация в `NewDefaultBuildChecker`.
- **Правила под задание.** Карта `AssignmentID → []LanguageRules` в `BuildChecker`.
- **S3 вместо диска.** Адаптер порта `BlobStore` + строка в `storage/di`.
- **Асинхронная проверка.** Сдача со статусом `pending` + задача в очередь (outbox, брокер), проверяет воркер. У шлюза `201` → `202` и ссылка для опроса.

---

## 13. Роль ИИ

Использовался ИИ-ассистент Claude.

**Что сделал ИИ:**
- придумал тесты, включая сквозной;
- подготовил описание проекта;
- подсказывал по синтаксису Go;
- объяснил работу со Swagger и Postman;
- нашёл и исправил две ошибки: панику контейнера при недоступной базе и двойной красный вердикт при синтаксической ошибке Go.

**Предложено ИИ сверх задания:**
- защита от zip-бомб (лимиты распаковки);
- разбор синтаксиса Go через `go/parser`;
- скачивание исходника через шлюз (`GET /submissions/{id}/file`);
- `/health` шлюза с опросом соседей;
- сквозной `X-Request-ID` в логах;
- SVG-бейдж и HTML-табло задания;
- e2e-тест всей цепочки.
