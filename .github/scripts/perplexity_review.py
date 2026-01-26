#!/usr/bin/env python3
"""
Скрипт для автоматического код-ревью через Perplexity AI
"""

import os
import sys
import requests

# Конфигурация
PERPLEXITY_API_URL = "https://api.perplexity.ai/chat/completions"
GITHUB_API_URL = "https://api.github.com"


class PerplexityReviewer:
    def __init__(self):
        self.api_key = os.environ.get("PERPLEXITY_API_KEY")
        self.github_token = os.environ.get("GITHUB_TOKEN")
        self.pr_number = os.environ.get("PR_NUMBER")
        self.repo_name = os.environ.get("REPO_NAME")
        self.pr_diff = os.environ.get("PR_DIFF", "")
        self.changed_files = os.environ.get("CHANGED_FILES", "").strip().split("\n")
        self.model_name = os.environ.get("PERPLEXITY_AI_MODEL_NAME", "sonar-pro")
        
        if not self.api_key:
            print("❌ PERPLEXITY_API_KEY не установлен!")
            sys.exit(1)
        
        if not self.github_token:
            print("❌ GITHUB_TOKEN не установлен!")
            sys.exit(1)

    def get_review_prompt(self) -> str:
        """Генерирует промпт для Perplexity AI"""
        return f"""Ты - опытный Go разработчик и ментор. Проведи детальное код-ревью следующих изменений в Go проекте (отвечай кратко и по делу).

**Измененные файлы:**
{chr(10).join(f'- {f}' for f in self.changed_files if f)}

**Diff изменений:**
```diff
{self.pr_diff}
```

**Задачи код-ревью:**
1. 🐛 Найди потенциальные баги и ошибки
2. 🔒 Проверь безопасность (SQL injection, XSS, proper error handling)
3. ⚡ Оцени производительность и предложи оптимизации
4. 📝 Проверь качество кода и соответствие Go best practices
5. 🧪 Проверь наличие и качество тестов
6. 📚 Оцени документацию и комментарии
7. 🏗️ Проверь архитектуру и паттерны проектирования
8. ♻️ Найди дублирование кода и возможности рефакторинга

**Формат ответа:**
Структурируй свой ответ в markdown формате:

### ✅ Общая оценка
[Краткая оценка PR: одобрить/нужны доработки/отклонить]

### 🔍 Критические замечания
[Список критических проблем, если есть]

### ⚠️ Важные замечания
[Список важных проблем и рекомендаций]

### 💡 Рекомендации
[Предложения по улучшению кода]

### ✨ Положительные моменты
[Что сделано хорошо]

Будь конструктивным и конкретным. Указывай примеры кода и предлагай решения."""

    def call_perplexity_api(self) -> str | None:
        """Вызывает Perplexity API для получения ревью"""
        headers = {
            "Authorization": f"Bearer {self.api_key}",
            "Content-Type": "application/json"
        }
        
        payload = {
            "model": self.model_name,
            "messages": [
                {
                    "role": "system",
                    "content": "Ты - опытный Go разработчик и ментор, специализирующийся на код-ревью."
                },
                {
                    "role": "user",
                    "content": self.get_review_prompt()
                }
            ],
            "temperature": 0.2,
            "max_tokens": 4000
        }
        
        try:
            print("🤖 Отправка запроса в Perplexity AI...")
            response = requests.post(
                PERPLEXITY_API_URL,
                headers=headers,
                json=payload,
                timeout=120
            )
            response.raise_for_status()
            
            result = response.json()
            review_text = result.get("choices", [{}])[0].get("message", {}).get("content", "")
            
            if not review_text:
                print("❌ Пустой ответ от Perplexity AI")
                return None
                
            print("✅ Получен ответ от Perplexity AI")
            return review_text
            
        except requests.exceptions.RequestException as e:
            print(f"❌ Ошибка при вызове Perplexity API: {e}")
            if hasattr(e, 'response') and e.response is not None:
                print(f"Response: {e.response.text}")
            return None

    def post_review_comment(self, review_text: str) -> bool:
        """Публикует комментарий ревью в GitHub PR"""
        url = f"{GITHUB_API_URL}/repos/{self.repo_name}/issues/{self.pr_number}/comments"
        
        headers = {
            "Authorization": f"token {self.github_token}",
            "Accept": "application/vnd.github.v3+json"
        }
        
        comment_body = f"""## 🤖 AI Code Review by Perplexity

{review_text}

---
*Автоматическое ревью выполнено с помощью Perplexity AI*
*Это дополнительный анализ. Финальное решение принимает человек-ревьювер.*
"""
        
        payload = {
            "body": comment_body
        }
        
        try:
            print(f"📝 Публикация комментария в PR #{self.pr_number}...")
            response = requests.post(url, headers=headers, json=payload, timeout=30)
            response.raise_for_status()
            
            print("✅ Комментарий успешно опубликован!")
            return True
            
        except requests.exceptions.RequestException as e:
            print(f"❌ Ошибка при публикации комментария: {e}")
            if hasattr(e, 'response') and e.response is not None:
                print(f"Response: {e.response.text}")
            return False

    def run(self):
        """Основной метод выполнения ревью"""
        print("=" * 60)
        print("🚀 Запуск автоматического код-ревью")
        print("=" * 60)
        print(f"📦 Репозиторий: {self.repo_name}")
        print(f"🔀 Pull Request: #{self.pr_number}")
        print(f"📄 Измененных файлов: {len([f for f in self.changed_files if f])}")
        print(f"🤖 Модель: {self.model_name}")
        print("=" * 60)
        
        if not self.pr_diff.strip():
            print("⚠️ Diff пустой, нечего проверять")
            return
        
        # Получаем ревью от Perplexity
        review = self.call_perplexity_api()
        
        if not review:
            print("❌ Не удалось получить ревью от AI")
            sys.exit(1)
        
        # Публикуем комментарий
        success = self.post_review_comment(review)
        
        if not success:
            print("❌ Не удалось опубликовать комментарий")
            sys.exit(1)
        
        print("=" * 60)
        print("✅ Код-ревью успешно завершено!")
        print("=" * 60)


def main():
    reviewer = PerplexityReviewer()
    reviewer.run()


if __name__ == "__main__":
    main()

