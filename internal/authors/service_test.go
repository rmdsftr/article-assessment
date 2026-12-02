package authors

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var errDummy = errors.New("db mati")

type fakeRepo struct {
	nama       string
	namaFilter string
	list       []Author
	err        error
}

func (f *fakeRepo) InsertAuthor(_ context.Context, name string) (Author, error) {
	f.nama = name
	if f.err != nil {
		return Author{}, f.err
	}
	return Author{ID: "xxxxx", Name: name}, nil
}

func (f *fakeRepo) SelectAuthors(_ context.Context, nama string) ([]Author, error) {
	f.namaFilter = nama
	if f.err != nil {
		return nil, f.err
	}
	return f.list, nil
}

func TestAddAuthor(t *testing.T) {
	cases := []struct {
		test       string
		body       Input
		namaTarget string
		errTarget  error
	}{
		{"name-kosong", Input{Name: ""}, "", &errNameRequired},
		{"kepanjangan", Input{Name: strings.Repeat("a", 110)}, "", &errNameLength},
		{"ada-spacing", Input{Name: " Levi Ackerman "}, "Levi Ackerman", nil},
		{"berhasil", Input{Name: "Levi Ackerman"}, "Levi Ackerman", nil},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			f := &fakeRepo{}
			_, err := NewService(f).AddAuthor(context.Background(), c.body)
			if !errors.Is(err, c.errTarget) {
				t.Fatalf("error %v, seharusnya %v", err, c.errTarget)
			}
			if f.nama != c.namaTarget {
				t.Errorf("seharusnya nama %v, dapat %v", c.namaTarget, f.nama)
			}
		})
	}
}

func TestFetchAuthors(t *testing.T) {
	cases := []struct {
		test       string
		isi        []Author
		repoErr    error
		namaTarget []string
		errTarget  error
	}{
		{"kosong", []Author{}, nil, nil, nil},
		{"ada", []Author{
			{ID: "xxxxx", Name: "Levi Ackerman"},
			{ID: "yyyyy", Name: "Mikasa Ackerman"},
		}, nil, []string{"Levi Ackerman", "Mikasa Ackerman"}, nil},
		{"repo gagal", []Author{}, errDummy, []string{}, errDummy},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			res, err := NewService(&fakeRepo{list: c.isi, err: c.repoErr}).FetchAuthors(context.Background(), "")
			if !errors.Is(err, c.errTarget) {
				t.Fatalf("error %v, seharusnya %v", err, c.errTarget)
			}
			if len(res) != len(c.namaTarget) {
				t.Fatalf("seharusnya jumlah data %v, bukan %v", len(c.namaTarget), len(res))
			}
			for i, target := range c.namaTarget {
				if res[i].Name != target {
					t.Errorf("seharusnya nama %v, bukan %v", target, res[i].Name)
				}
			}
		})
	}
}

func TestFetchAuthorsSearch(t *testing.T) {
	t.Run("keyword-di-trim", func(t *testing.T) {
		f := &fakeRepo{list: []Author{}}
		if _, err := NewService(f).FetchAuthors(context.Background(), "  ackerman  "); err != nil {
			t.Fatalf("error tidak terduga: %v", err)
		}
		if f.namaFilter != "ackerman" {
			t.Errorf("repo dapat keyword %q, seharusnya %q", f.namaFilter, "ackerman")
		}
	})

	t.Run("spasi-doang-dianggap-kosong", func(t *testing.T) {
		f := &fakeRepo{list: []Author{}}
		if _, err := NewService(f).FetchAuthors(context.Background(), "   "); err != nil {
			t.Fatalf("error tidak terduga: %v", err)
		}
		if f.namaFilter != "" {
			t.Errorf("repo dapat keyword %q, seharusnya kosong", f.namaFilter)
		}
	})

	t.Run("keyword-kepanjangan", func(t *testing.T) {
		f := &fakeRepo{list: []Author{}}
		_, err := NewService(f).FetchAuthors(context.Background(), strings.Repeat("a", 101))
		if !errors.Is(err, &errNameSearchLength) {
			t.Fatalf("error %v, seharusnya %v", err, &errNameSearchLength)
		}
		if f.namaFilter != "" {
			t.Error("repo seharusnya tidak dipanggil kalau keyword kepanjangan")
		}
	})
}

func TestEscapeLike(t *testing.T) {
	cases := []struct {
		test   string
		input  string
		target string
	}{
		{"biasa", "ackerman", "ackerman"},
		{"persen", "50%", `50\%`},
		{"underscore", "a_b", `a\_b`},
		{"backslash", `a\b`, `a\\b`},
		{"campur", `%a_b\c`, `\%a\_b\\c`},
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
