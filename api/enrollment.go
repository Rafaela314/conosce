package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var enrollments []Enrollment
var nextEnrollmentID int64 = 1

var progress []Progress
var nextProgressID int64 = 1

func (server *Server) enrollInCourse(ctx *gin.Context) {
	var req enrollRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// TODO: Get user ID from authenticated user context
	userID := int64(1) // Placeholder

	// Check if already enrolled
	for _, enrollment := range enrollments {
		if enrollment.UserID == userID && enrollment.CourseID == req.CourseID {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Already enrolled in this course"})
			return
		}
	}

	// Verify course exists
	courseExists := false
	for _, course := range courses {
		if course.ID == req.CourseID {
			courseExists = true
			break
		}
	}

	if !courseExists {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Course not found"})
		return
	}

	enrollment := Enrollment{
		ID:         nextEnrollmentID,
		UserID:     userID,
		CourseID:   req.CourseID,
		Progress:   0.0,
		Completed:  false,
		EnrolledAt: time.Now(),
		UpdatedAt:  time.Now(),
	}

	enrollments = append(enrollments, enrollment)
	nextEnrollmentID++

	ctx.JSON(http.StatusCreated, enrollment)
}

func (server *Server) getUserEnrollments(ctx *gin.Context) {
	// TODO: Get user ID from authenticated user context
	userID := int64(1) // Placeholder

	var userEnrollments []Enrollment
	for _, enrollment := range enrollments {
		if enrollment.UserID == userID {
			userEnrollments = append(userEnrollments, enrollment)
		}
	}

	ctx.JSON(http.StatusOK, userEnrollments)
}

func (server *Server) updateProgress(ctx *gin.Context) {
	var req updateProgressRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// TODO: Get user ID from authenticated user context
	userID := int64(1) // Placeholder

	// Check if user is enrolled in the course
	enrolled := false
	var courseID int64
	for _, enrollment := range enrollments {
		if enrollment.UserID == userID {
			// Find the lesson to get course ID
			for _, lesson := range lessons {
				if lesson.ID == req.LessonID {
					if enrollment.CourseID == lesson.CourseID {
						enrolled = true
						courseID = lesson.CourseID
						break
					}
				}
			}
			if enrolled {
				break
			}
		}
	}

	if !enrolled {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Not enrolled in this course"})
		return
	}

	// Update or create progress record
	progressExists := false
	for i, p := range progress {
		if p.UserID == userID && p.LessonID == req.LessonID {
			progress[i].Completed = req.Completed
			progress[i].WatchedAt = time.Now()
			progressExists = true
			break
		}
	}

	if !progressExists {
		newProgress := Progress{
			ID:        nextProgressID,
			UserID:    userID,
			LessonID:  req.LessonID,
			Completed: req.Completed,
			WatchedAt: time.Now(),
		}
		progress = append(progress, newProgress)
		nextProgressID++
	}

	// Update overall course progress
	server.updateCourseProgress(userID, courseID)

	ctx.JSON(http.StatusOK, gin.H{"message": "Progress updated successfully"})
}

func (server *Server) updateCourseProgress(userID, courseID int64) {
	// Count total lessons in course
	totalLessons := 0
	for _, lesson := range lessons {
		if lesson.CourseID == courseID {
			totalLessons++
		}
	}

	if totalLessons == 0 {
		return
	}

	// Count completed lessons
	completedLessons := 0
	for _, p := range progress {
		if p.UserID == userID && p.Completed {
			// Check if this lesson belongs to the course
			for _, lesson := range lessons {
				if lesson.ID == p.LessonID && lesson.CourseID == courseID {
					completedLessons++
					break
				}
			}
		}
	}

	// Calculate progress percentage
	progressPercentage := float64(completedLessons) / float64(totalLessons)

	// Update enrollment progress
	for i, enrollment := range enrollments {
		if enrollment.UserID == userID && enrollment.CourseID == courseID {
			enrollments[i].Progress = progressPercentage
			enrollments[i].Completed = progressPercentage >= 1.0
			enrollments[i].UpdatedAt = time.Now()
			break
		}
	}
}

func (server *Server) getCourseProgress(ctx *gin.Context) {
	courseIDStr := ctx.Param("courseId")
	courseID, err := strconv.ParseInt(courseIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// TODO: Get user ID from authenticated user context
	userID := int64(1) // Placeholder

	// Find enrollment
	var enrollment Enrollment
	for _, e := range enrollments {
		if e.UserID == userID && e.CourseID == courseID {
			enrollment = e
			break
		}
	}

	if enrollment.ID == 0 {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Not enrolled in this course"})
		return
	}

	// Get lesson progress
	var lessonProgress []Progress
	for _, p := range progress {
		if p.UserID == userID {
			// Check if this lesson belongs to the course
			for _, lesson := range lessons {
				if lesson.ID == p.LessonID && lesson.CourseID == courseID {
					lessonProgress = append(lessonProgress, p)
					break
				}
			}
		}
	}

	response := gin.H{
		"enrollment":     enrollment,
		"lessonProgress": lessonProgress,
	}

	ctx.JSON(http.StatusOK, response)
}
