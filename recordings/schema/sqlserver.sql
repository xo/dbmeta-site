CREATE SCHEMA shop;
GO
CREATE TABLE shop.author (
    id   int NOT NULL PRIMARY KEY,
    name nvarchar(200) NOT NULL UNIQUE,
    born date
);
GO
CREATE TABLE shop.book (
    id        int NOT NULL PRIMARY KEY,
    author_id int NOT NULL REFERENCES shop.author (id),
    title     nvarchar(200) NOT NULL,
    isbn      nvarchar(20),
    price     decimal(8, 2) DEFAULT 9.99 CHECK (price >= 0)
);
GO
EXEC sys.sp_addextendedproperty @name = N'MS_Description', @value = N'Books for sale',
    @level0type = N'SCHEMA', @level0name = N'shop', @level1type = N'TABLE', @level1name = N'book';
GO
CREATE INDEX book_author ON shop.book (author_id);
GO
CREATE VIEW shop.recent_book AS
    SELECT TOP 10 id, title FROM shop.book ORDER BY id DESC;
