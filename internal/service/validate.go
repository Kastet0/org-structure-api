package service

import "unicode/utf8"

func ValidateLen1to200(s string) error {
	n := utf8.RuneCountInString(s)
	if n < 1 || n > 200 {
		return ErrBadRequest
	}
	return nil
}
