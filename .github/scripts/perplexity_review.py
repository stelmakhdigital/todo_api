#!/usr/bin/env python3
"""
Скрипт для автоматического код-ревью через Perplexity AI
"""

import os
import sys
import requests
import re

PERPLEXITY_API_URL = "https://api.perplexity.ai/chat/completions"
GITHUB_API_URL = "https://api.github.com"
MAX_DIFF_SIZE = 25000
FILE_PRIORITIES = {
    '.go': 10,
    '.yml': 8,
    '.yaml': 8,
    'Dockerfile': 9,
    '.json': 7,
    '.py': 9,
    '.md': 3,
    '.txt': 2,
}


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
    
    def split_diff_by_files(self) -> list[dict[str, str]]:
        """Разбивает diff на отдельные файлы с приоритетами"""
        file_diffs = []
        current_file = None
        current_diff = []
        
        for line in self.pr_diff.split('\n'):
            # Новый файл начинается с "diff --git"
            if line.startswith('diff --git'):
                # Сохраняем предыдущий файл
                if current_file and current_diff:
                    file_diffs.append({
                        'file': current_file,
                        'diff': '\n'.join(current_diff),
                        'priority': self._get_file_priority(current_file),
                        'size': len('\n'.join(current_diff))
                    })
                
                # Извлекаем имя файла
                match = re.search(r'b/(.+)$', line)
                current_file = match.group(1) if match else "unknown"
                current_diff = [line]
            else:
                current_diff.append(line)
        
        # Добавляем последний файл
        if current_file and current_diff:
            file_diffs.append({
                'file': current_file,
                'diff': '\n'.join(current_diff),
                'priority': self._get_file_priority(current_file),
                'size': len('\n'.join(current_diff))
            })
        
        # Сортируем по приоритету (выше = важнее)
        file_diffs.sort(key=lambda x: x['priority'], reverse=True)
        
        return file_diffs
    
    def _get_file_priority(self, filename: str) -> int:
        """Возвращает приоритет файла по расширению"""
        for ext, priority in FILE_PRIORITIES.items():
            if filename.endswith(ext) or ext in filename:
                return priority
        return 1  # Дефолтный приоритет
    
    def build_smart_diff(self, file_diffs: list[dict], max_size: int = MAX_DIFF_SIZE) -> tuple[str, list[str], list[str]]:
        """
        Собирает diff умно, приоритизируя важные файлы
        Возвращает: (собранный_diff, включенные_файлы, пропущенные_файлы)
        """
        result_diff = []
        included_files = []
        skipped_files = []
        current_size = 0
        
        for item in file_diffs:
            new_size = current_size + item['size'] + 2  # +2 для переносов
            
            if new_size <= max_size:
                result_diff.append(item['diff'])
                included_files.append(f"{item['file']} (priority: {item['priority']})")
                current_size = new_size
            else:
                skipped_files.append(f"{item['file']} (priority: {item['priority']}, size: {item['size']})")
        
        return '\n\n'.join(result_diff), included_files, skipped_files

    def get_review_prompt(self, diff: str, included_files: list[str], skipped_files: list[str]) -> str:
        """Генерирует промпт для Perplexity AI"""
        skipped_notice = ""
        if skipped_files:
            skipped_notice = f"""

**⚠️ ВНИМАНИЕ: Некоторые файлы пропущены из-за размера diff:**
{chr(10).join(f'- {f}' for f in skipped_files)}

**Рекомендация:** Проверь эти файлы вручную или раздели PR на несколько меньших."""
        
        return f"""Ты - опытный Go разработчик и ментор. Проведи детальное код-ревью следующих изменений в Go проекте (отвечай кратко и по делу).

**Проверенные файлы (приоритизированы):**
{chr(10).join(f'- {f}' for f in included_files)}{skipped_notice}

**Diff изменений:**
```diff
{diff}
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

    def call_perplexity_api(self, prompt: str) -> str | None:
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
                    "content": prompt
                }
            ],
            "temperature": 0.2,
            "max_tokens": 6000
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
        print(f"📊 Размер diff: {len(self.pr_diff)} символов")
        print("=" * 60)
        
        if not self.pr_diff.strip():
            print("⚠️ Diff пустой, нечего проверять")
            return
        
        # Разбиваем diff на файлы и приоритизируем
        print("🔍 Анализ и приоритизация файлов...")
        file_diffs = self.split_diff_by_files()
        
        # Собираем умный diff с приоритетами
        smart_diff, included_files, skipped_files = self.build_smart_diff(file_diffs)
        
        print(f"✅ Включено файлов: {len(included_files)}")
        print(f"⚠️  Пропущено файлов: {len(skipped_files)}")
        print(f"📊 Итоговый размер diff: {len(smart_diff)} символов")
        
        if skipped_files:
            print("\n⚠️  ПРОПУЩЕННЫЕ ФАЙЛЫ (из-за размера):")
            for f in skipped_files[:5]:  # Показываем первые 5
                print(f"   - {f}")
            if len(skipped_files) > 5:
                print(f"   ... и еще {len(skipped_files) - 5}")
        
        print("=" * 60)
        
        # Генерируем промпт
        prompt = self.get_review_prompt(smart_diff, included_files, skipped_files)
        
        # Получаем ревью от Perplexity
        review = self.call_perplexity_api(prompt)
        
        if not review:
            print("❌ Не удалось получить ревью от AI")
            sys.exit(1)
        
        # Добавляем статистику в начало комментария
        stats_section = self._build_stats_section(included_files, skipped_files)
        full_review = stats_section + "\n\n" + review
        
        # Публикуем комментарий
        success = self.post_review_comment(full_review)
        
        if not success:
            print("❌ Не удалось опубликовать комментарий")
            sys.exit(1)
        
        print("=" * 60)
        print("✅ Код-ревью успешно завершено!")
        print("=" * 60)
    
    def _build_stats_section(self, included_files: list[str], skipped_files: list[str]) -> str:
        """Создает секцию со статистикой проверки"""
        stats = f"""### 📊 Статистика проверки

**Проверено файлов:** {len(included_files)}  
**Пропущено файлов:** {len(skipped_files)}"""
        
        if skipped_files:
            stats += f"""

<details>
<summary>⚠️ Пропущенные файлы (нажмите чтобы развернуть)</summary>

{chr(10).join(f'- `{f}`' for f in skipped_files)}

**Рекомендация:** Проверьте эти файлы вручную или разделите PR на несколько меньших.
</details>"""
        
        return stats


def main():
    reviewer = PerplexityReviewer()
    reviewer.run()


if __name__ == "__main__":
    main()

