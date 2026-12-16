package repo

import (
	"io"
	"net/url"

	"godo/internal/config"
	"godo/internal/model"
)

type Repository interface {
	io.Closer

	GetAll() ([]model.Task, error)
	Reset(uint) error
	Complete(uint) error
	Remove(uint) error
	Add(model.NewTask) error
}

func FromConfig(c config.Config) (Repository, error) {
	parsedURL, err := url.Parse(c.Storage)
	if err != nil {
		return nil, err
	}

	var repo Repository
	switch parsedURL.Scheme {
	case "sqlite":
		return NewSqliteRepo(parsedURL.Path)
	case "postgres":
		return NewPgRepo(parsedURL.String())
	case "file":
		// File storage.
	}

	return repo, nil
}
