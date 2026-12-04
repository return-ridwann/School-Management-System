package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

// global db connection pool
var DB *sql.DB

// initialize sqlite, enable foreign keys and run schema.sql
func InitDB(dbPath string) error {
	// pragmas in the DSN run on every pooled connection, not just the first one.
	// busy_timeout makes concurrent writers wait instead of failing with "database is locked".
	dsn := dbPath + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"

	var err error
	DB, err = sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	// check connection is alive
	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	// load and run schema.sql
	schemaBytes, err := os.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema.sql: %w", err)
	}

	if _, err = DB.Exec(string(schemaBytes)); err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	return nil
}

// simple rows for the demo dataset
type demoClass struct {
	name string
	room string
}

type demoTeacher struct {
	name  string
	email string
}

type demoSubject struct {
	name       string
	code       string
	classIdx   int
	teacherIdx int
}

type demoStudent struct {
	name      string
	email     string
	classIdx  int
	roll      int
	phone     string
	baseScore float64
	status    string // today's attendance
}

// fill empty db with demo classes, teachers, students, marks and notices.
// does nothing if any class exists so it never duplicates data
func SeedDemoData(database *sql.DB) error {
	var count int
	if err := database.QueryRow("SELECT COUNT(*) FROM classes").Scan(&count); err != nil {
		return fmt.Errorf("failed to check existing classes: %w", err)
	}
	if count > 0 {
		return nil
	}

	classes := []demoClass{
		{"Class 9 - Section A", "101"},
		{"Class 9 - Section B", "102"},
		{"Class 10 - Science", "201"},
	}

	teachers := []demoTeacher{
		{"Dr. Mahmudul Hasan", "mahmud@school.edu"},
		{"Sadia Afrin", "sadia@school.edu"},
		{"Tanvir Ahmed", "tanvir@school.edu"},
	}

	subjects := []demoSubject{
		{"Mathematics", "MATH-9A", 0, 0},
		{"English", "ENG-9A", 0, 1},
		{"Computer Science", "CSE-9B", 1, 2},
		{"Physics", "PHY-10", 2, 0},
		{"Chemistry", "CHEM-10", 2, 2},
	}

	students := []demoStudent{
		{"Nadia Islam", "nadia@school.edu", 0, 1, "01711000001", 86, "present"},
		{"Rafiqul Alam", "rafiq@school.edu", 0, 2, "01711000002", 72, "present"},
		{"Tasnim Jahan", "tasnim@school.edu", 0, 3, "01711000003", 64, "late"},
		{"Samiul Karim", "samiul@school.edu", 1, 1, "01711000004", 91, "present"},
		{"Farhana Akter", "farhana@school.edu", 1, 2, "01711000005", 58, "absent"},
		{"Mehedi Hasan", "mehedi@school.edu", 1, 3, "01711000006", 77, "present"},
		{"Nusrat Jahan", "nusrat@school.edu", 2, 1, "01711000007", 45, "present"},
		{"Arifur Rahman", "arif@school.edu", 2, 2, "01711000008", 68, "absent"},
		{"Maliha Chowdhury", "maliha@school.edu", 2, 3, "01711000009", 88, "present"},
	}

	// everyone in demo uses same password so hash it once
	hash, err := bcrypt.GenerateFromPassword([]byte("pass123"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash demo password: %w", err)
	}
	passwordHash := string(hash)
	today := time.Now().Format("2006-01-02")

	// all or nothing so a failed seed can run again next start
	tx, err := database.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	classIDs := make([]int64, len(classes))
	for i, c := range classes {
		res, err := tx.Exec("INSERT INTO classes (name, room_number) VALUES (?, ?)", c.name, c.room)
		if err != nil {
			return fmt.Errorf("failed to insert class %s: %w", c.name, err)
		}
		classIDs[i], _ = res.LastInsertId()
	}

	teacherIDs := make([]int64, len(teachers))
	for i, t := range teachers {
		res, err := tx.Exec("INSERT INTO users (full_name, email, password_hash, role) VALUES (?, ?, ?, 'teacher')",
			t.name, t.email, passwordHash)
		if err != nil {
			return fmt.Errorf("failed to insert teacher %s: %w", t.name, err)
		}
		teacherIDs[i], _ = res.LastInsertId()
	}

	subjectIDs := make([]int64, len(subjects))
	for i, s := range subjects {
		res, err := tx.Exec("INSERT INTO subjects (name, code, class_id, teacher_id) VALUES (?, ?, ?, ?)",
			s.name, s.code, classIDs[s.classIdx], teacherIDs[s.teacherIdx])
		if err != nil {
			return fmt.Errorf("failed to insert subject %s: %w", s.name, err)
		}
		subjectIDs[i], _ = res.LastInsertId()
	}

	for _, st := range students {
		res, err := tx.Exec("INSERT INTO users (full_name, email, password_hash, role) VALUES (?, ?, ?, 'student')",
			st.name, st.email, passwordHash)
		if err != nil {
			return fmt.Errorf("failed to insert student user %s: %w", st.name, err)
		}
		userID, _ := res.LastInsertId()

		res, err = tx.Exec("INSERT INTO students (user_id, class_id, roll_number, guardian_phone) VALUES (?, ?, ?, ?)",
			userID, classIDs[st.classIdx], st.roll, st.phone)
		if err != nil {
			return fmt.Errorf("failed to insert student %s: %w", st.name, err)
		}
		studentID, _ := res.LastInsertId()

		// today attendance marked by teacher with same index as the class
		_, err = tx.Exec("INSERT INTO attendance (student_id, date, status, marked_by) VALUES (?, ?, ?, ?)",
			studentID, today, st.status, teacherIDs[st.classIdx])
		if err != nil {
			return fmt.Errorf("failed to insert attendance for %s: %w", st.name, err)
		}

		// midterm and final marks for each subject
		for j, sub := range subjects {
			if sub.classIdx != st.classIdx {
				continue
			}
			midterm := st.baseScore - float64(j*2)
			final := st.baseScore + 4 - float64(j)
			if final > 100 {
				final = 100
			}

			_, err = tx.Exec("INSERT INTO marks (student_id, subject_id, exam_type, score) VALUES (?, ?, 'midterm', ?)",
				studentID, subjectIDs[j], midterm)
			if err != nil {
				return fmt.Errorf("failed to insert midterm mark for %s: %w", st.name, err)
			}
			_, err = tx.Exec("INSERT INTO marks (student_id, subject_id, exam_type, score) VALUES (?, ?, 'final', ?)",
				studentID, subjectIDs[j], final)
			if err != nil {
				return fmt.Errorf("failed to insert final mark for %s: %w", st.name, err)
			}
		}
	}

	// notices are posted by the admin or the first teacher if there is no admin
	authorID := teacherIDs[0]
	var adminID int64
	err = tx.QueryRow("SELECT id FROM users WHERE role = 'admin' ORDER BY id LIMIT 1").Scan(&adminID)
	if err == nil {
		authorID = adminID
	} else if err != sql.ErrNoRows {
		return fmt.Errorf("failed to find admin for notices: %w", err)
	}

	notices := [][2]string{
		{"Welcome to the New Academic Year",
			"Classes for all sections begin this week. Please check your class routine and be on time."},
		{"Midterm Exam Schedule",
			"Midterm exams start in two weeks. Subject teachers will share the syllabus in class."},
	}
	for _, n := range notices {
		_, err = tx.Exec("INSERT INTO notices (title, content, author_id) VALUES (?, ?, ?)", n[0], n[1], authorID)
		if err != nil {
			return fmt.Errorf("failed to insert notice: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Println("Demo data seeded: 3 classes, 3 teachers, 5 subjects, 9 students (password: pass123)")
	return nil
}
