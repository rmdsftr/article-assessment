package articles

import "kumparan/internal/httpx"

var errAuthorIDRequired = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "ID author wajib diisi",
}

var errTitleRequired = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Judul wajib diisi",
}

var errBodyRequired = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Body wajib diisi",
}

var errAuthorNotFound = httpx.AppError{
	Kind:    httpx.KindNotFound,
	Message: "Author tidak ditemukan",
}

var errTitleLength = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Judul mencapai batas maksimal (200 karakter)",
}

var errBodyLength = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Isi artikel mencapai batas maksimal (50.000 karakter)",
}
var errQueryCursor = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Before dan after tidak boleh diisi bersamaan",
}

var errSearchLength = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Kata kunci pencarian mencapai batas maksimal (100 karakter)",
}

var errArticleNotFound = httpx.AppError{
	Kind:    httpx.KindNotFound,
	Message: "Artikel tidak ditemukan",
}

var errNothingToUpdate = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "Tidak ada field yang diubah",
}

var errArticleIDRequired = httpx.AppError{
	Kind:    httpx.KindBadRequest,
	Message: "ID artikel wajib diisi",
}
