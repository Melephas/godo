package main

import (
	"strings"

	"gorm.io/gorm"
)

const (
	Completed  = "☑"
	InProgress = "☐"
)

type Task struct {
	gorm.Model
	Name        string
	Description *string
	Completed   bool
}

//func NewTask(id int, name string, description *string) Task {
//	return Task{
//		Id:          id,
//		Name:        name,
//		Description: description,
//		Completed:   false,
//	}
//}

func (t Task) String() string {
	var builder strings.Builder

	if t.Completed {
		builder.WriteString(Completed)
	} else {
		builder.WriteString(InProgress)
	}
	builder.WriteString("  - ")

	builder.WriteString(t.Name)
	if t.Description != nil {
		builder.WriteString(": ")
		builder.WriteString(*t.Description)
	}

	return builder.String()
}
