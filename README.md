# MariaDB Test Container with Golang CRUD API

This project demonstrates a simple CRUD (Create, Read, Update, Delete) API built using the [Gin](https://github.com/gin-gonic/gin) framework in Golang. The API interacts with a MariaDB database, and the project includes unit tests that utilize MariaDB test containers for isolated and reproducible testing.

## Features

- **CRUD API**: Endpoints for managing `Classroom` and `Student` entities.
- **MariaDB Integration**: Database connection and schema setup.
- **Test Containers**: Automated testing with MariaDB test containers for a clean and isolated environment.
- **Best Practices**: Code comments and structure following Golang best practices.

## Project Structure

- `main.go`: Entry point for the API server.
- `handlers.go`: Contains the API handlers for CRUD operations.
- `models.go`: Defines the `Classroom` and `Student` models.
- `db.go`: Database connection setup.
- `schema.sql`: SQL schema for creating the database tables.
- `main_test.go`: Unit tests for the API using MariaDB test containers.

## Prerequisites

- [Go](https://golang.org/) (1.20 or later)
- [Docker](https://www.docker.com/) (for test containers)
- MariaDB client (optional, for manual database inspection)

## Setup and Usage

### 1. Clone the Repository
```bash
git clone https://github.com/terenzio/MariaDBTestContainerGolang.git
cd MariaDBTestContainerGolang
```

### 2. Install Dependencies
```bash
go mod tidy
```

### 3. Run the API Server
Start the API server locally:
```bash
go run .
```
The server will start on `http://localhost:8080`.

### 4. API Endpoints

#### Classroom Endpoints
- **GET** `/classrooms`: Retrieve all classrooms.
- **POST** `/classrooms`: Create a new classroom.
- **GET** `/classrooms/:id`: Retrieve a specific classroom by ID.
- **PUT** `/classrooms/:id`: Update a specific classroom by ID.
- **DELETE** `/classrooms/:id`: Delete a specific classroom by ID.

#### Student Endpoints
- **GET** `/students`: Retrieve all students.
- **POST** `/students`: Create a new student.
- **GET** `/students/:id`: Retrieve a specific student by ID.
- **PUT** `/students/:id`: Update a specific student by ID.
- **DELETE** `/students/:id`: Delete a specific student by ID.

### 5. Run Tests
Run the unit tests, which use MariaDB test containers:
```bash
go test ./...
```

### 6. Database Schema
The database schema is defined in `schema.sql`. It includes two tables:

- `classroom`: Stores classroom information.
- `student`: Stores student information, with a foreign key referencing `classroom`.

### 7. Test Container Setup
The tests use the `testcontainers-go` library to spin up a MariaDB container. The container is configured with:
- `MYSQL_ROOT_PASSWORD`: Root password for the database.
- `MYSQL_DATABASE`: Name of the test database.

The schema is loaded into the container during test setup, ensuring a clean environment for each test run.

## Contributing
Feel free to fork this repository and submit pull requests for improvements or additional features.

## License
This project is licensed under the MIT License. See the `LICENSE` file for details.

---

Happy coding!
