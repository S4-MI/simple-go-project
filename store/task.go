package store

import (
	"database/sql"
	"todo-api/model"

	_ "modernc.org/sqlite"
)

type TaskStore struct {
	db *sql.DB
}

func NewTaskStore(db *sql.DB) *TaskStore {
	return &TaskStore{db: db}
}

func InitDb(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)

	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS tasks (
			id 			INTEGER PRIMARY KEY AUTOINCREMENT,
			title		TEXT NOT NULL,
			done       	BOOLEAN NOT NULL DEFAULT 0,
			created_at	DATETIME DEFAULT CURRENT_TIMESTAMP
		)
	`)

	return db, err
}

func (s *TaskStore) List() ([]model.Task, error) {
	rows, err := s.db.Query("SELECT id, title, done, created_at FROM tasks ORDER BY id DESC")

	if err != nil {
		return []model.Task{}, err
	}

	defer rows.Close()

	tasks := []model.Task{}

	for rows.Next() {
		var t model.Task
		rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
		tasks = append(tasks, t)
	}

	return tasks, nil
}

func (s *TaskStore) Get(id int64) (model.Task, error) {

	var t model.Task

	err := s.db.QueryRow("SELECT id, title, done, created_at FROM tasks WHERE id = ?", id).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)

	return t, err
}

func (s *TaskStore) Create(title string) (model.Task, error) {
	res, err := s.db.Exec("INSERT INTO tasks (title) VALUES (?)", title)

	if err != nil {
		return model.Task{}, err
	}

	id, _ := res.LastInsertId()
	return s.Get(id)
}

func (s *TaskStore) Update(id int64, title string, done bool) (model.Task, error) {
	_, err := s.db.Exec("UPDATE tasks SET title = ?, done = ? WHERE id = ?", title, done, id)

	if err != nil {
		return model.Task{}, err
	}

	return s.Get(id)
}

func (s *TaskStore) Delete(id int64) error {
	_, err := s.db.Exec("DELETE FROM tasks WHERE id = ?", id)

	return err
}
