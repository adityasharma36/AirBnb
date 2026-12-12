package errors

import "fmt"


type ValidateError struct{
	Field string
	Message string
}

func (e * ValidateError) Error() string{
	return fmt.Sprintf("Validation Failed on %s : %s",e.Field,e.Message);
}


type DatabaseError struct{
	Message string
	Err error
}

func (e * DatabaseError) Error() string {
	return fmt.Sprintf("database Error : %s",e.Message)
}

type InternalError struct{
	Message string
	Err error
}
func (e *InternalError) Error() string {
    return fmt.Sprintf("internal server error: %s", e.Message)
}

func (e *InternalError) Unwrap() error {
    return e.Err
}

// Not Found Error
type NotFoundError struct {
    Resource string
}

func (e *NotFoundError) Error() string {
    return fmt.Sprintf("%s not found", e.Resource)
}
type QueryError struct {
    Query   string
    Message string
    Err     error
}

func (e *QueryError) Error() string {
    return fmt.Sprintf("query error: %s", e.Message)
}

func (e *QueryError) Unwrap() error {
    return e.Err
}