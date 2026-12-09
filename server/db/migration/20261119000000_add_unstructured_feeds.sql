-- +goose Up
-- Whether the feed is an unstructured feed: a web page whose posts are
-- extracted with post selectors, instead of a feed document.
ALTER TABLE feeds ADD COLUMN unstructured boolean NOT NULL DEFAULT false;
-- The extraction rules of an unstructured feed, as a JSON object of
-- feed.ExtractionRules.
ALTER TABLE feeds ADD COLUMN extraction_rules json;

-- +goose Down
ALTER TABLE feeds DROP COLUMN extraction_rules;
ALTER TABLE feeds DROP COLUMN unstructured;
