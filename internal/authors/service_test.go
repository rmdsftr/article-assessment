package authors

import (
	"context"
	"errors"
	"strings"
	"testing"
)

var errDummy = errors.New("db mati")

type fakeRepo struct {
	nama string
	list []Author
	err  error
}

func (f *fakeRepo) InsertAuthor(_ context.Context, name string) (Author, error) {
	f.nama = name
	if f.err != nil {
		return Author{}, f.err
	}
	return Author{ID: "xxxxx", Name: name}, nil
}

func (f *fakeRepo) SelectAuthors(_ context.Context) ([]Author, error) {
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
			res, err := NewService(&fakeRepo{list: c.isi, err: c.repoErr}).FetchAuthors(context.Background())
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
