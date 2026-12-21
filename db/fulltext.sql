CREATE INDEX IF NOT EXISTS ix_document_search_content_fts
    ON document_search_content USING GIN (to_tsvector('simple', extracted_text));
