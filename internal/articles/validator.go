package articles

import "strings"

func (in Input) Validate() error {
	if strings.TrimSpace(in.AuthorID) == "" {
		return &errAuthorIDRequired
	}

	if in.Title == "" {
		return &errTitleRequired
	}
	if len([]rune(in.Title)) > 200 {
		return &errTitleLength
	}

	if in.Body == "" {
		return &errBodyRequired
	}
	if len(in.Body) > 50000 {
		return &errBodyLength
	}

	return nil
}
