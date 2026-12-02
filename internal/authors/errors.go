package authors

import "kumparan/internal/httpx"

var errNameLength = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Nama author maksimal 100 karakter",
}

var errNameRequired = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Nama author tidak boleh kosong",
}

var errNameSearchLength = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Kata kunci pencarian nama maksimal 100 karakter",
}
