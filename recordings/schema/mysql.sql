CREATE DATABASE shop;

CREATE TABLE shop.author (
    id   int NOT NULL PRIMARY KEY,
    name varchar(200) NOT NULL UNIQUE,
    born date
);

CREATE TABLE shop.book (
    id        int NOT NULL PRIMARY KEY,
    author_id int NOT NULL,
    title     varchar(200) NOT NULL,
    isbn      varchar(20),
    price     decimal(8, 2) DEFAULT 9.99 CHECK (price >= 0),
    CONSTRAINT book_author_fk FOREIGN KEY (author_id) REFERENCES shop.author (id)
) COMMENT = 'Books for sale';

CREATE INDEX book_author ON shop.book (author_id);

CREATE VIEW shop.recent_book AS
    SELECT id, title FROM shop.book ORDER BY id DESC LIMIT 10;
