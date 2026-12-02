ALTER TABLE articles
    ADD COLUMN search_vector tsvector GENERATED ALWAYS AS (
        to_tsvector('simple'::regconfig,     title || ' ' || body) ||
        to_tsvector('english'::regconfig,    title || ' ' || body) ||
        to_tsvector('indonesian'::regconfig, title || ' ' || body)
    ) STORED;

CREATE INDEX idx_articles_search
    ON articles USING GIN (search_vector);