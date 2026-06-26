package error

import "fmt"

type ValidationError struct {
	Field string `json:"field"`
	Msg   string `jsom:"message"`
}

func (ve ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", ve.Field, ve.Msg)
}

type NotFoundError struct {
	ResourceId string `json:"resourceId"`
}

func (err NotFoundError) Error() string {
	return fmt.Sprintf("no resource found with id %s", err.ResourceId)
}

type DuplicatedIdError struct {
	Id string `json:"id"`
}

func (err DuplicatedIdError) Error() string {
	return fmt.Sprintf("a resource with id %s already exists", err.Id)
}

type UnsupportedError struct {
	Msg string `json:"message"`
}

func (err UnsupportedError) Error() string {
	return err.Msg
}

type InternalError struct {
	Err error
}

func (err InternalError) Error() string {
	return "Server Internal Error"
}
