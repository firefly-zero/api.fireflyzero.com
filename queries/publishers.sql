-- name: ListPublishers :many
SELECT * FROM publishers;

-- name: GetPublisher :one
SELECT * FROM publishers WHERE id = $1;

-- name: GetPublisherByEmail :one
SELECT * FROM publishers WHERE email = $1;

-- name: AddPublisher :one
INSERT INTO publishers
("id", "email", "name", "links", "short", "about", "pronouns")
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;
