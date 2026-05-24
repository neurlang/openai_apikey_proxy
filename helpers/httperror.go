package helpers

// HttpError wraps an error with an HTTP status code for controller use.
type HttpError struct {
	StatusCode int
	Err        error
}

func (e *HttpError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return ""
}

func (e *HttpError) Unwrap() error {
	return e.Err
}
