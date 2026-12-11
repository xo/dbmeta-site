CREATE SCHEMA shop;

CREATE TABLE shop.author (
    id   integer NOT NULL PRIMARY KEY,
    name text NOT NULL UNIQUE,
    born date
);

CREATE TABLE shop.book (
    id        integer NOT NULL PRIMARY KEY,
    author_id integer NOT NULL REFERENCES shop.author (id),
    title     text NOT NULL,
    isbn      text,
    price     numeric(8, 2) DEFAULT 9.99 CHECK (price >= 0)
);

COMMENT ON TABLE shop.book IS 'Books for sale';

CREATE INDEX book_author ON shop.book (author_id);

CREATE VIEW shop.recent_book AS
    SELECT id, title FROM shop.book ORDER BY id DESC LIMIT 10;
