package db

import (
	"database/sql"

	"golang.org/x/crypto/bcrypt"
	"sms/models"
)

// user record by email
func GetUserByEmail(email string) (*models.User, error) {
	query := "SELECT id, full_name, email, password_hash, role, created_at FROM users WHERE email = ?"
	var user models.User
	err := DB.QueryRow(query, email).Scan(&user.ID, &user.FullName, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// hash password and create a new teacher user
func CreateTeacher(fullName string, email string, password string) (int64, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	query := "INSERT INTO users (full_name, email, password_hash, role) VALUES (?, ?, ?, 'teacher')"
	res, err := DB.Exec(query, fullName, email, string(hash))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// return all teacher users
func GetAllTeachers() ([]models.User, error) {
	query := "SELECT id, full_name, email, role, created_at FROM users WHERE role = 'teacher' ORDER BY id ASC"
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	teachers := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.FullName, &u.Email, &u.Role, &u.CreatedAt); err != nil {
			return nil, err
		}
		teachers = append(teachers, u)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return teachers, nil
}

// create student user and student profile inside a SQL transaction
func CreateStudent(fullName string, email string, password string, classID int64, rollNumber int, guardianPhone string) (int64, error) {
	tx, err := DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}

	res, err := tx.Exec(
		"INSERT INTO users (full_name, email, password_hash, role) VALUES (?, ?, ?, 'student')",
		fullName, email, string(hash),
	)
	if err != nil {
		return 0, err
	}

	userID, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	res2, err := tx.Exec(
		"INSERT INTO students (user_id, class_id, roll_number, guardian_phone) VALUES (?, ?, ?, ?)",
		userID, classID, rollNumber, guardianPhone,
	)
	if err != nil {
		return 0, err
	}

	studentID, err := res2.LastInsertId()
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return studentID, nil
}

// get students joined with user and class info
func GetStudents(classID int64) ([]models.Student, error) {
	query := `
		SELECT s.id, s.user_id, s.class_id, s.roll_number, COALESCE(s.guardian_phone, ''), u.full_name, u.email, c.name
		FROM students s
		JOIN users u ON s.user_id = u.id
		JOIN classes c ON s.class_id = c.id`

	var rows *sql.Rows
	var err error
	if classID > 0 {
		query += " WHERE s.class_id = ? ORDER BY s.roll_number ASC, s.id ASC"
		rows, err = DB.Query(query, classID)
	} else {
		query += " ORDER BY s.id ASC"
		rows, err = DB.Query(query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	students := []models.Student{}
	for rows.Next() {
		var s models.Student
		err := rows.Scan(&s.ID, &s.UserID, &s.ClassID, &s.RollNumber, &s.GuardianPhone, &s.FullName, &s.Email, &s.ClassName)
		if err != nil {
			return nil, err
		}
		students = append(students, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return students, nil
}

// fetch a single student profile by user_id
func GetStudentByUserID(userID int64) (*models.Student, error) {
	query := `
		SELECT s.id, s.user_id, s.class_id, s.roll_number, COALESCE(s.guardian_phone, ''), u.full_name, u.email, c.name
		FROM students s
		JOIN users u ON s.user_id = u.id
		JOIN classes c ON s.class_id = c.id
		WHERE s.user_id = ?`

	var s models.Student
	err := DB.QueryRow(query, userID).Scan(&s.ID, &s.UserID, &s.ClassID, &s.RollNumber, &s.GuardianPhone, &s.FullName, &s.Email, &s.ClassName)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
