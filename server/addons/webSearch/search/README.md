# OpenSearch index adapter

This package owns the OpenSearch HTTP adapter and query schema for the webSearch addon. It does not crawl pages or access the HotGo database.

## Configuration

Set these variables in the server process environment:

- `WEBSEARCH_OPENSEARCH_URL`: OpenSearch HTTP(S) base URL, without credentials, query string, or fragment.
- `WEBSEARCH_OPENSEARCH_USERNAME` and `WEBSEARCH_OPENSEARCH_PASSWORD`: optional Basic Auth credentials; configure both or neither.
- `WEBSEARCH_INDEX`: stable lowercase alias name. Defaults to `websearch-documents`.

The adapter creates the initial physical index as `<alias>-v1` and atomically attaches the alias when that index is first created. It validates an existing alias and will not automatically attach an existing unaliased physical index. The index includes a built-in CJK bigram analyzer and explicit keyword mappings for IDs and exact-match fields. Search requests are always constrained to the enabled site IDs supplied by the server. An empty enabled-site list returns an empty response without contacting OpenSearch.

## Rebuild and alias switch

Do not delete or recreate the active physical index in place. To rebuild:

1. Take and verify a snapshot of the current physical index.
2. Create a new physical index with the same mappings and analyzer settings, using the next version suffix (for example, `<alias>-v2`).
3. Re-index and validate representative documents and queries in the new index.
4. Atomically submit one `POST /_aliases` request containing both `remove` for the old index and `add` for the new index, with `is_write_index: true` on the new binding.
5. Verify the alias points only to the new index and run application searches.
6. Keep the old index and snapshot until rollback is no longer needed.

`Ensure` validates an existing alias but never moves it. After an alias switch, changing `WEBSEARCH_INDEX` to a new version is unnecessary; the alias name remains stable. If the alias is missing while an older physical index already exists, review and restore the alias explicitly rather than allowing the application to guess which version is active.

## Backup and restore

Back up the physical index and alias state together. For restore, restore the physical index under its intended versioned name, verify the mapping, document count, and representative query results, then atomically attach the stable alias. Do not point the alias to an index with an incompatible mapping. Keep the previous physical index available until the restored alias is verified.

Bulk requests are capped at 500 documents per call, require an existing alias, and validate every per-document response. Search pages are limited to 100, with up to 20 results per page.
