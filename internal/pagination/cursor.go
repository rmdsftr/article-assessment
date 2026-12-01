package pagination

import (
	"encoding/base64"
	"kumparan/internal/httpx"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

var ErrInvalidCursor = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Cursor tidak valid",
}

var errInvalidLimit = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Limit tidak valid",
}

type Cursor struct {
	CreatedAt time.Time
	ID        string
}

func Encode(c Cursor) string {
	raw := strconv.FormatInt(c.CreatedAt.UnixMicro(), 10) + "|" + c.ID
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func Decode(s string) (Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return Cursor{}, &ErrInvalidCursor
	}

	micros, id, found := strings.Cut(string(raw), "|")
	if !found || id == "" {
		return Cursor{}, &ErrInvalidCursor
	}

	n, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return Cursor{}, &ErrInvalidCursor
	}
	return Cursor{
		CreatedAt: time.UnixMicro(n),
		ID:        id,
	}, nil
}

func ParseLimit(s string) (int, error) {
	if s == "" {
		return DefaultLimit, nil
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 1 || n > MaxLimit {
		return 0, &errInvalidLimit
	}
	return n, nil
}
