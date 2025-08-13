package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var lessons []Lesson
var nextLessonID int64 = 1

func (server *Server) createLesson(ctx *gin.Context) {
	var req createLessonRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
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

	lesson := Lesson{
		ID:        nextLessonID,
		CourseID:  req.CourseID,
		Title:     req.Title,
		Content:   req.Content,
		VideoURL:  req.VideoURL,
		Duration:  req.Duration,
		Order:     req.Order,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	lessons = append(lessons, lesson)
	nextLessonID++

	ctx.JSON(http.StatusCreated, lesson)
}

func (server *Server) getLessonsByCourse(ctx *gin.Context) {
	courseIDStr := ctx.Param("courseId")
	courseID, err := strconv.ParseInt(courseIDStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	var courseLessons []Lesson
	for _, lesson := range lessons {
		if lesson.CourseID == courseID {
			courseLessons = append(courseLessons, lesson)
		}
	}

	ctx.JSON(http.StatusOK, courseLessons)
}

func (server *Server) getLesson(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	for _, lesson := range lessons {
		if lesson.ID == id {
			ctx.JSON(http.StatusOK, lesson)
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
}

func (server *Server) updateLesson(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	var req createLessonRequest
	err = ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	for i, lesson := range lessons {
		if lesson.ID == id {
			lessons[i].Title = req.Title
			lessons[i].Content = req.Content
			lessons[i].VideoURL = req.VideoURL
			lessons[i].Duration = req.Duration
			lessons[i].Order = req.Order
			lessons[i].UpdatedAt = time.Now()

			ctx.JSON(http.StatusOK, lessons[i])
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
}

func (server *Server) deleteLesson(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	for i, lesson := range lessons {
		if lesson.ID == id {
			lessons = append(lessons[:i], lessons[i+1:]...)
			ctx.JSON(http.StatusOK, gin.H{"message": "Lesson deleted successfully"})
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{"error": "Lesson not found"})
}
