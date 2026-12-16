package repo

import (
	"database/sql"
	"errors"
	"fmt"

	"godo/internal/model"

	_ "github.com/mattn/go-sqlite3"
)

type SqliteRepo struct {
	db *sql.DB
}

func (s SqliteRepo) Close() error {
	return s.db.Close()
}

func (s SqliteRepo) GetAll() ([]model.Task, error) {
	rows, err := s.db.Query(selectStatement)
	if err != nil {
		return nil, err
	}

	var ret []model.Task
	for rows.Next() {
		var task model.Task
		if err := rows.Scan(&task.Id, &task.Name, &task.Description, &task.Completed); err != nil {
			if err2 := rows.Close(); err2 != nil {
				return ret, errors.Join(
					fmt.Errorf("failed to close db rows while encountering an error"),
					err,
					err2,
				)
			}
			return ret, err
		}
		ret = append(ret, task)
	}

	if err := rows.Close(); err != nil {
		return ret, err
	}

	return ret, nil
}

func (s SqliteRepo) Reset(u uint) error {
	if _, err := s.db.Exec(resetStatement, u); err != nil {
		return err
	}
	return nil
}

func (s SqliteRepo) Complete(u uint) error {
	if _, err := s.db.Exec(completeStatement, u); err != nil {
		return err
	}
	return nil
}

func (s SqliteRepo) Remove(u uint) error {
	if _, err := s.db.Exec(removeStatement, u); err != nil {
		return err
	}
	return nil
}

func (s SqliteRepo) Add(task model.NewTask) error {
	if _, err := s.db.Exec(insertStatement, task.Name, task.Description); err != nil {
		return err
	}
	return nil
}

func NewSqliteRepo(path string) (Repository, error) {
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, err
	}
	return SqliteRepo{db: db}, nil
}
