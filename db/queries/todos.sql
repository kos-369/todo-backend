-- name: ListTodos :many
SELECT id, title, description, completed, due_date, created_at, updated_at
FROM todos
ORDER BY created_at DESC, id DESC;

-- name: GetTodo :one
SELECT id, title, description, completed, due_date, created_at, updated_at
FROM todos
WHERE id = ?;

-- name: CreateTodo :execresult
INSERT INTO todos (title, description, due_date)
VALUES (?, ?, ?);

-- name: UpdateTodo :exec
UPDATE todos
SET title = ?, description = ?, completed = ?, due_date = ?
WHERE id = ?;
