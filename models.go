package main

import "time"

type Classroom struct {
	ID   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

type Student struct {
	ID          int       `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	ClassroomID int       `json:"classroom_id" db:"classroom_id"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
}
