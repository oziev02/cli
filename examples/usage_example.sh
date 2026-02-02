#!/bin/bash

# Пример использования распределённой grep утилиты

echo "=== Пример 1: Локальный режим (без серверов) ==="
echo "line1
test line
line3
test again
final line" > /tmp/test_grep.txt

echo "Поиск 'test' в файле:"
./bin/mygrep -pattern "test" /tmp/test_grep.txt
echo ""

echo "=== Пример 2: С номерами строк ==="
./bin/mygrep -pattern "test" -n /tmp/test_grep.txt
echo ""

echo "=== Пример 3: Только количество ==="
./bin/mygrep -pattern "test" -c /tmp/test_grep.txt
echo ""

echo "=== Пример 4: Регистронезависимый поиск ==="
./bin/mygrep -pattern "TEST" -i /tmp/test_grep.txt
echo ""

echo "=== Пример 5: Инвертированный поиск ==="
./bin/mygrep -pattern "test" -v /tmp/test_grep.txt
echo ""

echo "=== Пример 6: Распределённый режим ==="
echo "Для распределённого режима нужно запустить серверы:"
echo "  Terminal 1: ./bin/mygrep-server -address :8080"
echo "  Terminal 2: ./bin/mygrep-server -address :8081"
echo "  Terminal 3: ./bin/mygrep-server -address :8082"
echo ""
echo "Затем выполнить:"
echo "  ./bin/mygrep -pattern 'test' -servers 'localhost:8080,localhost:8081,localhost:8082' /tmp/test_grep.txt"
echo ""

# Очистка
rm -f /tmp/test_grep.txt

