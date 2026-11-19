package db

import (
	"database/sql"
	"fmt"
	"sms/models"
)

// insert a new class and return its id
func CreateClass(name string, roomNumber string) (int64, error) {
	query := "INSERT INTO classes (name, room_number) VALUES (?, ?)"
	res, err := DB.Exec(query, name, roomNumber)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// fetch all classes ordered by id
func GetAllClasses() ([]models.Class, error) {
	query := "SELECT id, name, room_number FROM classes ORDER BY id ASC"
	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	classes := []models.Class{}
	for rows.Next() {
		var c models.Class
		if err := rows.Scan(&c.ID, &c.Name, &c.RoomNumber); err != nil {
			return nil, err
		}
		classes = append(classes, c)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return classes, nil
}

// delete a class by id
func DeleteClass(id int64) error {
	res, err := DB.Exec("DELETE FROM classes WHERE id = ?", id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("class not found: %w", sql.ErrNoRows)
	}
	return nil
}

// insert a new subject and return its id
func CreateSubject(name string, code string, classID int64, teacherID int64) (int64, error) {
	query := "INSERT INTO subjects (name, code, class_id, teacher_id) VALUES (?, ?, ?, ?)"
	res, err := DB.Exec(query, name, code, classID, teacherID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// get subjects with class and teacher names
func GetSubjects(classID int64) ([]models.Subject, error) {
	query := `
		SELECT s.id, s.name, s.code, s.class_id, s.teacher_id, c.name, u.full_name
		FROM subjects s
		JOIN classes c ON s.class_id = c.id
		JOIN users u ON s.teacher_id = u.id`

	var rows *sql.Rows
	var err error
	if classID > 0 {
		query += " WHERE s.class_id = ? ORDER BY s.id ASC"
		rows, err = DB.Query(query, classID)
	} else {
		query += " ORDER BY s.id ASC"
		rows, err = DB.Query(query)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	subjects := []models.Subject{}
	for rows.Next() {
		var s models.Subject
		err := rows.Scan(&s.ID, &s.Name, &s.Code, &s.ClassID, &s.TeacherID, &s.ClassName, &s.TeacherName)
		if err != nil {
			return nil, err
		}
		subjects = append(subjects, s)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return subjects, nil
}

// delete a subject by id
func DeleteSubject(id int64) error {
	res, err := DB.Exec("DELETE FROM subjects WHERE id = ?", id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("subject not found: %w", sql.ErrNoRows)
	}
	return nil
}
