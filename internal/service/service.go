package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

const ABC123 = "АБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ1234567890ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Проверка входных данных
func Convert(inputString string) (outputString string, err error) {
	if strings.ContainsAny(strings.ToTitle(inputString), ABC123) {
		outputString = morse.ToMorse(strings.ToTitle(inputString))
	} else {
		outputString = morse.ToText(inputString)
	}
	if outputString == "" {
		err = fmt.Errorf("не удалось конвертировать строку")
	}
	return outputString, err
}
