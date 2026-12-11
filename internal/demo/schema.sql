CREATE TABLE author (
    id   INTEGER NOT NULL PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    born DATE
);

CREATE TABLE book (
    id        INTEGER NOT NULL PRIMARY KEY,
    author_id INTEGER NOT NULL REFERENCES author (id),
    title     TEXT NOT NULL,
    isbn      TEXT,
    price     NUMERIC(8, 2) DEFAULT 9.99
);

CREATE TABLE review (
    id      INTEGER NOT NULL PRIMARY KEY,
    book_id INTEGER NOT NULL REFERENCES book (id),
    stars   INTEGER NOT NULL CHECK (stars BETWEEN 1 AND 5),
    body    TEXT
);

CREATE INDEX book_author ON book (author_id);

CREATE VIEW recent_book AS
    SELECT id, title FROM book ORDER BY id DESC LIMIT 10;
