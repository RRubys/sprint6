package service

import "github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"

// Функция проверки вида данных: морзе или текст
func checkMorse(data string) bool {
	for _, symbol := range data {
		switch symbol {
		case '-', '.', ' ':
		default:
			return false
		}
	}
	return true
}

// Функция преобразования одного вида к другому
func Transform(data string) string {
	if checkMorse(data) {
		return morse.ToText(data)
	}
	return morse.ToMorse(data)
}
