package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetClassrooms handles the GET request to retrieve all classrooms.
func GetClassrooms(c *gin.Context) {
	db, _ := SetupDB()
	rows, err := db.Query("SELECT id, name FROM classroom")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var classrooms []Classroom
	for rows.Next() {
		var cl Classroom
		rows.Scan(&cl.ID, &cl.Name)
		classrooms = append(classrooms, cl)
	}
	c.JSON(http.StatusOK, classrooms)
}

// CreateClassroom handles the POST request to create a new classroom.
func CreateClassroom(c *gin.Context) {
	db, _ := SetupDB()
	var cl Classroom
	if err := c.ShouldBindJSON(&cl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := db.Exec("INSERT INTO classroom (name) VALUES (?)", cl.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	cl.ID = int(id)
	c.JSON(http.StatusCreated, cl)
}

// GetClassroom handles the GET request to retrieve a specific classroom by ID.
func GetClassroom(c *gin.Context) {
	db, _ := SetupDB()
	id := c.Param("id")
	var cl Classroom
	err := db.QueryRow("SELECT id, name FROM classroom WHERE id = ?", id).Scan(&cl.ID, &cl.Name)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Classroom not found"})
		return
	}
	c.JSON(http.StatusOK, cl)
}

// UpdateClassroom handles the PUT request to update a specific classroom by ID.
func UpdateClassroom(c *gin.Context) {
	db, _ := SetupDB()
	id := c.Param("id")
	var cl Classroom
	if err := c.ShouldBindJSON(&cl); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := db.Exec("UPDATE classroom SET name = ? WHERE id = ?", cl.Name, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, cl)
}

// DeleteClassroom handles the DELETE request to remove a specific classroom by ID.
func DeleteClassroom(c *gin.Context) {
	db, _ := SetupDB()
	id := c.Param("id")
	_, err := db.Exec("DELETE FROM classroom WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// GetStudents handles the GET request to retrieve all students.
func GetStudents(c *gin.Context) {
	db, _ := SetupDB()
	rows, err := db.Query("SELECT id, name, classroom_id, created_at FROM student")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var st Student
		rows.Scan(&st.ID, &st.Name, &st.ClassroomID, &st.CreatedAt)
		students = append(students, st)
	}
	c.JSON(http.StatusOK, students)
}

// CreateStudent handles the POST request to create a new student.
func CreateStudent(c *gin.Context) {
	db, _ := SetupDB()
	var st Student
	if err := c.ShouldBindJSON(&st); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	res, err := db.Exec("INSERT INTO student (name, classroom_id) VALUES (?, ?)", st.Name, st.ClassroomID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	id, _ := res.LastInsertId()
	st.ID = int(id)
	c.JSON(http.StatusCreated, st)
}

// GetStudent handles the GET request to retrieve a specific student by ID.
func GetStudent(c *gin.Context) {
	db, _ := SetupDB()
	id := c.Param("id")
	var st Student
	err := db.QueryRow("SELECT id, name, classroom_id, created_at FROM student WHERE id = ?", id).Scan(&st.ID, &st.Name, &st.ClassroomID, &st.CreatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
		return
	}
	c.JSON(http.StatusOK, st)
}

// UpdateStudent handles the PUT request to update a specific student by ID.
func UpdateStudent(c *gin.Context) {
	db, _ := SetupDB()
	id := c.Param("id")
	var st Student
	if err := c.ShouldBindJSON(&st); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	_, err := db.Exec("UPDATE student SET name = ?, classroom_id = ? WHERE id = ?", st.Name, st.ClassroomID, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, st)
}

// DeleteStudent handles the DELETE request to remove a specific student by ID.
func DeleteStudent(c *gin.Context) {
	db, _ := SetupDB()
	id := c.Param("id")
	_, err := db.Exec("DELETE FROM student WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
