package authors

import (
	"strings"
)

func (in Input) Validate() error {
	if strings.TrimSpace(in.Name) == "" {
		return &errNameRequired
	}
	if len([]rune(in.Name)) > 100 {
		return &errNameLength
	}
	return nil
}
