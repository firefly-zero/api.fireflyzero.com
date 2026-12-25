-- name: ListApps :many
SELECT * FROM apps;

-- name: ListPublisherApps :many
SELECT * FROM apps WHERE author = $1;

-- name: GetApp :one
SELECT * FROM apps WHERE id = $1;
