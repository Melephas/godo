package config

import (
	"os"

	"github.com/pelletier/go-toml/v2"
)

// ~/.config/todo/config.toml
// ~/todo.db

type Config struct {
	Storage string `toml:"storage"`
}

func FromBytes(s []byte) (Config, error) {
	ret := Config{}
	if err := toml.Unmarshal(s, &ret); err != nil {
		return Config{}, err
	}
	return ret, nil
}

func FromFile(path string) (Config, error) {
	if content, err := os.ReadFile(path); err != nil {
		return Config{}, err
	} else {
		return FromBytes(content)
	}
}
