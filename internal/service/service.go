package service

import (
	"errors"
	"strings"

	morse "github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(s string) (string, error) {
	updtString := strings.TrimSpace(s)
	if updtString == "" {
		return "", errors.New("передана пустая строка")
	}
	isMorse := true
	for _, r := range updtString {
		if r == '.' || r == '-' || r == ' ' {
			continue
		} else {
			isMorse = false
			break
		}
	}
	var result string
	if isMorse {
		result = morse.ToText(updtString)
	} else {
		result = morse.ToMorse(updtString)
	}
	return result, nil
}
