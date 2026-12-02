-- Query 5 versi LATERAL. Bandingkan Execution Time dengan 10932 ms.
--
--   psql -h localhost -p 5432 -U postgres -d kumparan -f bench/query5.sql

\timing on
\pset pager off

\echo '=== A. nama kembar: Kantor Berita Sindikasi (2 author, 1,5 juta artikel) ==='
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, author.name, a.title, a.body, a.created_at, a.updated_at
FROM authors AS author
CROSS JOIN LATERAL (
    SELECT articles.id, articles.author_id, articles.title, articles.body,
           articles.created_at, articles.updated_at
    FROM articles
    WHERE articles.author_id = author.id
    ORDER BY articles.created_at DESC, articles.id DESC
    LIMIT 21
) AS a
WHERE lower(author.name) LIKE lower('%Kantor Berita Sindikasi%') ESCAPE '\'
ORDER BY a.created_at DESC, a.id DESC
LIMIT 21;

\echo ''
\echo '=== B. kasus terberat: ackerman (ribuan author) ==='
EXPLAIN (ANALYZE, BUFFERS)
SELECT a.id, a.author_id, author.name, a.title, a.body, a.created_at, a.updated_at
FROM authors AS author
CROSS JOIN LATERAL (
    SELECT articles.id, articles.author_id, articles.title, articles.body,
           articles.created_at, articles.updated_at
    FROM articles
    WHERE articles.author_id = author.id
    ORDER BY articles.created_at DESC, articles.id DESC
    LIMIT 21
) AS a
WHERE lower(author.name) LIKE lower('%ackerman%') ESCAPE '\'
ORDER BY a.created_at DESC, a.id DESC
LIMIT 21;
