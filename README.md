# Kumparan Take Home Test: Article Service

API kecil untuk artikel berita, ditulis dengan Go (sebagian besar pakai standard library: `net/http` dan `database/sql`) dan PostgreSQL 17.

- **Live:** https://kumparan-test.nyainim.site
- **Health check:** https://kumparan-test.nyainim.site/healthz

Dependensi di luar standard library hanya `lib/pq` (driver Postgres), `golang-migrate`, `google/uuid`, dan `godotenv`. Tidak ada framework HTTP dan tidak ada ORM; semua query ditulis sebagai SQL biasa.

## Menjalankan

**Docker Compose**

```bash
cp .env.example .env      # isi DB_USER, DB_PASSWORD, DB_NAME, lalu tambahkan APP_HOST_PORT
docker compose up -d --build
curl localhost:$APP_HOST_PORT/healthz
```

Compose menjalankan `db` (Postgres 17), lalu `migrate` sekali, lalu `api`.

**Tanpa Docker**

```bash
cp .env.example .env
go run ./cmd/migrate up   # buat skema
go run ./cmd/seed up      # opsional: 5 author dan 16 artikel contoh
go run ./cmd/api          # default :8080
```

**Test**

```bash
go test ./...
```

## Endpoint

| Method | Path | Keterangan |
|---|---|---|
| POST | `/articles` | Membuat artikel. Body: `author_id`, `title`, `body` |
| GET | `/articles` | List artikel, terbaru dulu |
| GET | `/articles/{id}` | Detail artikel |
| PATCH | `/articles/{id}` | Mengubah `title` dan/atau `body` |
| POST | `/authors` | Membuat author. Body: `name` |
| GET | `/authors` | List author, filter `?nama=` |
| GET | `/healthz` | Health check |

Parameter `GET /articles`:

| Param | Keterangan |
|---|---|
| `q` | Keyword di judul dan isi, maksimal 100 karakter. Mendukung sintaks `websearch_to_tsquery` (frasa dalam tanda kutip, `or`, `-kata`) |
| `author` | Nama author, substring, tidak peka huruf besar/kecil |
| `author_id` | Satu author tertentu |
| `limit` | Default 20, maksimal 100 |
| `after` / `before` | Cursor dari `next_cursor` / `prev_cursor` response sebelumnya. Tidak boleh dipakai bersamaan |

Contoh:

```bash
curl 'https://kumparan-test.nyainim.site/articles?q=tembok&limit=5'
curl 'https://kumparan-test.nyainim.site/articles?author=levi%20ackerman'
```

Semua response memakai format yang sama:

```json
{
  "code": 200,
  "message": "Berhasil mengambil list artikel",
  "data": { "articles": [], "next_cursor": "...", "prev_cursor": "" }
}
```

Validasi: `title` wajib dan maksimal 200 karakter, `body` wajib dan maksimal 50.000 byte, nama author maksimal 100 karakter, request body maksimal 1 MB. Error dikembalikan dengan status 400, 404, atau 500.

## Keputusan Desain

| Constraint | Keputusan |
|---|---|
| Volume 50 juta baris, +200 ribu/hari | Pagination keyset (tanpa `OFFSET`, tanpa `COUNT(*)`) dan satu index per pola akses. Query berupa index scan berurutan yang berhenti di `LIMIT`, jadi biayanya tidak ikut naik saat tabel membesar. |
| Author skewed (satu akun ≈30%) | Index `(author_id, created_at DESC, id DESC)`. Filter nama memakai `CROSS JOIN LATERAL` dengan `LIMIT` per author, sehingga biayanya tidak bergantung pada jumlah artikel milik author tersebut. |
| Nama author tidak unik | **Keputusan:** `?author=` mencocokkan nama secara substring dan mengembalikan artikel dari **semua** author yang namanya cocok. Untuk memilih satu orang tertentu, pakai `?author_id=` (id bisa dicari lewat `GET /authors?nama=`). |
| Konten campur bahasa | Bahasa tidak dicatat, jadi setiap artikel di-stem dengan config `english` dan `indonesian` ke dalam satu kolom `tsvector`. Query dicocokkan ke kedua config. |
| Artikel bisa diedit | `PATCH`. Trigger database mengunci `created_at` dan memperbarui `updated_at`. `search_vector` adalah generated column, jadi index pencarian ikut berubah tanpa job reindex. Edit bersamaan: yang terakhir menulis yang menang. |
| Read-heavy dan bursty | Semua jalur baca dilayani index scan yang berhenti di `LIMIT`, dengan connection pool yang bisa dikonfigurasi. Belum ada cache (lihat Keterbatasan). |

### Skema

```sql
authors  (id TEXT PK, name TEXT NOT NULL)
articles (id TEXT PK, author_id TEXT FK -> authors, title TEXT, body TEXT,
          created_at TIMESTAMPTZ, updated_at TIMESTAMPTZ,
          search_vector TSVECTOR GENERATED ALWAYS AS (...) STORED)
```

| Index | Dipakai untuk |
|---|---|
| `idx_articles_created_at_id (created_at DESC, id DESC)` | List tanpa filter |
| `idx_articles_author_created (author_id, created_at DESC, id DESC)` | Filter author |
| `idx_articles_search` (GIN pada `search_vector`) | Pencarian keyword |
| `idx_authors_name_trgm` (GIN trigram pada `lower(name)`) | Pencocokan nama author secara substring |

Perbedaan dari skema soal:

- `id` tetap `TEXT`, tapi isinya UUIDv7 yang dibuat di Go. UUIDv7 urut berdasarkan waktu, jadi baris baru masuk di ujung kanan index primary key.
- `created_at` memakai `TIMESTAMPTZ`, karena Indonesia punya tiga zona waktu.
- `updated_at` dan `search_vector` ditambahkan untuk mendukung edit dan pencarian.

### Pencarian

```sql
search_vector = to_tsvector('english', title || ' ' || body)
             || to_tsvector('indonesian', title || ' ' || body)

WHERE search_vector @@ websearch_to_tsquery('indonesian', $1)
   OR search_vector @@ websearch_to_tsquery('english', $1)
```

### Filter Nama Author

Nama di-resolve ke semua `author_id` yang cocok. Untuk setiap author diambil maksimal `LIMIT` artikel terbaru lewat `LATERAL`, lalu hasilnya digabung dan diurutkan ulang. Karakter `%`, `_`, dan `\` dari input di-escape sebelum masuk ke `LIKE`.

Versi awal memakai `author_id IN (SELECT ...)` dan butuh 10,9 detik untuk nama "Kantor Berita Sindikasi" (2 author, 1,5 juta artikel), karena Postgres membaca semua artikel kedua author lalu mengurutkannya. Dengan `LATERAL`, waktunya turun ke 5,4 ms.

### Pagination

Keyset dengan kunci `(created_at, id)`; `id` jadi tiebreaker kalau ada dua artikel dengan `created_at` sama. Cursor adalah `base64url("<unix_micro>|<id>")` dan sebaiknya diperlakukan sebagai nilai opaque. Query mengambil `limit + 1` baris untuk mengetahui apakah masih ada halaman berikutnya, tanpa perlu `COUNT(*)`.

### Struktur Kode

```
cmd/         api, migrate, seed, bench
internal/
  articles/  model, errors, validator, handler, service, repository
  authors/   model, errors, validator, handler, service, repository
  config/ database/ httpx/ id/ pagination/ server/
migrations/  000001 - 000004
bench/       script dan output EXPLAIN
deploy/      config nginx dan contoh env production
```

Alur dependency satu arah: handler -> service -> repository, dan hanya repository yang menulis SQL. Fitur baru seperti comments atau categories cukup ditambahkan sebagai modul baru di `internal/` dengan index keyset yang bentuknya sama.

## Bukti Skala

**Data** (dibuat dengan `go run ./cmd/bench up 5000000`):

- 5.000.016 artikel dan 50.008 author.
- Akun sindikasi memiliki 1.500.000 artikel (30%), dan ada satu author lain dengan nama yang persis sama.
- Author long-tail masing-masing punya 70 artikel, dengan sekitar 33 author per nama.
- Bahasa dibagi tiga: judul Indonesia + body Inggris, judul dan body Inggris, judul dan body Indonesia (masing-masing sekitar 1,67 juta).

**Mesin:** _(isi: Intel Core i3, RAM 32 GB, 512 GB NVMe SSD, Windows 11)_

| # | Kasus | Plan | Waktu |
|---|---|---|---|
| 1 | Halaman pertama tanpa filter | Index Scan `created_at_id` | 1,36 ms |
| 2 | Halaman dalam (pakai cursor) | Index Scan `created_at_id` | 1,16 ms |
| 3 | `author_id` long-tail (70 artikel) | Index Scan `author_created`, tanpa Sort | 0,35 ms |
| 4 | `author_id` sindikasi (1,5 juta artikel) | Index Scan `author_created`, tanpa Sort | 0,12 ms |
| 5 | `?author=` nama sindikasi, versi `LATERAL` | 2x Index Scan + LIMIT | 5,4 ms |
| 5b | `?author=ackerman` (1.282 author cocok) | Seq Scan authors + 1.282 loop | 509 ms |
| 6 | Keyword umum "Paradis" (143.848 hasil) | Index Scan `created_at_id` + Filter | 24 ms |
| 7 | Keyword langka "Liberio" (92 hasil) | Bitmap Scan GIN + Sort | 4,5 ms |
| 8 | "Marley" + `author_id` sindikasi | Index Scan `author_created` + Filter | 8.589 ms |

Output mentah `EXPLAIN (ANALYZE, BUFFERS)` ada di [`bench/explain-output.txt`](bench/explain-output.txt) dan [`bench/query5-output.txt`](bench/query5-output.txt). Cara mengulang:

```bash
go run ./cmd/bench down
go run ./cmd/bench up 5000000
psql "<DSN>" -f bench/explain.sql > bench/explain-output.txt 2>&1
psql "<DSN>" -f bench/query5.sql  > bench/query5-output.txt 2>&1
```

## Keterbatasan

- **Keyword + author besar masih lambat** (kasus 8: 8,6 detik). Hasil "Marley" terkonsentrasi di artikel lama, sehingga planner menelusuri index author dari yang terbaru dan membuang sekitar 450 ribu baris sebelum menemukan 21 hasil.
- **Nama author yang terlalu umum** (misalnya "ackerman") mahal karena cocok dengan ribuan author.
- **Belum ada cache** untuk lonjakan baca.
- **`GET /authors` belum punya pagination.**
- **Belum ada integration test** ke Postgres sungguhan; test yang ada memakai fake repository dan pengecekan string SQL.
- **POST belum idempotent**, jadi retry dari client bisa membuat artikel ganda.

## Penggunaan AI

AI yang dipakai: **Claude**.

- **Review kode**, terutama saat menulis unit test.
- **Benchmarking**: membantu menyusun script benchmark (`cmd/bench`, `bench/*.sql`) dan membaca output `EXPLAIN (ANALYZE, BUFFERS)`.
- **Dokumentasi**: membantu menyusun README ini.
- **Perbaikan bug**: membantu memperbaiki bug ketika saya sudah tidak menemukan solusinya, baik dari sisi logic maupun syntax, serta menemukan bug saat review kode.

Keputusan desain dan kode diputuskan dan diverifikasi sendiri.

**Link sesi AI:** _https://claude.ai/share/bed7da1b-525e-4ac7-bc37-48c61c936ccb_. Link ini hanya mencakup sebagian penggunaan AI; sesi lain (diskusi config text search, benchmarking, review unit test) tidak dilampirkan.

### Satu Kesalahan AI

**Prompt (cuplikan, ditulis ulang dari sesi lain):** "konten artikel bisa bahasa Indonesia, Inggris, atau campur. config text search apa yang sebaiknya dipakai untuk search_vector?"

**Jawaban AI:** menyarankan `search_vector` digabung dari tiga config, `simple` + `english` + `indonesian`, supaya bentuk asli kata tetap ikut terindeks.

**Bukti bahwa saran itu tidak tepat:**

```sql
SELECT
  to_tsvector('english',    'Levi Ackerman') @@ websearch_to_tsquery('english',    'Ackerman') AS english,
  to_tsvector('indonesian', 'Levi Ackerman') @@ websearch_to_tsquery('indonesian', 'Ackerman') AS indonesian;
-- english: true, indonesian: true

SELECT
  to_tsvector('simple',     'Levi Ackerman berlari running') AS simple,
  to_tsvector('english',    'Levi Ackerman berlari running') AS english,
  to_tsvector('indonesian', 'Levi Ackerman berlari running') AS indonesian;
-- simple:     'ackerman':2 'berlari':3 'levi':1 'running':4
-- english:    'ackerman':2 'berlari':3 'levi':1 'run':4
-- indonesian: 'ackerm':2   'lari':3    'levi':1 'running':4
```

Query pencarian hanya memakai `websearch_to_tsquery('english', q)` dan `websearch_to_tsquery('indonesian', q)`. Setiap config menghasilkan lexeme yang sama untuk kata yang sama, baik di dokumen maupun di query, jadi bagian `english` dan `indonesian` dari `search_vector` sudah selalu memuat lexeme yang dicari. Lexeme dari `simple` tidak pernah dibutuhkan oleh query mana pun dan hanya menambah ukuran kolom serta index GIN.

**Yang dilakukan:** `simple` dihapus dari `search_vector`. Jejaknya ada di git history: migration `000002_article_search` (tiga config) lalu `000004_delete_simple` (english + indonesian).
