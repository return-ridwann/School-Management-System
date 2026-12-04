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

// get class attendance for a date
func GetAttendanceByClassAndDate(classID int64, date string) ([]models.AttendanceRecord, error) {
	query := `
		SELECT s.id, s.roll_number, u.full_name, COALESCE(a.status, '')
		FROM students s
		JOIN users u ON s.user_id = u.id
		LEFT JOIN attendance a ON a.student_id = s.id AND a.date = ?
		WHERE s.class_id = ?
		ORDER BY s.roll_number ASC`

	rows, err := DB.Query(query, date, classID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := []models.AttendanceRecord{}
	for rows.Next() {
		var rec models.AttendanceRecord
		if err := rows.Scan(&rec.StudentID, &rec.RollNumber, &rec.FullName, &rec.Status); err != nil {
			return nil, err
		}
		rec.Date = date
		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return records, nil
}

// save or update attendance records for a date inside a transaction
func SaveAttendanceBatch(date string, markedBy int64, records []models.AttendanceRecord) error {
	tx, err := DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	upsertSQL := `
		INSERT INTO attendance (student_id, date, status, marked_by)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(student_id, date) DO UPDATE SET status = excluded.status, marked_by = excluded.marked_by`

	for _, rec := range records {
		if rec.StudentID <= 0 {
			return fmt.Errorf("invalid student_id: %d", rec.StudentID)
		}
		if rec.Status != "present" && rec.Status != "absent" && rec.Status != "late" {
			return fmt.Errorf("invalid attendance status: %s", rec.Status)
		}

		if _, err := tx.Exec(upsertSQL, rec.StudentID, date, rec.Status, markedBy); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// map scores to letter grade
func CalculateLetterGrade(score float64) string {
	if score >= 80 {
		return "A+"
	} else if score >= 70 {
		return "A"
	} else if score >= 60 {
		return "A-"
	} else if score >= 50 {
		return "B"
	} else if score >= 40 {
		return "C"
	}
	return "F"
}

// insert or update a student's exam mark
func SaveMark(studentID int64, subjectID int64, examType string, score float64) error {
	query := `
		INSERT INTO marks (student_id, subject_id, exam_type, score)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(student_id, subject_id, exam_type) DO UPDATE SET score = excluded.score`
	_, err := DB.Exec(query, studentID, subjectID, examType, score)
	return err
}

// fetch marks for a subject or by exam type
func GetMarksBySubject(subjectID int64, examType string) ([]models.Mark, error) {
	query := `
		SELECT m.id, m.student_id, m.subject_id, m.exam_type, m.score, u.full_name, st.roll_number, sub.name
		FROM marks m
		JOIN students st ON m.student_id = st.id
		JOIN users u ON st.user_id = u.id
		JOIN subjects sub ON m.subject_id = sub.id
		WHERE m.subject_id = ?`

	var rows *sql.Rows
	var err error
	if examType != "" {
		query += " AND m.exam_type = ? ORDER BY st.roll_number ASC, m.exam_type ASC"
		rows, err = DB.Query(query, subjectID, examType)
	} else {
		query += " ORDER BY st.roll_number ASC, m.exam_type ASC"
		rows, err = DB.Query(query, subjectID)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	marks := []models.Mark{}
	for rows.Next() {
		var m models.Mark
		err := rows.Scan(&m.ID, &m.StudentID, &m.SubjectID, &m.ExamType, &m.Score, &m.StudentName, &m.RollNumber, &m.SubjectName)
		if err != nil {
			return nil, err
		}
		m.LetterGrade = CalculateLetterGrade(m.Score)
		marks = append(marks, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return marks, nil
}

// fetch attendance history and stats for a student
func GetAttendanceByStudentID(studentID int64) ([]models.AttendanceRecord, float64, int, int, error) {
	query := "SELECT student_id, date, status FROM attendance WHERE student_id = ? ORDER BY date DESC"
	rows, err := DB.Query(query, studentID)
	if err != nil {
		return nil, 0, 0, 0, err
	}
	defer rows.Close()

	records := []models.AttendanceRecord{}
	presentCount := 0
	totalCount := 0

	for rows.Next() {
		var rec models.AttendanceRecord
		if err := rows.Scan(&rec.StudentID, &rec.Date, &rec.Status); err != nil {
			return nil, 0, 0, 0, err
		}
		records = append(records, rec)
		totalCount++
		if rec.Status == "present" || rec.Status == "late" {
			presentCount++
		}
	}

	if err := rows.Err(); err != nil {
		return nil, 0, 0, 0, err
	}

	var percentage float64
	if totalCount > 0 {
		percentage = (float64(presentCount) / float64(totalCount)) * 100
	}
	return records, percentage, presentCount, totalCount, nil
}

// fetch all exam marks for a student
func GetMarksByStudentID(studentID int64) ([]models.Mark, error) {
	query := `
		SELECT m.id, m.student_id, m.subject_id, m.exam_type, m.score, sub.name
		FROM marks m
		JOIN subjects sub ON m.subject_id = sub.id
		WHERE m.student_id = ?
		ORDER BY sub.name ASC, m.exam_type ASC`

	rows, err := DB.Query(query, studentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	marks := []models.Mark{}
	for rows.Next() {
		var m models.Mark
		if err := rows.Scan(&m.ID, &m.StudentID, &m.SubjectID, &m.ExamType, &m.Score, &m.SubjectName); err != nil {
			return nil, err
		}
		m.LetterGrade = CalculateLetterGrade(m.Score)
		marks = append(marks, m)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return marks, nil
}

// insert a new notice and return its id
func CreateNotice(title string, content string, authorID int64) (int64, error) {
	query := "INSERT INTO notices (title, content, author_id) VALUES (?, ?, ?)"
	res, err := DB.Exec(query, title, content, authorID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// fetch all notices with author name, newest first
func GetAllNotices() ([]models.Notice, error) {
	query := `
		SELECT n.id, n.title, n.content, n.author_id, u.full_name, COALESCE(n.created_at, '')
		FROM notices n
		JOIN users u ON n.author_id = u.id
		ORDER BY n.created_at DESC, n.id DESC`

	rows, err := DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notices := []models.Notice{}
	for rows.Next() {
		var n models.Notice
		err := rows.Scan(&n.ID, &n.Title, &n.Content, &n.AuthorID, &n.AuthorName, &n.CreatedAt)
		if err != nil {
			return nil, err
		}
		notices = append(notices, n)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notices, nil
}

// delete a notice by id
func DeleteNotice(id int64) error {
	res, err := DB.Exec("DELETE FROM notices WHERE id = ?", id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return fmt.Errorf("notice not found: %w", sql.ErrNoRows)
	}
	return nil
}

// get counts and today's attendance rate for the admin dashboard
func GetDashboardStats(today string) (models.DashboardStats, error) {
	var stats models.DashboardStats

	if err := DB.QueryRow("SELECT COUNT(*) FROM students").Scan(&stats.TotalStudents); err != nil {
		return stats, err
	}
	if err := DB.QueryRow("SELECT COUNT(*) FROM users WHERE role = 'teacher'").Scan(&stats.TotalTeachers); err != nil {
		return stats, err
	}
	if err := DB.QueryRow("SELECT COUNT(*) FROM classes").Scan(&stats.TotalClasses); err != nil {
		return stats, err
	}
	if err := DB.QueryRow("SELECT COUNT(*) FROM subjects").Scan(&stats.TotalSubjects); err != nil {
		return stats, err
	}

	// present + late count as attended
	var totalToday int
	if err := DB.QueryRow("SELECT COUNT(*) FROM attendance WHERE date = ?", today).Scan(&totalToday); err != nil {
		return stats, err
	}
	var attendedToday int
	query := "SELECT COUNT(*) FROM attendance WHERE date = ? AND status IN ('present', 'late')"
	if err := DB.QueryRow(query, today).Scan(&attendedToday); err != nil {
		return stats, err
	}

	if totalToday > 0 {
		stats.TodayAttendanceRate = float64(attendedToday) / float64(totalToday) * 100
	}
	return stats, nil
}
