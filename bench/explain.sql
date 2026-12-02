-- Script EXPLAIN ANALYZE untuk laporan benchmark.
--
-- Jalanin SETELAH data digenerate:
--   go run ./cmd/bench down
--   go run ./cmd/bench up 5000000
--   psql "<DSN>" -f bench/explain.sql > bench/explain-output.txt 2>&1
--
-- Query di bawah sama persis dengan yang dihasilkan buildSelectArticles()
-- di internal/articles/repository.go: JOIN, ORDER BY, dan LIMIT 21 yang sama.

\timing on
\pset pager off

\set kolom 'articles.id, articles.author_id, author.name, articles.title, articles.body, articles.created_at, articles.updated_at'

\set id_sindikasi '0193dddd-0000-7000-8000-000000000001'
\set id_ekor '0193dddd-1000-7000-8000-000000000001'
\set id_cursor '0193cccc-0000-7000-8000-000002500000'
\set pola_nama '%Kantor Berita Sindikasi%'


\echo '################################################################'
\echo '## 0. BENTUK DATA'
\echo '################################################################'

\echo '--- 0a. jumlah baris ---'
SELECT count(*) AS artikel FROM articles;
SELECT count(*) AS author FROM authors;

\echo '--- 0b. skew author (syarat #2): sindikasi harus ~30% ---'
SELECT a.id, a.name, count(*) AS artikel,
       round(100.0 * count(*) / sum(count(*)) OVER (), 2) AS persen
FROM articles ar JOIN authors a ON a.id = ar.author_id
GROUP BY a.id, a.name ORDER BY artikel DESC LIMIT 5;

\echo '--- 0c. nama kembar (syarat #3): harus ada nama dengan 2 author ---'
SELECT name, count(*) AS jumlah_author
FROM authors GROUP BY name HAVING count(*) > 1
ORDER BY jumlah_author DESC, name LIMIT 5;

\echo '--- 0d. artikel campur bahasa (syarat #4): harus keluar 3 baris ---'
SELECT body LIKE '%Archive number%' AS body_inggris,
       title ~ '(laporkan|tutup|tambah|periksa|evaluasi|batasi|awasi|umumkan)' AS judul_indonesia,
       count(*)
FROM articles GROUP BY 1, 2 ORDER BY 1, 2;

\echo '--- 0e. jumlah hasil per kata kunci (konteks untuk query 6-8) ---'
SELECT k AS kata_kunci,
       (SELECT count(*) FROM articles
        WHERE search_vector @@ websearch_to_tsquery('indonesian', k)
           OR search_vector @@ websearch_to_tsquery('english', k)) AS hasil
FROM unnest(ARRAY['Liberio','Utgard','Shiganshina','Ragako','Marley','Paradis']) AS k;


\echo ''
\echo '################################################################'
\echo '## 1. HALAMAN PERTAMA, TANPA FILTER  (baseline)'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 2. HALAMAN DALAM, PAKAI CURSOR'
\echo '##    keyset: biayanya harus sama dengan query 1'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE (articles.created_at, articles.id) <
      ((SELECT created_at FROM articles WHERE id = :'id_cursor'), :'id_cursor')
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 3. FILTER author_id = AUTHOR EKOR PANJANG  (~70 artikel)'
\echo '##    harapan: Index Scan idx_articles_author_created, TANPA Sort'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE articles.author_id = :'id_ekor'
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 4. FILTER author_id = AKUN SINDIKASI  (~30% tabel)'
\echo '##    SYARAT #2 -- bandingkan rencananya dengan query 3.'
\echo '##    Kalau beda, itu plan flipping karena skew: itu temuan.'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE articles.author_id = :'id_sindikasi'
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 5. FILTER ?author= NAMA KEMBAR  (1 nama -> 2 author_id)'
\echo '##    SYARAT #3 -- bandingkan dengan query 4.'
\echo '##    Selisihnya = harga "filter by nama" vs "filter by id".'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE articles.author_id IN (
          SELECT id FROM authors
          WHERE lower(name) LIKE lower(:'pola_nama') ESCAPE '\')
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 6. SEARCH KATA UMUM  (Paradis)'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE (articles.search_vector @@ websearch_to_tsquery('indonesian', 'Paradis')
    OR articles.search_vector @@ websearch_to_tsquery('english', 'Paradis'))
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 7. SEARCH KATA LANGKA  (Liberio)  <-- kasus lambat'
\echo '##    Cari: "Filter:" dan "Rows Removed by Filter" yang besar,'
\echo '##    lalu bandingkan rows= (tebakan) vs actual rows= (kenyataan).'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE (articles.search_vector @@ websearch_to_tsquery('indonesian', 'Liberio')
    OR articles.search_vector @@ websearch_to_tsquery('english', 'Liberio'))
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 8. SEARCH + FILTER AUTHOR  (gabungan)'
\echo '################################################################'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE (articles.search_vector @@ websearch_to_tsquery('indonesian', 'Marley')
    OR articles.search_vector @@ websearch_to_tsquery('english', 'Marley'))
  AND articles.author_id = :'id_sindikasi'
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## 9. PERCOBAAN STATISTIK'
\echo '##    Hipotesis: query 7 lambat karena planner salah estimasi'
\echo '##    selektivitas tsvector untuk lexeme di luar most_common_elems.'
\echo '################################################################'

\echo '--- 9a. statistics target sekarang (0 atau -1 = pakai default 100) ---'
SELECT attname, attstattarget
FROM pg_attribute
WHERE attrelid = 'articles'::regclass AND attname IN ('search_vector', 'author_id');

\echo '--- 9b. author_id: sindikasi harus muncul dengan frekuensi ~0.3 ---'
\echo '    Kalau tidak muncul, estimasi planner untuk syarat #2 ngaco.'
SELECT most_common_vals, most_common_freqs
FROM pg_stats WHERE tablename = 'articles' AND attname = 'author_id';

\echo '--- 9c. search_vector: berapa lexeme yang punya statistik asli ---'
SELECT array_length(most_common_elems, 1) AS lexeme_tercatat
FROM pg_stats WHERE tablename = 'articles' AND attname = 'search_vector';

\echo '--- 9d. apakah liberio termasuk yang tercatat? ---'
SELECT 'liberio' = ANY(most_common_elems::text[]) AS liberio_tercatat
FROM pg_stats WHERE tablename = 'articles' AND attname = 'search_vector';

\echo ''
\echo '--- 9e. NAIKKAN statistics target lalu ANALYZE ---'
ALTER TABLE articles ALTER COLUMN search_vector SET STATISTICS 10000;
ANALYZE articles;

\echo '--- 9f. lexeme tercatat SESUDAH ---'
SELECT array_length(most_common_elems, 1) AS lexeme_tercatat
FROM pg_stats WHERE tablename = 'articles' AND attname = 'search_vector';

\echo '--- 9g. liberio tercatat SESUDAH? ---'
SELECT 'liberio' = ANY(most_common_elems::text[]) AS liberio_tercatat
FROM pg_stats WHERE tablename = 'articles' AND attname = 'search_vector';

\echo ''
\echo '--- 9h. QUERY 7 DIULANG, sesudah statistik dinaikkan ---'
\echo '    Bandingkan dengan query 7: Execution Time, rows= vs actual rows=,'
\echo '    dan apakah "Filter:" berubah jadi "Index Cond:".'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE (articles.search_vector @@ websearch_to_tsquery('indonesian', 'Liberio')
    OR articles.search_vector @@ websearch_to_tsquery('english', 'Liberio'))
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;

\echo ''
\echo '--- 9i. QUERY 6 DIULANG, pastikan kata umum tidak jadi lebih buruk ---'
EXPLAIN (ANALYZE, BUFFERS)
SELECT :kolom
FROM articles
JOIN authors AS author ON author.id = articles.author_id
WHERE (articles.search_vector @@ websearch_to_tsquery('indonesian', 'Paradis')
    OR articles.search_vector @@ websearch_to_tsquery('english', 'Paradis'))
ORDER BY articles.created_at DESC, articles.id DESC
LIMIT 21;


\echo ''
\echo '################################################################'
\echo '## SELESAI -- output ada di bench/explain-output.txt'
\echo '################################################################'
