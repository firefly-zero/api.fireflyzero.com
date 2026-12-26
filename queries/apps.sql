-- name: ListApps :many
SELECT * FROM apps
WHERE moderation = 'approved'
  AND visibility = 'public'
  AND publisher IN (
    SELECT id FROM publishers
    WHERE moderation = 'approved' AND visibility = 'public'
  );

-- name: ListPublisherApps :many
SELECT * FROM apps WHERE publisher = $1 OR copublisher = $1;

-- name: GetApp :one
SELECT * FROM apps WHERE id = $1;

-- name: AddApp :one
INSERT INTO apps
("id", "name", "publisher", "short", "details", "players", "visibility", "copublisher", "download", "icon", "links")
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING *;

-- name: SetAppModeration :one
UPDATE apps SET moderation = $1 WHERE id = $2 RETURNING *;

-- name: UpdateApp :one
UPDATE "apps"
SET
  "name"        = @name,
  "short"       = @short,
  "details"     = @details,
  "players"     = @players,
  "visibility"  = @visibility,
  "download"    = @download,
  "icon"        = @icon,
  "links"       = @links
WHERE "id" = @id
RETURNING *;
