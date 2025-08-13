package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Classroom routes
	r.GET("/classrooms", GetClassrooms)
	r.POST("/classrooms", CreateClassroom)
	r.GET("/classrooms/:id", GetClassroom)
	r.PUT("/classrooms/:id", UpdateClassroom)
	r.DELETE("/classrooms/:id", DeleteClassroom)

	// Student routes
	r.GET("/students", GetStudents)
	r.POST("/students", CreateStudent)
	r.GET("/students/:id", GetStudent)
	r.PUT("/students/:id", UpdateStudent)
	r.DELETE("/students/:id", DeleteStudent)

	r.Run()
}
