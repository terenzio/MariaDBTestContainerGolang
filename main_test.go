package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testDB *sql.DB

// setupTestDB initializes a MariaDB test container and sets up the database schema.
//
// The test container is created using the `testcontainers-go` library, which allows
// us to programmatically manage Docker containers for testing purposes. In this case:
// - A MariaDB container is started with the `mariadb:latest` image.
// - Environment variables are set to configure the database (e.g., root password and database name).
// - The container exposes port 3306 for database connections.
// - The `wait.ForListeningPort` ensures the container is ready before proceeding.
//
// Once the container is running, the database connection string (DSN) is constructed
// using the container's host and mapped port. The schema is then loaded and executed
// to prepare the database for testing.
//
// The function returns a teardown function to clean up resources (e.g., stop the container)
// after the tests are completed.
func setupTestDB(t *testing.T) func() {
	ctx := context.Background()
	containerReq := testcontainers.ContainerRequest{
		Image:        "mariadb:latest",
		Env:          map[string]string{"MYSQL_ROOT_PASSWORD": "root", "MYSQL_DATABASE": "testdb"},
		ExposedPorts: []string{"3306/tcp"},
		WaitingFor:   wait.ForListeningPort("3306/tcp"),
	}
	mariaC, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: containerReq,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("Could not start container: %v", err)
	}

	host, _ := mariaC.Host(ctx)
	port, _ := mariaC.MappedPort(ctx, "3306")
	dsn := fmt.Sprintf("root:root@tcp(%s:%s)/testdb?parseTime=true", host, port.Port())
	testDB, err = sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("DB open error: %v", err)
	}

	// Load and execute the schema to set up the database tables.
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		t.Fatalf("Could not read schema.sql: %v", err)
	}
	statements := strings.Split(string(schema), ";")
	for _, stmt := range statements {
		stmt = strings.TrimSpace(stmt)
		if stmt != "" {
			_, execErr := testDB.Exec(stmt)
			if execErr != nil {
				t.Fatalf("Could not exec statement: %v", execErr)
			}
		}
	}

	// Return a teardown function to clean up resources after tests.
	return func() {
		testDB.Close()
		mariaC.Terminate(ctx)
	}
}

// TestClassroomCRUD tests the CRUD operations for the Classroom entity.
//
// This test verifies the following operations:
// - Create: Adds a new classroom to the database.
// - Read: Retrieves the classroom by ID.
// - Update: Modifies the classroom's name.
// - Delete: Removes the classroom from the database.
func TestClassroomCRUD(t *testing.T) {
	teardown := setupTestDB(t)
	defer teardown()

	r := gin.Default()
	r.POST("/classrooms", CreateClassroom)
	r.GET("/classrooms/:id", GetClassroom)
	r.PUT("/classrooms/:id", UpdateClassroom)
	r.DELETE("/classrooms/:id", DeleteClassroom)

	// Test Create Classroom
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/classrooms",
		strings.NewReader(`{"name":"Math"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Test Get Classroom
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/classrooms/1", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test Update Classroom
	w = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/classrooms/1", strings.NewReader(`{"name":"Science"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test Delete Classroom
	w = httptest.NewRecorder()
	req = httptest.NewRequest("DELETE", "/classrooms/1", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

// TestStudentCRUD tests the CRUD operations for the Student entity.
//
// This test verifies the following operations:
// - Create: Adds a new student to the database.
// - Read: Retrieves the student by ID.
// - Update: Modifies the student's name and classroom ID.
// - Delete: Removes the student from the database.
func TestStudentCRUD(t *testing.T) {
	teardown := setupTestDB(t)
	defer teardown()

	r := gin.Default()
	r.POST("/classrooms", CreateClassroom)
	r.POST("/students", CreateStudent)
	r.GET("/students/:id", GetStudent)
	r.PUT("/students/:id", UpdateStudent)
	r.DELETE("/students/:id", DeleteStudent)

	// Test Create Classroom for Student
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/classrooms", strings.NewReader(`{"name":"Math"}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)

	// Test Create Student
	w = httptest.NewRecorder()
	req = httptest.NewRequest("POST", "/students", strings.NewReader(`{"name":"Alice","classroom_id":1}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)

	// Test Get Student
	w = httptest.NewRecorder()
	req = httptest.NewRequest("GET", "/students/1", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test Update Student
	w = httptest.NewRecorder()
	req = httptest.NewRequest("PUT", "/students/1", strings.NewReader(`{"name":"Bob","classroom_id":1}`))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	// Test Delete Student
	w = httptest.NewRecorder()
	req = httptest.NewRequest("DELETE", "/students/1", nil)
	r.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)
}
