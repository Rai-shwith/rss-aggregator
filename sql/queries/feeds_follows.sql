-- name: CreateFeedFollow :one
INSERT INTO feed_follows (id, created_at,updated_at,user_id,feed_id)
VALUES ($1,$2,$3,$4,$5)
RETURNING *;

-- name: GetFeedFollows :many
SELECT fs.* FROM 
feed_follows ff
RIGHT JOIN feeds fs
ON ff.feed_id = fs.id
WHERE ff.user_id = $1;