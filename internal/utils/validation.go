package utils

import "errors"

func IsEmpty(value string) error {
	if value == "" {
		return errors.New("field tidak boleh kosong")
	}
	return nil
}
