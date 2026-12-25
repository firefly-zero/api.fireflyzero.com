-- name: ListCategories :many
SELECT * FROM categories;

-- name: CountAppsPerCategory :many
SELECT category, COUNT(*) as count
FROM app_categories
WHERE app IN (
    SELECT id FROM apps
    WHERE visibility = 'public' AND moderation = 'approved'
)
GROUP BY category;
