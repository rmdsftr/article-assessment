package articles

import (
	"context"
	"errors"
	"fmt"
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
	updateID       string
	updateInput    UpdateInput
	selectID       string

	list          []Article
	ada           bool
	errCek        error
	errInsert     error
	errSelect     error
	errUpdate     error
	errSelectByID error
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

func (f *fakeRepo) UpdateArticle(_ context.Context, id string, in UpdateInput) (Article, error) {
	f.updateID = id
	f.updateInput = in
	if f.errUpdate != nil {
		return Article{}, f.errUpdate
	}
	return Article{ID: id}, nil
}

func ptr(s string) *string {
	return &s
}

func samaPtr(got, want *string) bool {
	if got == nil || want == nil {
		return got == want
	}
	return *got == *want
}

func tampilPtr(p *string) string {
	if p == nil {
		return "<nil>"
	}
	return fmt.Sprintf("%q", *p)
}

func TestEditArticle(t *testing.T) {
	cases := []struct {
		test        string
		id          string
		in          UpdateInput
		errUpdate   error
		idTarget    string
		titleTarget *string
		bodyTarget  *string
		errTarget   error
	}{
		{"id-kosong", "", UpdateInput{Title: ptr("X")}, nil, "", nil, nil, &errArticleIDRequired},
		{"id-spasi-doang", "   ", UpdateInput{Title: ptr("X")}, nil, "", nil, nil, &errArticleIDRequired},
		{"tidak-ada-field", "A1", UpdateInput{}, nil, "", nil, nil, &errNothingToUpdate},
		{"title-kosong", "A1", UpdateInput{Title: ptr("")}, nil, "", nil, nil, &errTitleRequired},
		{"title-spasi-doang", "A1", UpdateInput{Title: ptr("   ")}, nil, "", nil, nil, &errTitleRequired},
		{"title-kepanjangan", "A1", UpdateInput{Title: ptr(strings.Repeat("a", 201))}, nil, "", nil, nil, &errTitleLength},
		{"body-kosong", "A1", UpdateInput{Body: ptr("")}, nil, "", nil, nil, &errBodyRequired},
		{"body-kepanjangan", "A1", UpdateInput{Body: ptr(strings.Repeat("a", 50001))}, nil, "", nil, nil, &errBodyLength},
		{"title-saja", "A1", UpdateInput{Title: ptr("Judul baru")}, nil, "A1", ptr("Judul baru"), nil, nil},
		{"body-saja", "A1", UpdateInput{Body: ptr("Isi baru")}, nil, "A1", nil, ptr("Isi baru"), nil},
		{"dua-duanya", "A1", UpdateInput{Title: ptr("Judul"), Body: ptr("Isi")}, nil, "A1", ptr("Judul"), ptr("Isi"), nil},
		{"title-ada-spasi", "A1", UpdateInput{Title: ptr("  X  ")}, nil, "A1", ptr("X"), nil, nil},
		{"repo-gagal", "A1", UpdateInput{Title: ptr("X")}, errDummy, "A1", ptr("X"), nil, errDummy},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			f := &fakeRepo{errUpdate: c.errUpdate}
			_, err := NewService(f).EditArticle(context.Background(), c.id, c.in)

			if !errors.Is(err, c.errTarget) {
				t.Fatalf("error %v, seharusnya %v", err, c.errTarget)
			}
			if f.updateID != c.idTarget {
				t.Errorf("repo dapat id %q, seharusnya %q", f.updateID, c.idTarget)
			}
			if !samaPtr(f.updateInput.Title, c.titleTarget) {
				t.Errorf("repo dapat title %s, seharusnya %s", tampilPtr(f.updateInput.Title), tampilPtr(c.titleTarget))
			}
			if !samaPtr(f.updateInput.Body, c.bodyTarget) {
				t.Errorf("repo dapat body %s, seharusnya %s", tampilPtr(f.updateInput.Body), tampilPtr(c.bodyTarget))
			}
		})
	}
}

func (f *fakeRepo) SelectArticleByID(_ context.Context, id string) (Article, error) {
	f.selectID = id
	if f.errSelectByID != nil {
		return Article{}, f.errSelectByID
	}
	return Article{ID: id}, nil
}

func TestFetchArticle(t *testing.T) {
	cases := []struct {
		test          string
		id            string
		errSelectByID error
		idTarget      string
		errTarget     error
	}{
		{"id-kosong", "", nil, "", &errArticleIDRequired},
		{"id-spasi-doang", "   ", nil, "", &errArticleIDRequired},
		{"id-ada-spasi", "  A1  ", nil, "A1", nil},
		{"berhasil", "A1", nil, "A1", nil},
		{"repo-gagal", "A1", errDummy, "A1", errDummy},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			f := &fakeRepo{errSelectByID: c.errSelectByID}
			_, err := NewService(f).FetchArticle(context.Background(), c.id)

			if !errors.Is(err, c.errTarget) {
				t.Fatalf("error %v, seharusnya %v", err, c.errTarget)
			}
			if f.selectID != c.idTarget {
				t.Errorf("repo dapat id %q, seharusnya %q", f.selectID, c.idTarget)
			}
		})
	}
}

func TestFetchArticlesAuthorID(t *testing.T) {
	cases := []struct {
		test   string
		input  string
		target string
	}{
		{"di-trim", "  A1  ", "A1"},
		{"spasi-doang-dianggap-kosong", "   ", ""},
		{"kosong", "", ""},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			f := &fakeRepo{list: []Article{}}
			if _, err := NewService(f).FetchArticles(context.Background(), ArticleFilter{Limit: 3, AuthorID: c.input}); err != nil {
				t.Fatalf("error tidak terduga: %v", err)
			}
			if f.filterDiterima.AuthorID != c.target {
				t.Errorf("repo dapat author_id %q, seharusnya %q", f.filterDiterima.AuthorID, c.target)
			}
		})
	}
}

func TestFetchArticlesAuthorName(t *testing.T) {
	cases := []struct {
		test   string
		input  string
		target string
	}{
		{"di-trim", "  Kantor Berita  ", "Kantor Berita"},
		{"spasi-doang-dianggap-kosong", "   ", ""},
		{"kosong", "", ""},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			f := &fakeRepo{list: []Article{}}
			if _, err := NewService(f).FetchArticles(context.Background(), ArticleFilter{Limit: 3, AuthorName: c.input}); err != nil {
				t.Fatalf("error tidak terduga: %v", err)
			}
			if f.filterDiterima.AuthorName != c.target {
				t.Errorf("repo dapat nama author %q, seharusnya %q", f.filterDiterima.AuthorName, c.target)
			}
		})
	}
}

func TestEscapeLike(t *testing.T) {
	cases := []struct {
		test   string
		input  string
		target string
	}{
		{"biasa", "kantor", "kantor"},
		{"persen", "50%", `50\%`},
		{"underscore", "a_b", `a\_b`},
		{"backslash", `a\b`, `a\b`},
		{"campur", `%a_b\c`, `\%a\_b\c`},
		{"kosong", "", ""},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			if got := escapeLike(c.input); got != c.target {
				t.Errorf("escapeLike(%q) = %q, seharusnya %q", c.input, got, c.target)
			}
		})
	}
}
