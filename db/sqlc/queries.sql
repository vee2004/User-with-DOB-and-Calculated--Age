-- name: CreateUser :one
INSERT INTO users (name, dob) VALUES (?, ?);

-- name: GetUser :one
SELECT id, name, dob FROM users WHERE id = ?;

-- name: UpdateUser :one
UPDATE users SET name = ?, dob = ? WHERE id = ?;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = ?;

-- name: ListUsers :many
SELECT id, name, dob FROM users ORDER BY id;
