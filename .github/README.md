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

#### Добавить API ключ Perplexity в GitHub Secrets

1. Перейдите в настройки репозитория: `Settings` → `Secrets and variables` → `Actions`
2. Нажмите `New repository secret`
3. Имя: `PERPLEXITY_API_KEY`
4. Значение: ваш API ключ от Perplexity AI
5. Сохраните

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
export GITHUB_TOKEN="your-github-token"
export PR_NUMBER="123"
export REPO_NAME="username/repo"
export PR_DIFF="$(git diff master)"

# Запустите скрипт
python .github/scripts/perplexity_review.py
```

### Настройка модели

По умолчанию используется модель `llama-3.1-sonar-large-128k-online`. 

Вы можете изменить модель в файле `.github/scripts/perplexity_review.py`:

```python
payload = {
    "model": "llama-3.1-sonar-large-128k-online",  # или другая модель
    ...
}
```

Доступные модели:
- `llama-3.1-sonar-small-128k-online`
- `llama-3.1-sonar-large-128k-online`
- `llama-3.1-sonar-huge-128k-online`

### Ограничения

- Максимальный размер diff: 15000 символов (настраивается в workflow)
- Timeout API запроса: 120 секунд
- Анализируются только файлы: `.go`, `.yml`, `.yaml`, `.json`, `.md`, `Dockerfile`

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

