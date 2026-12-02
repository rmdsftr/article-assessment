package articles

import (
	"strings"
	"testing"
	"time"

	"kumparan/internal/pagination"
)

func urutanKlausa(t *testing.T, query string, klausa ...string) {
	t.Helper()
	sebelum := -1
	for _, k := range klausa {
		i := strings.Index(query, k)
		if i < 0 {
			t.Errorf("klausa %q tidak ada di query:\n%s", k, query)
			return
		}
		if i < sebelum {
			t.Errorf("klausa %q muncul terlalu awal di query:\n%s", k, query)
			return
		}
		sebelum = i
	}
}

func TestBuildSelectArticles(t *testing.T) {
	cur := &pagination.Cursor{
		CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		ID:        "X",
	}

	cases := []struct {
		test          string
		filter        ArticleFilter
		adaWhere      bool
		urutan        string
		jumlahArgs    int
		limitPH       string
		adaAuthorCond bool
		adaNamaCond   bool
		adaLateral    bool
	}{
		{"tanpa-filter", ArticleFilter{Limit: 5}, false, "ORDER BY articles.created_at DESC, articles.id DESC", 1, "LIMIT $1", false, false, false},
		{"search-saja", ArticleFilter{Limit: 5, Search: "titan"}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 2, "LIMIT $2", false, false, false},
		{"after-saja", ArticleFilter{Limit: 5, After: cur}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 3, "LIMIT $3", false, false, false},
		{"before-saja", ArticleFilter{Limit: 5, Before: cur}, true, "ORDER BY articles.created_at ASC, articles.id ASC", 3, "LIMIT $3", false, false, false},
		{"search-plus-after", ArticleFilter{Limit: 5, Search: "titan", After: cur}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 4, "LIMIT $4", false, false, false},
		{"search-plus-before", ArticleFilter{Limit: 5, Search: "titan", Before: cur}, true, "ORDER BY articles.created_at ASC, articles.id ASC", 4, "LIMIT $4", false, false, false},
		{"author-saja", ArticleFilter{Limit: 5, AuthorID: "A1"}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 2, "LIMIT $2", true, false, false},
		{"author-plus-search", ArticleFilter{Limit: 5, Search: "titan", AuthorID: "A1"}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 3, "LIMIT $3", true, false, false},
		{"author-plus-after", ArticleFilter{Limit: 5, AuthorID: "A1", After: cur}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 4, "LIMIT $4", true, false, false},
		{"author-nama-saja", ArticleFilter{Limit: 5, AuthorName: "Kantor"}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 2, "LIMIT $2", false, true, true},
		{"nama-plus-search", ArticleFilter{Limit: 5, Search: "titan", AuthorName: "Kantor"}, true, "ORDER BY articles.created_at DESC, articles.id DESC", 3, "LIMIT $3", false, true, true},
		{"nama-plus-before", ArticleFilter{Limit: 5, AuthorName: "Kantor", Before: cur}, true, "ORDER BY articles.created_at ASC, articles.id ASC", 4, "LIMIT $4", false, true, true},
	}

	for _, c := range cases {
		t.Run(c.test, func(t *testing.T) {
			query, args := buildSelectArticles(c.filter)

			if ada := strings.Contains(query, "WHERE"); ada != c.adaWhere {
				t.Errorf("ada WHERE = %v, seharusnya %v, query:\n%s", ada, c.adaWhere, query)
			}
			if !strings.Contains(query, c.urutan) {
				t.Errorf("urutan %q tidak ada di query:\n%s", c.urutan, query)
			}
			if !strings.Contains(query, c.limitPH) {
				t.Errorf("%q tidak ada di query:\n%s", c.limitPH, query)
			}
			if len(args) != c.jumlahArgs {
				t.Fatalf("jumlah args %v, seharusnya %v: %#v", len(args), c.jumlahArgs, args)
			}
			if args[len(args)-1] != c.filter.Limit {
				t.Errorf("args terakhir %v, seharusnya limit %v", args[len(args)-1], c.filter.Limit)
			}
			if c.filter.Search != "" && args[0] != c.filter.Search {
				t.Errorf("args[0] %v, seharusnya keyword %q", args[0], c.filter.Search)
			}
			if ada := strings.Contains(query, "articles.author_id = $"); ada != c.adaAuthorCond {
				t.Errorf("ada kondisi author_id = %v, seharusnya %v, query:\n%s", ada, c.adaAuthorCond, query)
			}
			if ada := strings.Contains(query, "lower(author.name) LIKE lower($"); ada != c.adaNamaCond {
				t.Errorf("ada kondisi nama author = %v, seharusnya %v, query:\n%s", ada, c.adaNamaCond, query)
			}
			if ada := strings.Contains(query, "CROSS JOIN LATERAL"); ada != c.adaLateral {
				t.Errorf("pakai LATERAL = %v, seharusnya %v, query:\n%s", ada, c.adaLateral, query)
			}

			if c.adaLateral {
				tutup := strings.Index(query, ") AS a")
				if tutup < 0 {
					t.Fatalf("blok lateral tidak ditutup, query:\n%s", query)
				}
				if c.filter.Search != "" {
					if i := strings.Index(query, "search_vector @@"); i < 0 || i > tutup {
						t.Errorf("kondisi search harus di DALAM lateral, query:\n%s", query)
					}
				}
				if c.filter.After != nil || c.filter.Before != nil {
					if i := strings.Index(query, "(articles.created_at, articles.id)"); i < 0 || i > tutup {
						t.Errorf("kondisi cursor harus di DALAM lateral, query:\n%s", query)
					}
				}
			}

			var klausa []string
			if c.adaLateral {
				klausa = []string{"SELECT", "FROM authors", "CROSS JOIN LATERAL", "FROM articles", "WHERE", "ORDER BY", "LIMIT"}
			} else {
				klausa = []string{"SELECT", "FROM articles", "JOIN authors"}
				if c.adaWhere {
					klausa = append(klausa, "WHERE")
				}
				klausa = append(klausa, "ORDER BY", "LIMIT")
			}
			urutanKlausa(t, query, klausa...)
		})
	}
}
