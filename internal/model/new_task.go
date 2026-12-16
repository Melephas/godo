package model

import "fmt"

type NewTask struct {
	Name        string
	Description *string
}

func (n NewTask) String() string {
	return fmt.Sprintf("NewTask{%v, %v}", n.Name, n.Description)
}
