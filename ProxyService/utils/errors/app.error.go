package errors

import "fmt"

type InternalError struct {
	Message string
	Err     error
}

func (e *InternalError) Error() string {
	return fmt.Sprintf("internal server error: %s", e.Message)
}

func (e *InternalError) Unwrap() error {
	return e.Err
}

type ProxyError struct {
	Service string
	Err     error
}

func (e *ProxyError) Error() string {
	return fmt.Sprintf("proxy error for service %s: %v", e.Service, e.Err)
}

func (e *ProxyError) Unwrap() error {
	return e.Err
}
