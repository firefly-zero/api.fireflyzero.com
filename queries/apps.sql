-- name: ListApps :many
SELECT * FROM apps
WHERE moderation = 'approved'
  AND visibility = 'public'
  AND author IN (
    SELECT id FROM publishers
    WHERE moderation = 'approved' AND visibility = 'public'
  );

-- name: ListPublisherApps :many
SELECT * FROM apps WHERE author = $1 OR coauthor = $1;

-- name: GetApp :one
SELECT * FROM apps WHERE id = $1;
