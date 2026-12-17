-- Run through the HotGo addon upgrade, not as a standalone script.
-- The upgrade checks the table shape before choosing a stage. Stop old workers first.
ALTER TABLE hg_websearch_document_image
  ADD COLUMN description TEXT NULL,
  ADD COLUMN alt_text VARCHAR(1000) NOT NULL DEFAULT '',
  ADD COLUMN title VARCHAR(500) NOT NULL DEFAULT '',
  ADD COLUMN width INT UNSIGNED NOT NULL DEFAULT 0,
  ADD COLUMN height INT UNSIGNED NOT NULL DEFAULT 0,
  ADD COLUMN source VARCHAR(16) CHARACTER SET ascii COLLATE ascii_bin NOT NULL DEFAULT 'legacy',
  ADD COLUMN sort INT UNSIGNED NOT NULL DEFAULT 0,
  ADD COLUMN image_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NULL;

UPDATE hg_websearch_document_image
SET description = '', image_hash = LOWER(SHA2(CAST(image_url AS BINARY), 256))
WHERE description IS NULL AND image_hash IS NULL;

SELECT EXISTS (
  SELECT 1 FROM hg_websearch_document_image
  WHERE sort <> 0 OR CAST(source AS BINARY) <> 'legacy' OR width <> 0 OR height <> 0
    OR description IS NULL OR OCTET_LENGTH(description) <> 0
    OR OCTET_LENGTH(alt_text) <> 0 OR OCTET_LENGTH(title) <> 0
    OR image_hash IS NULL OR CAST(image_hash AS BINARY) <> LOWER(SHA2(CAST(image_url AS BINARY), 256))
);

ALTER TABLE hg_websearch_document_image
  MODIFY COLUMN description TEXT NOT NULL,
  MODIFY COLUMN image_hash CHAR(64) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  DROP PRIMARY KEY,
  ADD PRIMARY KEY (document_id, sort),
  ADD UNIQUE KEY uk_document_image_hash (document_id, image_hash);
