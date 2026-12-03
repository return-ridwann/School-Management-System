package models

// User represents an account in the users table
type User struct {
	ID           int64  `json:"id" db:"id"`
	FullName     string `json:"full_name" db:"full_name"`
	Email        string `json:"email" db:"email"`
	PasswordHash string `json:"-" db:"password_hash"`
	Role         string `json:"role" db:"role"`
	CreatedAt    string `json:"created_at" db:"created_at"`
}

// Class represents a classroom and section
type Class struct {
	ID         int64  `json:"id" db:"id"`
	Name       string `json:"name" db:"name"`
	RoomNumber string `json:"room_number" db:"room_number"`
}

// Student represents a student profile linked to a user
type Student struct {
	ID            int64  `json:"id" db:"id"`
	UserID        int64  `json:"user_id" db:"user_id"`
	ClassID       int64  `json:"class_id" db:"class_id"`
	RollNumber    int    `json:"roll_number" db:"roll_number"`
	GuardianPhone string `json:"guardian_phone" db:"guardian_phone"`
	FullName      string `json:"full_name,omitempty" db:"full_name"`
	Email         string `json:"email,omitempty" db:"email"`
	ClassName     string `json:"class_name,omitempty" db:"class_name"`
}

// Subject represents a course subject
type Subject struct {
	ID          int64  `json:"id" db:"id"`
	Name        string `json:"name" db:"name"`
	Code        string `json:"code" db:"code"`
	ClassID     int64  `json:"class_id" db:"class_id"`
	TeacherID   int64  `json:"teacher_id" db:"teacher_id"`
	ClassName   string `json:"class_name,omitempty" db:"class_name"`
	TeacherName string `json:"teacher_name,omitempty" db:"teacher_name"`
}

// AttendanceRecord represents a student's attendance for a specific date
type AttendanceRecord struct {
	StudentID  int64  `json:"student_id" db:"student_id"`
	RollNumber int    `json:"roll_number,omitempty" db:"roll_number"`
	FullName   string `json:"full_name,omitempty" db:"full_name"`
	Date       string `json:"date,omitempty" db:"date"`
	Status     string `json:"status" db:"status"`
}

// SaveAttendanceRequest represents the payload for saving class attendance
type SaveAttendanceRequest struct {
	Date    string             `json:"date"`
	Records []AttendanceRecord `json:"records"`
}

// Mark represents an exam score
type Mark struct {
	ID          int64   `json:"id" db:"id"`
	StudentID   int64   `json:"student_id" db:"student_id"`
	SubjectID   int64   `json:"subject_id" db:"subject_id"`
	ExamType    string  `json:"exam_type" db:"exam_type"`
	Score       float64 `json:"score" db:"score"`
	StudentName string  `json:"student_name,omitempty" db:"student_name"`
	RollNumber  int     `json:"roll_number,omitempty" db:"roll_number"`
	SubjectName string  `json:"subject_name,omitempty" db:"subject_name"`
	LetterGrade string  `json:"letter_grade,omitempty"`
}

// Notice represents a school announcement
type Notice struct {
	ID         int64  `json:"id" db:"id"`
	Title      string `json:"title" db:"title"`
	Content    string `json:"content" db:"content"`
	AuthorID   int64  `json:"author_id" db:"author_id"`
	AuthorName string `json:"author_name,omitempty" db:"author_name"`
	CreatedAt  string `json:"created_at" db:"created_at"`
}

// summary numbers for the admin dashboard
type DashboardStats struct {
	TotalStudents       int     `json:"total_students"`
	TotalTeachers       int     `json:"total_teachers"`
	TotalClasses        int     `json:"total_classes"`
	TotalSubjects       int     `json:"total_subjects"`
	TodayAttendanceRate float64 `json:"today_attendance_rate"`
}
