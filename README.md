# Распределённая CLI-утилита grep

Распределённая версия утилиты `grep` с поддержкой работы в многосерверном режиме, кворумом и конкурентностью.

## Архитектура

Проект следует принципам чистой архитектуры и DDD:

- **Domain** (`internal/domain`) - бизнес-логика, сущности, интерфейсы
- **Application** (`internal/application`) - use cases, сервисы приложения
- **Infrastructure** (`internal/infrastructure`) - сетевые соединения, I/O
- **Presentation** (`cmd/`) - CLI интерфейс

## Возможности

- ✅ Распределённая обработка данных на нескольких серверах
- ✅ Кворум-консенсус (N/2+1 серверов должны успешно обработать данные)
- ✅ Конкурентная обработка с использованием горутин и каналов
- ✅ Graceful shutdown для серверов
- ✅ Обработка ошибок с использованием `errors.Is()`
- ✅ Поддержка стандартных флагов grep: `-i`, `-v`, `-n`, `-c`
- ✅ Работа без серверов (локальный режим)

## Сборка

```bash
make build
```

Или вручную:

```bash
go build -o bin/mygrep-server ./cmd/server
go build -o bin/mygrep ./cmd/client
```

## Использование

### Запуск сервера

```bash
# Сервер 1
./bin/mygrep-server -address :8080

# Сервер 2 (в другом терминале)
./bin/mygrep-server -address :8081

# Сервер 3 (в другом терминале)
./bin/mygrep-server -address :8082
```

### Запуск клиента

```bash
# Локальный режим (без серверов)
./bin/mygrep -pattern "test" file.txt

# Распределённый режим
./bin/mygrep -pattern "test" -servers "localhost:8080,localhost:8081,localhost:8082" file.txt

# С флагами
./bin/mygrep -pattern "TEST" -i -n file.txt  # case insensitive, line numbers
./bin/mygrep -pattern "test" -c file.txt     # count only
./bin/mygrep -pattern "test" -v file.txt     # invert match
```

### Флаги

- `-pattern` - паттерн для поиска (обязательный)
- `-servers` - список серверов через запятую (опционально)
- `-i` - регистронезависимый поиск
- `-v` - инвертировать совпадения
- `-n` - показывать номера строк
- `-c` - показывать только количество совпадений
- `-timeout` - таймаут запросов (по умолчанию 10s)

## Примеры

Создайте тестовый файл:

```bash
cat > test.txt << EOF
line1
test line
line3
test again
final line
EOF
```

Запустите примеры:

```bash
make examples
```

Или вручную:

```bash
# Простой поиск
./bin/mygrep -pattern "test" test.txt

# С номерами строк
./bin/mygrep -pattern "test" -n test.txt

# Только количество
./bin/mygrep -pattern "test" -c test.txt

# Регистронезависимый
./bin/mygrep -pattern "TEST" -i test.txt
```

## Тестирование

```bash
make test
```

Или:

```bash
go test -v ./...
```

## Сравнение с оригинальным grep

Для сравнения результатов:

```bash
# Оригинальный grep
grep "test" test.txt

# Наша утилита
./bin/mygrep -pattern "test" test.txt
```

## Кворум

Система использует кворум-консенсус: для N серверов требуется успешная обработка минимум (N/2+1) серверов. Если кворум не достигнут, клиент вернёт ошибку.

Пример:
- 3 сервера → требуется 2 успешных ответа
- 5 серверов → требуется 3 успешных ответа

## Graceful Shutdown

Серверы поддерживают graceful shutdown при получении SIGTERM или SIGINT. Все активные соединения завершаются корректно перед остановкой сервера.

## Структура проекта

```
.
├── cmd/
│   ├── client/          # CLI клиент
│   └── server/          # Сервер
├── internal/
│   ├── domain/          # Доменная логика
│   ├── application/     # Use cases
│   └── infrastructure/  # Инфраструктура (сеть)
├── Makefile
├── README.md
└── go.mod
```

