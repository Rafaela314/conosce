package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

var courses []Course
var nextCourseID int64 = 1

func (server *Server) createCourse(ctx *gin.Context) {
	var req createCourseRequest

	err := ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	// TODO: Get instructor ID from authenticated user context
	instructorID := int64(1) // Placeholder

	course := Course{
		ID:          nextCourseID,
		Title:       req.Title,
		Description: req.Description,
		Instructor:  instructorID,
		Price:       req.Price,
		Duration:    req.Duration,
		Level:       req.Level,
		Category:    req.Category,
		ImageURL:    req.ImageURL,
		Published:   false, // Default to unpublished
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	courses = append(courses, course)
	nextCourseID++

	ctx.JSON(http.StatusCreated, course)
}

func (server *Server) getCourses(ctx *gin.Context) {
	// TODO: Add filtering, pagination, and search
	ctx.JSON(http.StatusOK, courses)
}

func (server *Server) getCourse(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	for _, course := range courses {
		if course.ID == id {
			ctx.JSON(http.StatusOK, course)
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
}

func (server *Server) updateCourse(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	var req createCourseRequest
	err = ctx.ShouldBindJSON(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	for i, course := range courses {
		if course.ID == id {
			courses[i].Title = req.Title
			courses[i].Description = req.Description
			courses[i].Price = req.Price
			courses[i].Duration = req.Duration
			courses[i].Level = req.Level
			courses[i].Category = req.Category
			courses[i].ImageURL = req.ImageURL
			courses[i].UpdatedAt = time.Now()

			ctx.JSON(http.StatusOK, courses[i])
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
}

func (server *Server) deleteCourse(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, errorResponse(err))
		return
	}

	for i, course := range courses {
		if course.ID == id {
			courses = append(courses[:i], courses[i+1:]...)
			ctx.JSON(http.StatusOK, gin.H{"message": "Course deleted successfully"})
			return
		}
	}

	ctx.JSON(http.StatusNotFound, gin.H{"error": "Course not found"})
}
