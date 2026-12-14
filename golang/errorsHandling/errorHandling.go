package errorsHandling

import "errors"

var NoArgumentException error = errors.New("no argument exception")

func GoodErrorHandling[T any](list []T) (T, error) {
	if list == nil || len(list) == 0 {
		var res T
		return res, NoArgumentException
	}
	return list[0], nil
}

func BadErrorHandling[T any](list []T) (T, error) {
	if list == nil || len(list) == 0 {
		var res T
		return res, errors.New("no argument exception")
	}
	return list[0], nil
}
