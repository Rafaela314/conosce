# Training Platform

A comprehensive training platform built with Go and Gin framework, featuring course management, user enrollment, progress tracking, and more.

## Features

- **User Management**: Create and manage users with different roles (student, instructor, admin)
- **Course Management**: Create, update, and delete courses with detailed information
- **Lesson Management**: Organize course content into structured lessons
- **Enrollment System**: Allow students to enroll in courses
- **Progress Tracking**: Monitor student progress through lessons and courses
- **RESTful API**: Clean and intuitive API endpoints
- **Authentication**: Basic authentication middleware (ready for JWT implementation)

## Prerequisites

- Go 1.20 or higher
- SQLite3 (for development)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd conosce
```

2. Install dependencies:
```bash
go mod tidy
```

3. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## Project Structure

```
conosce/
├── api/           # API handlers and routes
│   ├── server.go  # Server setup and routing
│   ├── user.go    # User management
│   ├── course.go  # Course management
│   ├── lesson.go  # Lesson management
│   ├── enrollment.go # Enrollment and progress
│   ├── models.go  # Data models
│   └── middleware.go # Authentication middleware
├── config/        # Configuration management
│   └── config.go
├── database/      # Database layer
│   └── database.go
├── main.go        # Application entry point
├── go.mod         # Go module file
└── README.md      # This file
```

## API Endpoints

### Users
- `POST /users` - Create a new user
- `GET /users` - Get all users (to be implemented)

### Courses
- `POST /courses` - Create a new course
- `GET /courses` - Get all courses
- `GET /courses/:id` - Get a specific course
- `PUT /courses/:id` - Update a course
- `DELETE /courses/:id` - Delete a course

### Lessons
- `POST /lessons` - Create a new lesson
- `GET /courses/:courseId/lessons` - Get lessons for a course
- `GET /lessons/:id` - Get a specific lesson
- `PUT /lessons/:id` - Update a lesson
- `DELETE /lessons/:id` - Delete a lesson

### Enrollments
- `POST /enroll` - Enroll in a course
- `GET /enrollments` - Get user enrollments
- `GET /courses/:courseId/progress` - Get course progress

### Progress
- `POST /progress` - Update lesson progress

## Usage Examples

### Create a User
```bash
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{
    "email": "student@example.com",
    "name": "John Doe",
    "role": "student"
  }'
```

### Create a Course
```bash
curl -X POST http://localhost:8080/courses \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Go Programming Basics",
    "description": "Learn the fundamentals of Go programming",
    "price": 49.99,
    "duration": 120,
    "level": "beginner",
    "category": "programming"
  }'
```

### Create a Lesson
```bash
curl -X POST http://localhost:8080/lessons \
  -H "Content-Type: application/json" \
  -d '{
    "course_id": 1,
    "title": "Introduction to Go",
    "content": "Go is a statically typed, compiled programming language...",
    "duration": 15,
    "order": 1
  }'
```

### Enroll in a Course
```bash
curl -X POST http://localhost:8080/enroll \
  -H "Content-Type: application/json" \
  -d '{
    "course_id": 1
  }'
```

### Update Progress
```bash
curl -X POST http://localhost:8080/progress \
  -H "Content-Type: application/json" \
  -d '{
    "lesson_id": 1,
    "completed": true
  }'
```

## Configuration

The application can be configured using environment variables:

- `SERVER_PORT` - Server port (default: 8080)
- `SERVER_HOST` - Server host (default: 0.0.0.0)
- `DB_HOST` - Database host (default: localhost)
- `DB_PORT` - Database port (default: 5432)
- `DB_USER` - Database user (default: postgres)
- `DB_PASSWORD` - Database password
- `DB_NAME` - Database name (default: training_platform)
- `JWT_SECRET_KEY` - JWT secret key (default: your-secret-key)

## Development

### Adding New Features
1. Create new models in `api/models.go`
2. Add handlers in appropriate files
3. Update routes in `api/server.go`
4. Add tests for new functionality

### Database Migrations
The application automatically creates required tables on startup. For production, consider using a proper migration tool.

## Future Enhancements

- [ ] JWT-based authentication
- [ ] PostgreSQL support
- [ ] File upload for course materials
- [ ] Video streaming integration
- [ ] Payment processing
- [ ] Email notifications
- [ ] Admin dashboard
- [ ] Analytics and reporting
- [ ] Mobile app support

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

For AI-assisted work, see [AGENTS.md](AGENTS.md) and use the **Agent task** issue template.

## License

This project is licensed under the MIT License.

## Support

For support and questions, please open an issue on GitHub. 