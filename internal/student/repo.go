package student

import (
	"database/sql"
	"errors"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

var ErrStudentNotFound = errors.New("student not found")

type Repo struct {
	db *sql.DB
}

// NewRepo opens the SQLite database and initializes the students table if necessary.
func NewRepo(dbPath string) (*Repo, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	repo := &Repo{db: db}
	if err := repo.initSchema(); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return repo, nil
}

func (r *Repo) Close() error {
	return r.db.Close()
}

func (r *Repo) initSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		full_name TEXT NOT NULL,
		student_group TEXT NOT NULL,
		email TEXT NOT NULL
	);`
	_, err := r.db.Exec(query)
	if err != nil {
		return err
	}

	// Seed data if empty
	var count int
	err = r.db.QueryRow("SELECT COUNT(*) FROM students").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		log.Println("Seeding initial student data...")
		seedQuery := `
		INSERT INTO students (id, full_name, student_group, email) VALUES
		(1, 'Ходыч Даниил Евгеньевич', 'ЭФМО-02-25', 'danthemo@mail.ru'),
		(2, 'Петрова Мария Сергеевна', 'ИВБО-02-25', 'petrova@example.com'),
		(3, 'Сидоров Алексей Андреевич', 'ИВБО-03-25', 'sidorov@example.com');`
		_, err = r.db.Exec(seedQuery)
		if err != nil {
			return fmt.Errorf("failed to seed data: %w", err)
		}
	}

	return nil
}

// GetAll returns all students in the database.
func (r *Repo) GetAll() ([]Student, error) {
	rows, err := r.db.Query("SELECT id, full_name, student_group, email FROM students")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.FullName, &s.Group, &s.Email); err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, nil
}

// GetByIDSafe retrieves a student by ID using parameterized query.
func (r *Repo) GetByIDSafe(id int64) (Student, error) {
	var s Student
	err := r.db.QueryRow("SELECT id, full_name, student_group, email FROM students WHERE id = ?", id).
		Scan(&s.ID, &s.FullName, &s.Group, &s.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Student{}, ErrStudentNotFound
		}
		return Student{}, err
	}
	return s, nil
}

// GetByIDUnsafe retrieves students by ID using string concatenation (vulnerable).
func (r *Repo) GetByIDUnsafe(idStr string) ([]Student, error) {
	query := fmt.Sprintf("SELECT id, full_name, student_group, email FROM students WHERE id = %s", idStr)
	log.Printf("Executing UNSAFE query: %s", query)

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.FullName, &s.Group, &s.Email); err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, nil
}

// SearchByNameSafe searches students by name using parameterized query.
func (r *Repo) SearchByNameSafe(name string) ([]Student, error) {
	rows, err := r.db.Query("SELECT id, full_name, student_group, email FROM students WHERE full_name = ?", name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.FullName, &s.Group, &s.Email); err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, nil
}

// SearchByNameUnsafe searches students by name using string concatenation (vulnerable).
func (r *Repo) SearchByNameUnsafe(name string) ([]Student, error) {
	query := fmt.Sprintf("SELECT id, full_name, student_group, email FROM students WHERE full_name = '%s'", name)
	log.Printf("Executing UNSAFE query: %s", query)

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student
	for rows.Next() {
		var s Student
		if err := rows.Scan(&s.ID, &s.FullName, &s.Group, &s.Email); err != nil {
			return nil, err
		}
		students = append(students, s)
	}
	return students, nil
}
