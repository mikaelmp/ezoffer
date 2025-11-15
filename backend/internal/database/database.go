package database

import (
	"context"
	"time"
)

// Database defines the interface for database operations
type Database interface {
	// User operations
	GetUser(ctx context.Context, userID string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	CreateUser(ctx context.Context, user *User) error
	UpdateUser(ctx context.Context, user *User) error

	// Session operations
	CreateSession(ctx context.Context, session *Session) error
	GetSession(ctx context.Context, token string) (*Session, error)
	DeleteSession(ctx context.Context, token string) error
	UpdateSessionActivity(ctx context.Context, token string) error

	// Resume operations
	ListResumes(ctx context.Context, userID string) ([]*Resume, error)
	GetResume(ctx context.Context, resumeID string) (*Resume, error)
	CreateResume(ctx context.Context, resume *Resume) error
	UpdateResume(ctx context.Context, resume *Resume) error
	DeleteResume(ctx context.Context, resumeID string) error

	// Job operations
	ListJobs(ctx context.Context, userID string) ([]*Job, error)
	GetJob(ctx context.Context, jobID string) (*Job, error)
	CreateJob(ctx context.Context, job *Job) error
	UpdateJob(ctx context.Context, job *Job) error
	DeleteJob(ctx context.Context, jobID string) error

	// Health check
	Ping(ctx context.Context) error
	Close() error
}

// User represents a user in the system
type User struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	Name           string    `json:"name"`
	Picture        string    `json:"picture"`
	OrganizationID *string   `json:"organization_id,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// Session represents a user session
type Session struct {
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Resume represents a resume document
type Resume struct {
	ID           string      `json:"id"`
	UserID       string      `json:"user_id"`
	Name         string      `json:"name"`
	StoragePath  string      `json:"storage_path,omitempty"`
	ParsedData   *ParsedData `json:"parsed_data,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	LastModified time.Time   `json:"last_modified"`
}

// ParsedData represents extracted resume information
type ParsedData struct {
	FullName             string           `json:"full_name,omitempty"`
	Email                string           `json:"email,omitempty"`
	Phone                string           `json:"phone,omitempty"`
	Address              string           `json:"address,omitempty"`
	City                 string           `json:"city,omitempty"`
	State                string           `json:"state,omitempty"`
	ZipCode              string           `json:"zip_code,omitempty"`
	Country              string           `json:"country,omitempty"`
	LinkedIn             string           `json:"linkedin,omitempty"`
	GitHub               string           `json:"github,omitempty"`
	Portfolio            string           `json:"portfolio,omitempty"`
	Skills               []string         `json:"skills,omitempty"`
	Experience           []WorkExperience `json:"experience,omitempty"`
	Education            []Education      `json:"education,omitempty"`
	Summary              string           `json:"summary,omitempty"`
	ProgrammingLanguages string           `json:"programming_languages,omitempty"`
	Frameworks           string           `json:"frameworks,omitempty"`
	Databases            string           `json:"databases,omitempty"`
	CloudPlatforms       string           `json:"cloud_platforms,omitempty"`
	YearsExperience      string           `json:"years_experience,omitempty"`
	RawText              string           `json:"raw_text,omitempty"`
}

// WorkExperience represents a work experience entry
type WorkExperience struct {
	Company          string   `json:"company"`
	Title            string   `json:"title"`
	StartDate        string   `json:"start_date,omitempty"`
	EndDate          string   `json:"end_date,omitempty"`
	Current          bool     `json:"current,omitempty"`
	Responsibilities []string `json:"responsibilities,omitempty"`
}

// Education represents an education entry
type Education struct {
	School string `json:"school"`
	Degree string `json:"degree,omitempty"`
	Field  string `json:"field,omitempty"`
	Year   string `json:"year,omitempty"`
}

// Job represents a job application
type Job struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Company   string     `json:"company"`
	Position  string     `json:"position"`
	Status    string     `json:"status"` // saved, applied, interviewing, rejected, offered
	SavedAt   *time.Time `json:"saved_at,omitempty"`
	AppliedAt *time.Time `json:"applied_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// Stats represents user statistics
type Stats struct {
	JobsApplied  int `json:"jobs_applied"`
	JobsSaved    int `json:"jobs_saved"`
	ResumesCount int `json:"resumes_count"`
}
