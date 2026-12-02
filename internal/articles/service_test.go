package articles

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"kumparan/internal/pagination"
)

var errDummy = errors.New("db mati")

type fakeRepo struct {
	filterDiterima ArticleFilter
	authorIDCek    string
	insertInput    Input

	list      []Article
	ada       bool
	errCek    error
	errInsert error
	errSelect error
}

func (f *fakeRepo) InsertArticle(_ context.Context, body Input) (Article, error) {
	f.insertInput = body
	if f.errInsert != nil {
		return Article{}, f.errInsert
	}
	return Article{ID: "xxxxx", Title: body.Title, Body: body.Body}, nil
}

func (f *fakeRepo) AuthorExists(_ context.Context, id string) (bool, error) {
	f.authorIDCek = id
	if f.errCek != nil {
		return false, f.errCek
	}
	return f.ada, nil
}

func (f *fakeRepo) SelectArticles(_ context.Context, filter ArticleFilter) ([]Article, error) {
	f.filterDiterima = filter
	if f.errSelect != nil {
		return nil, f.errSelect
	}
	return f.list, nil
}

func artikel(id string, menit int) Article {
	return Article{
		ID:        id,
		CreatedAt: time.Date(2026, 1, 1, 0, menit, 0, 0, time.UTC),
	}
}

func gabungID(list []Article) string {
	var s string
	for _, a := range list {
		s += a.ID
	}
	return s
}

func idCursor(t *testing.T, enc string) string {
	t.Helper()
	if enc == "" {
		return ""
	}
	c, err := pagination.Decode(enc)
	if err != nil {
		t.Fatalf("cursor %q gagal didecode: %v", enc, err)
	}
	return c.ID
}

func TestFetchArticles(t *testing.T) {
	const limit = 3
	A, B, C, D := artikel("A", 6), artikel("B", 5), artikel("C", 4), artikel("D", 3)
	anchor := &pagination.Cursor{}

	cases := []struct {
		test       string
		list       []Article
		errSelect  error
		before     *pagination.Cursor
		after      *pagination.Cursor
		isiTarget  string
		prevTarget string
		nextTarget string
		errTarget  error
	}{
		{"halaman-pertama-ada-lanjutan", []Article{A, B, C, D}, nil, nil, nil, "ABC", "", "C", nil},
		{"halaman-pertama-habis", []Article{A, B}, nil, nil, nil, "AB", "", "", nil},
		{"after-ada-lanjutan", []Article{A, B, C, D}, nil, nil, anchor, "ABC", "A", "C", nil},
		{"after-habis", []Article{A, B}, nil, nil, anchor, "AB", "A", "", nil},
		{"before-ada-lanjutan", []Article{D, C, B, A}, nil, anchor, nil, "BCD", "B", "D", nil},
		{"before-habis", []Article{C, B, A}, nil, anchor, nil, "ABC", "", "C", nil},
		{"kosong", []Article{}, nil, nil, nil, "", "", "", nil},
		{"select-gagal", nil, errDummy, nil, nil, "", "", "", errDummy},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			f := &fakeRepo{list: c.list, errSelect: c.errSelect}
			page, err := NewService(f).FetchArticles(context.Background(), ArticleFilter{Limit: limit, Before: c.before, After: c.after})

			if !errors.Is(err, c.errTarget) {
				t.Fatalf("error %v, seharusnya %v", err, c.errTarget)
			}
			if f.filterDiterima.Limit != limit+1 {
				t.Errorf("repo diminta %v baris, seharusnya %v", f.filterDiterima.Limit, limit+1)
			}
			if got := gabungID(page.Articles); got != c.isiTarget {
				t.Errorf("isi halaman %q, seharusnya %q", got, c.isiTarget)
			}
			if got := idCursor(t, page.PrevCursor); got != c.prevTarget {
				t.Errorf("prev_cursor %q, seharusnya %q", got, c.prevTarget)
			}
			if got := idCursor(t, page.NextCursor); got != c.nextTarget {
				t.Errorf("next_cursor %q, seharusnya %q", got, c.nextTarget)
			}
		})
	}
}

func TestAddArticle(t *testing.T) {
	valid := Input{AuthorID: "A1", Title: "Judul", Body: "Isi artikel"}

	cases := []struct {
		test         string
		body         Input
		ada          bool
		errCek       error
		errInsert    error
		authorTarget string
		errTarget    error
	}{
		{"author-id-kosong", Input{Title: "Judul", Body: "Isi"}, false, nil, nil, "", &errAuthorIDRequired},
		{"judul-kosong", Input{AuthorID: "A1", Body: "Isi"}, false, nil, nil, "", &errTitleRequired},
		{"isi-kosong", Input{AuthorID: "A1", Title: "Judul"}, false, nil, nil, "", &errBodyRequired},
		{"judul-kepanjangan", Input{AuthorID: "A1", Title: strings.Repeat("a", 201), Body: "Isi"}, false, nil, nil, "", &errTitleLength},
		{"isi-kepanjangan", Input{AuthorID: "A1", Title: "Judul", Body: strings.Repeat("a", 50001)}, false, nil, nil, "", &errBodyLength},
		{"author-tidak-ada", valid, false, nil, nil, "A1", &errAuthorNotFound},
		{"cek-author-gagal", valid, false, errDummy, nil, "A1", errDummy},
		{"insert-gagal", valid, true, nil, errDummy, "A1", errDummy},
		{"berhasil", valid, true, nil, nil, "A1", nil},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			f := &fakeRepo{ada: c.ada, errCek: c.errCek, errInsert: c.errInsert}
			_, err := NewService(f).AddArticle(context.Background(), c.body)

			if !errors.Is(err, c.errTarget) {
				t.Fatalf("error %v, seharusnya %v", err, c.errTarget)
			}
			if f.authorIDCek != c.authorTarget {
				t.Errorf("repo dicek dengan author %q, seharusnya %q", f.authorIDCek, c.authorTarget)
			}
		})
	}
}

func TestAddArticleTrimTidakKonsisten(t *testing.T) {
	f := &fakeRepo{ada: true}
	body := Input{AuthorID: " A1 ", Title: "Judul", Body: "Isi artikel"}

	if _, err := NewService(f).AddArticle(context.Background(), body); err != nil {
		t.Fatalf("error tidak terduga: %v", err)
	}

	if f.authorIDCek != "A1" {
		t.Errorf("AuthorExists dapat %q, seharusnya %q", f.authorIDCek, "A1")
	}
	if f.insertInput.AuthorID != " A1 " {
		t.Errorf("InsertArticle dapat %q, seharusnya %q", f.insertInput.AuthorID, " A1 ")
	}
}

func TestFetchArticlesSearch(t *testing.T) {
	t.Run("keyword-di-trim", func(t *testing.T) {
		f := &fakeRepo{list: []Article{}}
		if _, err := NewService(f).FetchArticles(context.Background(), ArticleFilter{Limit: 3, Search: "  titan  "}); err != nil {
			t.Fatalf("error tidak terduga: %v", err)
		}
		if f.filterDiterima.Search != "titan" {
			t.Errorf("repo dapat keyword %q, seharusnya %q", f.filterDiterima.Search, "titan")
		}
	})

	t.Run("spasi-doang-dianggap-kosong", func(t *testing.T) {
		f := &fakeRepo{list: []Article{}}
		if _, err := NewService(f).FetchArticles(context.Background(), ArticleFilter{Limit: 3, Search: "   "}); err != nil {
			t.Fatalf("error tidak terduga: %v", err)
		}
		if f.filterDiterima.Search != "" {
			t.Errorf("repo dapat keyword %q, seharusnya kosong", f.filterDiterima.Search)
		}
	})

	t.Run("keyword-kepanjangan", func(t *testing.T) {
		f := &fakeRepo{list: []Article{}}
		_, err := NewService(f).FetchArticles(context.Background(), ArticleFilter{Limit: 3, Search: strings.Repeat("a", 101)})
		if !errors.Is(err, &errSearchLength) {
			t.Fatalf("error %v, seharusnya %v", err, &errSearchLength)
		}
		if f.filterDiterima.Limit != 0 {
			t.Error("repo seharusnya tidak dipanggil kalau keyword kepanjangan")
		}
	})
}
