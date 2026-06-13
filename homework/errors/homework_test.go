package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// go test -v homework_test.go

type MultiError struct {
	errors []error
}

func (e *MultiError) Error() string {
	msg := fmt.Sprintf("%d errors occured:\n", len(e.errors))
	for _, err := range e.errors {
		msg += fmt.Sprintf("\t* %s", err.Error())
	}
	msg += "\n"
	return msg
}

func Append(err error, errs ...error) *MultiError {
	var multiErr *MultiError
	if err == nil && len(errs) == 0 {
		return nil
	}

	switch e := err.(type) {
	case *MultiError:
		multiErr = e
	default:
		if err != nil {
			multiErr = &MultiError{errors: []error{err}}
		} else {
			multiErr = &MultiError{}
		}
	}

	for _, e := range errs {
		if e == nil {
			continue
		}
		if me, ok := e.(*MultiError); ok {
			multiErr.errors = append(multiErr.errors, me.errors...)
		} else {
			multiErr.errors = append(multiErr.errors, e)
		}
	}

	if len(multiErr.errors) == 0 {
		return nil
	}
	return multiErr
}

func TestMultiError(t *testing.T) {
	var err error
	err = Append(err, errors.New("error 1"))
	err = Append(err, errors.New("error 2"))

	expectedMessage := "2 errors occured:\n\t* error 1\t* error 2\n"
	assert.EqualError(t, err, expectedMessage)
}
