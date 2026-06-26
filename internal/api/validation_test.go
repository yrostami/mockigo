package handler

import (
	"testing"

	mkgoErr "mockigo/internal/error"
)

func TestValidator_Check_PassesWhenConditionIsTrue(t *testing.T) {
	v := validator{}
	v.Check(true, "should not fail", "field1")
	if len(v.errs) != 0 {
		t.Fatalf("expected no errors, got %d", len(v.errs))
	}
}

func TestValidator_Check_AddsErrorWhenConditionIsFalse(t *testing.T) {
	v := validator{}
	v.Check(false, "must be valid", "name")
	if len(v.errs) != 1 {
		t.Fatalf("expected 1 error, got %d", len(v.errs))
	}
	valErr, ok := v.errs[0].(mkgoErr.ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", v.errs[0])
	}
	if valErr.Field != "name" {
		t.Errorf("expected field 'name', got '%s'", valErr.Field)
	}
	if valErr.Msg != "must be valid" {
		t.Errorf("expected msg 'must be valid', got '%s'", valErr.Msg)
	}
}

func TestValidator_Check_AccumulatesMultipleErrors(t *testing.T) {
	v := validator{}
	v.Check(false, "error one", "field1")
	v.Check(true, "should be ignored", "field2")
	v.Check(false, "error two", "field3")
	if len(v.errs) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(v.errs))
	}
	if v.errs[0].Error() != "field1: error one" {
		t.Errorf("unexpected first error: %s", v.errs[0].Error())
	}
	if v.errs[1].Error() != "field3: error two" {
		t.Errorf("unexpected second error: %s", v.errs[1].Error())
	}
}

func TestValidator_Check_EmptyFieldAllowed(t *testing.T) {
	v := validator{}
	v.Check(false, "some error", "")
	if len(v.errs) != 1 {
		t.Fatalf("expected 1 error, got %d", len(v.errs))
	}
	valErr, ok := v.errs[0].(mkgoErr.ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", v.errs[0])
	}
	if valErr.Field != "" {
		t.Errorf("expected empty field, got '%s'", valErr.Field)
	}
}

func TestValidator_Check_EmptyMsgAllowed(t *testing.T) {
	v := validator{}
	v.Check(false, "", "field1")
	if len(v.errs) != 1 {
		t.Fatalf("expected 1 error, got %d", len(v.errs))
	}
	valErr, ok := v.errs[0].(mkgoErr.ValidationError)
	if !ok {
		t.Fatalf("expected ValidationError, got %T", v.errs[0])
	}
	if valErr.Msg != "" {
		t.Errorf("expected empty message, got '%s'", valErr.Msg)
	}
}
