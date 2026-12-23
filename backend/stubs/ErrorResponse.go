package stubs

type ErrorResponse struct {
	Error       string            `json:"error,omitempty"`
	FieldErrors map[string]string `json:"-"`
}
