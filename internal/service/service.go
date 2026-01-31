package service

//В этом пакете вы реализуете функцию автоматического определения кода Морзе или обычного текста из переданной строки (функция находится в файле morse.go).
// Если передан обычный текст, функция должна переконвертировать его в код Морзе и вернуть; и наоборот — если был передан код Морзе,
// функция должна переконвертировать его в обычный текст и вернуть.
// Для реализации этой функции придётся обратиться к стандартной библиотеке, а именно — к пакету strings.
// В этом пакете есть хорошие примеры, которые демонстрируют, как можно решить эту задачу.
// Не забудьте обработать ошибки и вернуть их.

import (
	"errors"
	"strings"

	"final6/pkg/morse"
)

// Функция ConvertMorse принимает строку input и определяет, является ли она кодом Морзе или обычным текстом.
func ConvertMorse(input string) (string, error) {
	trimmedInput := strings.TrimSpace(input)
	if trimmedInput == "" {
		return "", errors.New("input string is empty")
	}
	// Проверяем, является ли входная строка кодом Морзе
	if isMorseCode(trimmedInput) {
		// Конвертируем код Морзе в текст (используем существующую функцию ToText)
		decoded := morse.ToText(trimmedInput)
		return decoded, nil
	}
	// Конвертируем текст в код Морзе (используем существующую функцию ToMorse)
	encoded := morse.ToMorse(trimmedInput)
	return encoded, nil
}

// Вспомогательная функция для проверки, является ли строка кодом Морзе
func isMorseCode(input string) bool {
	for _, char := range input {
		if char != '.' && char != '-' && char != ' ' && char != '/' {
			return false
		}
	}
	return true
}
