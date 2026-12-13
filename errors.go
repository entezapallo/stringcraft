package stringcraft

import (
	"errors"
	"fmt"
)

// DataError is a runtime data violation, always with (i,j) context.
type DataError struct {
	Msg  string
	I, J int
	Pos  int
}

func (e *DataError) Error() string {
	return fmt.Sprintf("runtime: %s (i=%d, j=%d, pos=%d)", e.Msg, e.I, e.J, e.Pos)
}

func dataErr(i, j, pos int, format string, args ...any) error {
	return &DataError{Msg: fmt.Sprintf(format, args...), I: i, J: j, Pos: pos}
}

// CompileError is a contract violation found before execution.
type CompileError struct{ Msg string }

func (e *CompileError) Error() string { return "compile: " + e.Msg }

// join accumulates validation issues the Go way (errors.Join).
func join(errs []error) error {
	var nonNil []error
	for _, e := range errs {
		if e != nil {
			nonNil = append(nonNil, e)
		}
	}
	if len(nonNil) == 0 {
		return nil
	}
	return errors.Join(nonNil...)
}
