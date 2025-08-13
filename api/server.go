package api

import "github.com/gin-gonic/gin"

// Server serves HTTP requests for the api service
type Server struct {
	router *gin.Engine
}

// NewServer creates a new HTTP server and setup routing
func NewServer() *Server {

	server := &Server{}

	router := gin.Default()

	// User routes
	router.POST("/users", server.createUser)

	// Course routes
	router.POST("/courses", server.createCourse)
	router.GET("/courses", server.getCourses)
	router.GET("/courses/:id", server.getCourse)
	router.PUT("/courses/:id", server.updateCourse)
	router.DELETE("/courses/:id", server.deleteCourse)

	// Lesson routes
	router.POST("/lessons", server.createLesson)
	router.GET("/courses/:courseId/lessons", server.getLessonsByCourse)
	router.GET("/lessons/:id", server.getLesson)
	router.PUT("/lessons/:id", server.updateLesson)
	router.DELETE("/lessons/:id", server.deleteLesson)

	// Enrollment routes
	router.POST("/enroll", server.enrollInCourse)
	router.GET("/enrollments", server.getUserEnrollments)
	router.GET("/courses/:courseId/progress", server.getCourseProgress)

	// Progress routes
	router.POST("/progress", server.updateProgress)

	server.router = router
	return server

}

func (server *Server) Start(address string) error {
	return server.router.Run(address)
}

func errorResponse(err error) gin.H {
	return gin.H{"error": err.Error()}
}
