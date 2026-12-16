package repo

import (
	"context"

	"godo/internal/model"

	"github.com/jackc/pgx/v5"
)

type PgRepo struct {
	ctx context.Context
	db  *pgx.Conn
}

func (p PgRepo) Close() error {
	return p.db.Close(p.ctx)
}

func (p PgRepo) GetAll() ([]model.Task, error) {
	rows, err := p.db.Query(p.ctx, selectStatement)
	if err != nil {
		return nil, err
	}

	var ret []model.Task
	for rows.Next() {
		var task model.Task
		if err := rows.Scan(&task.Id, &task.Name, &task.Description, &task.Completed); err != nil {
			rows.Close()
			return ret, err
		}

		ret = append(ret, task)
	}

	rows.Close()
	return ret, nil
}

func (p PgRepo) Reset(u uint) error {
	if _, err := p.db.Exec(p.ctx, resetStatement, u); err != nil {
		return err
	}
	return nil
}

func (p PgRepo) Complete(u uint) error {
	if _, err := p.db.Exec(p.ctx, completeStatement, u); err != nil {
		return err
	}
	return nil
}

func (p PgRepo) Remove(u uint) error {
	if _, err := p.db.Exec(p.ctx, removeStatement, u); err != nil {
		return err
	}
	return nil
}

func (p PgRepo) Add(task model.NewTask) error {
	if _, err := p.db.Exec(p.ctx, insertStatement, task.Name, task.Description); err != nil {
		return err
	}
	return nil
}

func NewPgRepo(connString string) (Repository, error) {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		return nil, err
	}

	return PgRepo{
		ctx: ctx,
		db:  conn,
	}, nil
}
