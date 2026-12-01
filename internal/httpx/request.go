package httpx

import (
	"encoding/json"
	"io"
)

type Validator interface {
	Validate() error
}

func Bind(body io.Reader, v Validator) error {
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return &AppError{
			Kind:    KindBadRequest,
			Message: "Body tidak valid",
		}
	}
	return nil
}
