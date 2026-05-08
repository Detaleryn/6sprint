package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func MorseOrRussian(str string) (string, error) {
	str = strings.TrimSpace(str)
	if str == "" {
		return "", errors.New("Empty string")
	} else if strings.ContainsAny(str, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ") {
		return morse.ToMorse(str), nil
	} else if strings.ContainsAny(str, ".-") {
		return morse.ToText(str), nil
	}
	return "", errors.New("Unknown format")
}
