-- name: CreatePost :exec 
INSERT INTO posts(id,created_at,updated_at,published_at,title,description,url,feed_id)
VALUES(gen_random_uuid(),Now(),Now(),$1,$2,$3,$4,$5)
ON CONFLICT (url) DO NOTHING;

-- name: GetPosts :many
SELECT posts.* 
FROM posts
INNER JOIN feed_follows ON posts.feed_id = feed_follows.feed_id
WHERE feed_follows.user_id = $1
ORDER BY posts.published_at DESC NULLS LAST
LIMIT $2;