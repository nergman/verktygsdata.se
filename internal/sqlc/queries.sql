-- name: UsersAutoMigrate :exec
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT UNIQUE NOT NULL,
  role TEXT,
  password_hash TEXT UNIQUE NOT NULL,
  remember_hash TEXT UNIQUE NOT NULL
);

-- name: UsersGet :many
SELECT * FROM users;

-- name: UsersDrop :exec
DROP TABLE IF EXISTS users;

-- name: UserByRemember :one
SELECT * FROM users WHERE remember_hash = ?;

-- name: UserByPasswordHash :one
SELECT * FROM users WHERE password_hash = ?;

-- name: UserByID :one
SELECT * FROM users WHERE id = ?;

-- name: UserByName :one
SELECT * FROM users WHERE name = ?;

-- name: UserDelete :exec
DELETE FROM users WHERE id = ?;

-- name: UserUpdate :exec
UPDATE users
SET name = COALESCE(?, name),
    role = COALESCE(?, role),
    password_hash = COALESCE(?, password_hash),
    remember_hash = COALESCE(?, remember_hash)
WHERE id = ?;

-- name: UserCreate :exec
INSERT INTO users (name, role, password_hash, remember_hash)
VALUES (?, ?, ?, ?)
