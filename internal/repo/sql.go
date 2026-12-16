package repo

const (
	selectStatement   = `SELECT id, name, description, completed FROM tasks ORDER BY id`
	insertStatement   = `INSERT INTO tasks (name, description) VALUES (?, ?)`
	resetStatement    = `UPDATE tasks SET completed = 0 WHERE id = ?`
	completeStatement = `UPDATE tasks SET completed = 1 WHERE id = ?`
	removeStatement   = `DELETE FROM tasks WHERE id = ?`
)
