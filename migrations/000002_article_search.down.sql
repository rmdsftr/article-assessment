DROP INDEX IF EXISTS idx_articles_search;
ALTER TABLE articles DROP COLUMN IF EXISTS search_vector;