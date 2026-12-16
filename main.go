package main

import (
	"flag"
	"fmt"
	"os"
	"path"

	"godo/internal/config"
	"godo/internal/model"
	"godo/internal/repo"

	"charm.land/log/v2"
)

var (
	list         bool
	complete     uint
	remove       uint
	reset        uint
	add          string
	description  string
	levelString  string
	configString string
)

func init() {
	// CLI argument processing
	flag.BoolVar(&list, "list", false, "List all tasks")
	flag.UintVar(&complete, "complete", 0, "Mark a task as completed")
	flag.UintVar(&reset, "reset", 0, "Mark a task as pending")
	flag.UintVar(&remove, "remove", 0, "Remove a task from the store permanently")
	flag.StringVar(&add, "add", "", "Add a task to the store")
	flag.StringVar(&description, "description", "", "The description of the new task")
	flag.StringVar(&levelString, "level", "warn", "The level of verbosity to use when logging")
	flag.StringVar(&configString, "config", "todo/config.toml", "The path to the config file")
}

func main() {
	flag.Parse()

	if !flag.Parsed() {
		flag.Usage()
		os.Exit(1)
	}

	log.SetLevel(parseLogLevel(levelString))

	var (
		err error
		cfg config.Config
	)

	configPath, err := os.UserConfigDir()
	if err != nil {
		log.Fatalf("Failed to get user config directory: %v\n", err)
	}

	if cfg, err = config.FromFile(path.Join(configPath, configString)); err != nil {
		log.Fatalf("Failed to read configuration file: %v\n", err)
	}

	var r repo.Repository
	if r, err = repo.FromConfig(cfg); err != nil {
		log.Fatalf("Failed to initialise repository: %v\n", err)
	}
	defer func(repository repo.Repository) {
		err := repository.Close()
		if err != nil {
			log.Fatalf("Failed to close repository: %v\n", err)
		}
	}(r)

	// Each option in its own if block allows multiple commands to be run in a single call
	if list {
		log.Info("Listing all tasks")

		tasks, err := r.GetAll()
		if err != nil {
			log.Fatalf("Failed to retrieve tasks from DB: %v\n", err)
		}

		for _, task := range tasks {
			fmt.Printf("%d. %s\n", task.Id, task)
		}
	}

	if reset != 0 {
		log.Infof("Marking task %d as pending\n", reset)

		err := r.Reset(reset)
		if err != nil {
			log.Fatalf("Failed to mark task %v as pending: %v\n", reset, err)
		}
	}

	if complete != 0 {
		log.Infof("Marking task %d as completed\n", complete)

		err := r.Complete(complete)
		if err != nil {
			log.Fatalf("Failed to mark task %v as completed: %v\n", complete, err)
		}
	}

	if remove != 0 {
		log.Infof("Removing task %d from list", remove)

		err := r.Remove(remove)
		if err != nil {
			log.Fatalf("Failed to remove task %v: %v\n", remove, err)
		}
	}

	if add != "" {
		if description != "" {
			log.Info("Adding new task with description")

			err := r.Add(model.NewTask{Name: add, Description: &description})
			if err != nil {
				log.Fatalf("Failed to add new task: %v\n", err)
			}
		} else {
			log.Info("Adding new task (no description)")

			err := r.Add(model.NewTask{Name: add, Description: nil})
			if err != nil {
				log.Fatalf("Failed to add new task: %v\n", err)
			}
		}
	}

	log.Info("All done")
}

func parseLogLevel(level string) log.Level {
	switch level {
	case "debug":
		return log.DebugLevel
	case "info":
		return log.InfoLevel
	case "warn":
		return log.WarnLevel
	case "error":
		return log.ErrorLevel
	case "fatal":
		return log.FatalLevel
	default:
		return log.WarnLevel
	}
}
