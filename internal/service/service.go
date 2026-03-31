package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("empty string")
	}

	if strings.HasPrefix(s, ".") || strings.HasPrefix(s, "-") {
		res := morse.ToText(s)
		if res == "" {
			return "", errors.New("failed to convert morse code")
		}
		return res, nil
	}

	res := morse.ToMorse(s)
	if res == "" {
		return "", errors.New("failed to convert text to morse")
	}

	return res, nil
}
