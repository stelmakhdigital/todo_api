# GitHub Actions для TODO API

## Workflows

### 1. AI Code Review (`pr-review.yml`)
Автоматическое код-ревью через Perplexity AI

### 2. Tests (`tests.yml`)
Запуск тестов, race detector и линтера

## Автоматическое код-ревью с Perplexity AI

### Описание

Workflow `pr-review.yml` автоматически запускается при создании или обновлении Pull Request в ветку `master` или `main` и выполняет интеллектуальное код-ревью с помощью Perplexity AI.

### Что проверяется:

- Потенциальные баги и ошибки
- Безопасность (SQL injection, XSS, обработка ошибок)
- Производительность и оптимизации
- Качество кода и Go best practices
- Наличие и качество тестов
- Документация и комментарии
- Архитектура и паттерны проектирования
- Дублирование кода и рефакторинг

### Настройка

#### Добавить секреты Perplexity в GitHub Secrets

1. Перейдите в настройки репозитория: `Settings` → `Secrets and variables` → `Actions`
2. Добавьте **обязательный** секрет:
   - Нажмите `New repository secret`
   - Имя: `PERPLEXITY_API_KEY`
   - Значение: ваш API ключ от Perplexity AI
   - Сохраните

3. Добавьте **опциональный** секрет (если хотите использовать другую модель):
   - Нажмите `New repository secret`
   - Имя: `PERPLEXITY_AI_MODEL_NAME`
   - Значение: название модели (например, `sonar` или `sonar-reasoning-pro`)
   - Сохраните
   
   **Примечание:** Если не указать `PERPLEXITY_AI_MODEL_NAME`, будет использоваться `sonar-pro` по умолчанию

#### Получение API ключа Perplexity

Если у вас еще нет API ключа:
1. Зарегистрируйтесь на [Perplexity AI](https://www.perplexity.ai/)
2. Перейдите в [API Settings](https://www.perplexity.ai/settings/api)
3. Создайте новый API ключ

### Как это работает

1. При создании/обновлении PR в `master` автоматически запускается workflow
2. GitHub Actions получает diff изменений
3. Отправляет изменения в Perplexity AI для анализа
4. AI-ментор проводит детальное ревью кода
5. Результаты публикуются как комментарий в PR

### Пример использования

```bash
# Создайте ветку от dev
git checkout dev
git checkout -b feature/new-endpoint

# Внесите изменения и закоммитьте
git add .
git commit -m "Add new endpoint"

# Запушьте и создайте PR в master
git push origin feature/new-endpoint
```

После создания PR в GitHub автоматически появится комментарий от бота с анализом кода.

### Ручной запуск (для тестирования)

Вы можете проверить скрипт локально:

```bash
# Установите зависимости
pip install requests

# Экспортируйте переменные
export PERPLEXITY_API_KEY="your-api-key"
export PERPLEXITY_AI_MODEL_NAME="sonar-pro"
export GITHUB_TOKEN="your-github-token"
export PR_NUMBER="123"
export REPO_NAME="username/repo"
export PR_DIFF="$(git diff master)"

# Запустите скрипт
python .github/scripts/perplexity_review.py
```

### Настройка модели

По умолчанию используется модель `sonar-pro`. 

Вы можете изменить модель двумя способами:

#### Способ 1: Через GitHub Secret (рекомендуется)

Добавьте секрет `PERPLEXITY_AI_MODEL_NAME` в GitHub Settings с названием нужной модели.

#### Способ 2: В коде

Измените значение по умолчанию в файле `.github/scripts/perplexity_review.py`:

```python
self.model_name = os.environ.get("PERPLEXITY_AI_MODEL_NAME", "sonar-pro")
```

**Доступные модели:**
- `sonar` - базовая модель
- `sonar-pro` - расширенная модель (рекомендуется, используется по умолчанию)
- `sonar-reasoning-pro` - для сложного анализа

### Возможности и ограничения

**Умная приоритизация:**
- Скрипт автоматически приоритизирует важные файлы (.go, .py файлы важнее .md)
- Максимальный размер diff: ~25000 символов (приоритетные файлы)
- Если diff слишком большой, менее важные файлы пропускаются
- В комментарии PR отображается статистика проверенных/пропущенных файлов

**Технические лимиты:**
- Timeout API запроса: 120 секунд
- Max tokens ответа: 6000 токенов
- Начальный лимит workflow: 40000 символов (до приоритизации)

**Приоритеты файлов (по убыванию):**
1. `.go` файлы (приоритет 10)
2. `.py`, `Dockerfile` (приоритет 9)
3. `.yml`, `.yaml` (приоритет 8)
4. `.json` (приоритет 7)
5. `.md` (приоритет 3)
6. Остальные (приоритет 1)

### Troubleshooting

**Ошибка: PERPLEXITY_API_KEY не установлен**
- Проверьте, что вы добавили секрет в GitHub Settings

**Ошибка 401 Unauthorized**
- Проверьте валидность API ключа Perplexity

**Ошибка 429 Too Many Requests**
- Превышен лимит запросов к API, подождите

**Комментарий не появляется в PR**
- Проверьте, что GitHub Actions имеет права `pull-requests: write`
- Проверьте логи workflow в разделе Actions

