package api

import (
	"time"
)

// User represents a platform user
type User struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email" binding:"required,email"`
	Name      string    `json:"name" binding:"required"`
	Role      string    `json:"role"` // student, instructor, admin
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Course represents a training course
type Course struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Instructor  int64     `json:"instructor_id"`
	Price       float64   `json:"price"`
	Duration    int       `json:"duration"` // in minutes
	Level       string    `json:"level"`    // beginner, intermediate, advanced
	Category    string    `json:"category"`
	ImageURL    string    `json:"image_url"`
	Published   bool      `json:"published"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Lesson represents a course lesson
type Lesson struct {
	ID        int64     `json:"id"`
	CourseID  int64     `json:"course_id"`
	Title     string    `json:"title" binding:"required"`
	Content   string    `json:"content"`
	VideoURL  string    `json:"video_url"`
	Duration  int       `json:"duration"` // in minutes
	Order     int       `json:"order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Enrollment represents a user's enrollment in a course
type Enrollment struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	CourseID   int64     `json:"course_id"`
	Progress   float64   `json:"progress"` // 0.0 to 1.0
	Completed  bool      `json:"completed"`
	EnrolledAt time.Time `json:"enrolled_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Progress represents a user's progress in a specific lesson
type Progress struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	LessonID  int64     `json:"lesson_id"`
	Completed bool      `json:"completed"`
	WatchedAt time.Time `json:"watched_at"`
}

// Request/Response structs
type createCourseRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Duration    int     `json:"duration"`
	Level       string  `json:"level"`
	Category    string  `json:"category"`
	ImageURL    string  `json:"image_url"`
}

type createLessonRequest struct {
	CourseID int64  `json:"course_id" binding:"required"`
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content"`
	VideoURL string `json:"video_url"`
	Duration int    `json:"duration"`
	Order    int    `json:"order"`
}

type enrollRequest struct {
	CourseID int64 `json:"course_id" binding:"required"`
}

type updateProgressRequest struct {
	LessonID  int64 `json:"lesson_id" binding:"required"`
	Completed bool  `json:"completed"`
}
