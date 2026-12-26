-- name: ListPublishers :many
SELECT * FROM publishers
WHERE moderation = 'approved' AND visibility = 'public';

-- name: GetPublisher :one
SELECT * FROM publishers WHERE id = $1;

-- name: GetPublisherByEmail :one
SELECT * FROM publishers WHERE email = $1;

-- name: AddPublisher :one
INSERT INTO publishers
("id", "email", "name", "links", "short", "details", "pronouns")
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: SetPublisherModeration :one
UPDATE publishers SET moderation = $1 WHERE id = $2 RETURNING *;
