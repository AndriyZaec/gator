-- name: CreateFeedFollow :one
WITH inserted_feed_follow as (
  INSERT INTO feed_follows (
    user_id,
    feed_id
  ) VALUES ( $1, $2)
  RETURNING *
) SELECT inserted_feed_follow.*,
          feeds.name AS feed_name,
          users.name AS user_name
    FROM inserted_feed_follow
    INNER JOIN feeds ON inserted_feed_follow.feed_id = feeds.id
    INNER JOIN users ON inserted_feed_follow.user_id = users.id;

-- name: GetFeedFollowsForUser :many
WITH selected_user as (
  SELECT * FROM users WHERE users.name = $1
) SELECT feed_follows.*, feeds.name as feed_name, selected_user.name as user_name 
  FROM feed_follows
  INNER JOIN feeds ON feed_follows.feed_id = feeds.id
  INNER JOIN selected_user ON feed_follows.user_id = selected_user.id;

  -- name: DeleteFeedFollow :exec
  DELETE FROM feed_follows
    WHERE user_id = $1::uuid AND feed_id = $2::uuid;
