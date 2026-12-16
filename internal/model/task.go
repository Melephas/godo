package model

import (
	"strings"
)

const (
	Completed  rune = '☑'
	InProgress rune = '☐'
)

type Task struct {
	Id          uint
	Name        string
	Description *string
	Completed   bool
}

func (t Task) String() string {
	var builder strings.Builder

	if t.Completed {
		builder.WriteRune(Completed)
	} else {
		builder.WriteRune(InProgress)
	}
	builder.WriteString("  - ")

	builder.WriteString(t.Name)
	if t.Description != nil {
		builder.WriteString(": ")
		builder.WriteString(*t.Description)
	}

	return builder.String()
}
