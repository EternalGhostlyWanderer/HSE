# 🛒 Мини-маркет — UI-кит с темами на styled-components

Каталог товаров на React + TypeScript + styled-components: типизированная тема (светлая, тёмная, контрастная), собственный UI-кит и каталог с поиском, фильтром категорий и корзиной.

**Демо:** https://eternalghostlywanderer.github.io/HSE/

## Запуск

Нужен Node.js 20.19+ или 22.12+.

```bash
cd react/dz/dz_mini_market
npm install
npm run dev        # http://localhost:5173
npm test           # тесты (Vitest + Testing Library)
npm run build      # проверка типов + сборка в dist/
npm run preview    # просмотр собранной версии
```

## Что сделано

**Тема** (`src/theme`)
- `AppTheme` подключён к `DefaultTheme` через `styled.d.ts` — `theme.colors.*` типизированы и автодополняются.
- Три темы (`light`, `dark`, `contrast`) одной формы: все собираются из общего `base` и типа `Palette`; тест `theme.test.ts` проверяет совпадение структуры.
- Выбор сохраняется в `localStorage`; если выбора нет — берётся `prefers-color-scheme` (и отслеживается его изменение).
- В компонентах нет ни одного цвета — только `theme.colors.*`.

**UI-кит** (`src/ui`)
- `Button`: 4 варианта (`primary`, `secondary`, `outline`, `danger`) × 3 размера (`sm`, `md`, `lg`), состояние `loading` со спиннером, `aria-busy` и блокировкой.
- `Badge`, `Card` (+ `CardMedia`, `CardBody`, `CardFooter`), `Input` (с label и иконкой), `Grid`, `Skeleton`, `Spinner`, `VisuallyHidden`.
- В styled-компоненты передаются только transient props (`$variant`, `$size`, `$tone`…), наружу — обычный API (`<Button variant="danger">`).
- `createGlobalStyle` — глобальные стили и `prefers-reduced-motion`; `keyframes` — `spin`, `shimmer`, `fadeIn`.

**Каталог** (`src/catalog`)
- Поиск по названию и фильтр категорий (кнопки с `aria-pressed`).
- «В корзину» с loading на время запроса и счётчиком в шапке.
- Адаптивная сетка 1 → 2 → 3 → 4 колонки (600 / 900 / 1200 px).
- Пустое состояние с кнопкой «Сбросить фильтры».

**Дополнительно:** третья (контрастная) тема, скелетоны при загрузке, тесты, доступность (skip-link, label у поля, `aria-live` для корзины и результатов, видимый фокус, уважение к `prefers-reduced-motion`).

## Деплой

Workflow `.github/workflows/deploy-mini-market.yml` в корне репозитория HSE собирает эту папку и публикует сайт на GitHub Pages при пуше изменений в `react/dz/dz_mini_market`. Один раз нужно включить: **Settings → Pages → Source: GitHub Actions**.
