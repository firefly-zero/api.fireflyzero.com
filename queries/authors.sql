-- name: ListAuthors :many
SELECT * FROM authors
WHERE moderation = 'approved' AND visibility = 'public';

-- name: GetAuthor :one
SELECT * FROM authors WHERE id = $1;

-- name: GetAuthorByEmail :one
SELECT * FROM authors WHERE email = $1;

-- name: AddAuthor :one
INSERT INTO authors
("id", "email", "name", "links", "short", "details", "pronouns")
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: SetAuthorModeration :one
UPDATE authors SET moderation = $1 WHERE id = $2 RETURNING *;

-- name: UpdateAuthor :one
UPDATE "authors"
SET
  "name"        = @name,
  "short"       = @short,
  "details"     = @details,
  "pronouns"    = @pronouns,
  "visibility"  = @visibility,
  "links"       = @links
WHERE "id" = @id
RETURNING *;
