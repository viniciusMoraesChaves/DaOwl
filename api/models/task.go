package models

type Task struct {
	ID          uint
	Title       string
	Description string
	Status      string
	Priority    string
	Done        bool
}
