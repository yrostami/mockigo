package handler

import mkgoErr "mockigo/internal/error"

type validator struct {
	errs []error
}

func NewValidator() *validator {
	return &validator{}
}

func (v *validator) Check(cond bool, msg string, field string) {
	if !cond {
		v.errs = append(v.errs, mkgoErr.ValidationError{Field: field, Msg: msg})
	}
}

func (v *validator) Errors() []error {
	return v.errs
}

func (v *validator) HasErrors() bool {
	return len(v.errs) > 0
}
