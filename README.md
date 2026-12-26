# Excel Importer

CLI для импорта данных из Excel в PostgreSQL. Для чтения файлов `.xlsx` используется Excelize, для работы с PostgreSQL использовал pgx.

## Как работает

Программа открывает книгу и читает выбранный лист. Первую строку она принимает заголовками столбцов, остальные данными.

Имена столбцов берутся из `information_schema.columns`. Перед сравнением программа удаляет пробелы по краям заголовков Excel. Порядок столбцов может отличаться. Если имена совпали, строки вставляются в таблицу в одной транзакции. При ошибке изменения откатываются.

## Запуск

Для запуска нужны Go версии из `go.mod`, работающий PostgreSQL и файл `.xlsx`. Команды ниже рассчитаны на запуск из корня проекта.

### 1. Загрузить зависимости

```bash
go mod download
```

### 2. Создать базу и таблицу

Подключись к PostgreSQL

```bash
psql -d postgres
```

Внутри `psql` создай базу и перейди в неё

```sql
CREATE DATABASE dealership_demo;
```

```text
\c dealership_demo
```

Для примера создадим таблицу клиентов автосалона

```sql
CREATE TABLE public.clients (
    client_id INTEGER PRIMARY KEY,
    full_name TEXT NOT NULL,
    home_address TEXT,
    phone TEXT UNIQUE NOT NULL
);
```

Выйти из `psql` можно командой `\q`.

### 3. Указать подключение

Выполни команду в терминале. Вместо `USER` и `PASSWORD` укажи имя пользователя и пароль PostgreSQL. Если в пароле есть специальные символы, используй их URL-кодирование.

macOS и Linux, Bash или zsh

```bash
export DATABASE_URL="postgres://USER:PASSWORD@localhost:5432/dealership_demo"
```

Windows, PowerShell

```powershell
$env:DATABASE_URL = "postgres://USER:PASSWORD@localhost:5432/dealership_demo"
```

Переменная действует в текущем сеансе терминала. На Windows команды `go` и `psql` должны быть доступны в `PATH`.

### 4. Импортировать данные

В книге Excel создай лист `Клиенты`. В первой строке укажи `client_id`, `full_name`, `home_address` и `phone`. Ниже размести данные клиентов.

macOS и Linux

```bash
go run ./cmd/importer "$HOME/Downloads/Автосалон.xlsx" "Клиенты" clients
```

Windows, PowerShell

```powershell
go run ./cmd/importer "$env:USERPROFILE\Downloads\Автосалон.xlsx" "Клиенты" clients
```

Вместо пути из примера укажи путь к своей книге. После него идут название листа Excel и имя таблицы PostgreSQL. Сейчас программа работает с таблицами схемы `public`.

При успешной загрузке в терминале появится `успешно`.

### 5. Проверить результат

Подключись к базе в том же терминале

```bash
psql "$DATABASE_URL"
```

В PowerShell используй

```powershell
psql "$env:DATABASE_URL"
```

Выполни запрос в `psql`

```sql
SELECT * FROM public.clients;
```

## Пример работы

### Данные в Excel

![Лист клиентов в Excel](docs/images/excel.png)

### Создание таблицы

![Создание и структура таблицы clients](docs/images/postgres-schema.png)

### Результат импорта

![Успешный импорт и записи в PostgreSQL](docs/images/import-result.png)

## Структура проекта

```text
cmd/importer/       запуск программы и обработка аргументов
internal/xlsx/      чтение Excel
internal/postgres/  получение столбцов и вставка строк
docs/images/        скриншоты
```

## Ограничения

Таблица должна существовать до запуска. Импорт добавляет строки через `INSERT`. Если загрузить те же записи повторно и нарушить ограничение уникальности, транзакция откатится. Обновление записей и экспорт в Excel пока не поддерживаются.
