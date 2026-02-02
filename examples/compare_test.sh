#!/bin/bash

# Скрипт для сравнения результатов с оригинальным grep

TEST_FILE="test_compare.txt"

# Создаём тестовый файл
cat > "$TEST_FILE" << EOF
line1
test line
line3
test again
final line
another test
EOF

echo "=== Тест 1: Простой поиск ==="
echo "Оригинальный grep:"
grep "test" "$TEST_FILE"
echo ""
echo "Наша утилита:"
../bin/mygrep -pattern "test" "$TEST_FILE"
echo ""

echo "=== Тест 2: Case insensitive ==="
echo "Оригинальный grep:"
grep -i "TEST" "$TEST_FILE"
echo ""
echo "Наша утилита:"
../bin/mygrep -pattern "TEST" -i "$TEST_FILE"
echo ""

echo "=== Тест 3: Count only ==="
echo "Оригинальный grep:"
grep -c "test" "$TEST_FILE"
echo ""
echo "Наша утилита:"
../bin/mygrep -pattern "test" -c "$TEST_FILE"
echo ""

echo "=== Тест 4: Line numbers ==="
echo "Оригинальный grep:"
grep -n "test" "$TEST_FILE"
echo ""
echo "Наша утилита:"
../bin/mygrep -pattern "test" -n "$TEST_FILE"
echo ""

echo "=== Тест 5: Invert match ==="
echo "Оригинальный grep:"
grep -v "test" "$TEST_FILE"
echo ""
echo "Наша утилита:"
../bin/mygrep -pattern "test" -v "$TEST_FILE"
echo ""

# Очистка
rm -f "$TEST_FILE"

