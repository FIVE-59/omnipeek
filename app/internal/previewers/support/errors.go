package support

import "errors"

func ErrTooLarge(msg string) error { return errors.New(msg) }
func ErrRead(msg string) error     { return errors.New(msg) }
