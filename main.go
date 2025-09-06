package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func init() {
	err := godotenv.Load()
	printAndQuitOnError(err)
}

func main() {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	printAndQuitOnError(err)
	slog.Debug("Connected to database")

	err = db.AutoMigrate(&Task{})
	printAndQuitOnError(err)
	slog.Debug("Database migrated")

	var tasks []Task
	result := db.Find(&tasks)
	printAndQuitOnError(result.Error)

	slog.Debug("Got %d results\n", len(tasks))

	for _, task := range tasks {
		fmt.Printf("%d. %s\n", task.ID, task)
	}
}

func printAndQuitOnError(err error) {
	if err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}
