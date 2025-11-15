package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"
)

// MockDB implements Database interface using JSON file storage
type MockDB struct {
	dataPath string
	mu       sync.RWMutex
	data     *MockData
}

// MockData holds all mock database data
type MockData struct {
	Users    map[string]*User    `json:"users"`
	Sessions map[string]*Session `json:"sessions"`
	Resumes  map[string]*Resume  `json:"resumes"`
	Jobs     map[string]*Job     `json:"jobs"`
}

// NewMockDB creates a new mock database
func NewMockDB(dataPath string) (*MockDB, error) {
	db := &MockDB{
		dataPath: dataPath,
		data: &MockData{
			Users:    make(map[string]*User),
			Sessions: make(map[string]*Session),
			Resumes:  make(map[string]*Resume),
			Jobs:     make(map[string]*Job),
		},
	}

	// Load data from file if exists
	if err := db.load(); err != nil {
		// If file doesn't exist, seed with default data
		if os.IsNotExist(err) {
			db.seedData()
			if err := db.save(); err != nil {
				return nil, fmt.Errorf("failed to save seed data: %w", err)
			}
		} else {
			return nil, fmt.Errorf("failed to load data: %w", err)
		}
	}

	return db, nil
}

// load reads data from JSON file
func (m *MockDB) load() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	data, err := os.ReadFile(m.dataPath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, m.data)
}

// save writes data to JSON file
func (m *MockDB) save() error {
	// Note: Caller must hold the lock
	data, err := json.MarshalIndent(m.data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(m.dataPath, data, 0644)
}

// seedData populates the database with initial test data
func (m *MockDB) seedData() {
	now := time.Now()

	// Create test users
	wallace := &User{
		ID:        "usr_wallace",
		Email:     "wallace@example.com",
		Name:      "Wallace",
		Picture:   "https://lh3.googleusercontent.com/wallace",
		CreatedAt: now.AddDate(0, -2, 0),
		UpdatedAt: now.AddDate(0, -2, 0),
	}

	john := &User{
		ID:        "usr_john",
		Email:     "john@example.com",
		Name:      "John Doe",
		Picture:   "https://lh3.googleusercontent.com/john",
		CreatedAt: now.AddDate(0, -1, 0),
		UpdatedAt: now.AddDate(0, -1, 0),
	}

	jane := &User{
		ID:        "usr_jane",
		Email:     "jane@example.com",
		Name:      "Jane Smith",
		Picture:   "https://lh3.googleusercontent.com/jane",
		CreatedAt: now.AddDate(0, -3, 0),
		UpdatedAt: now.AddDate(0, -3, 0),
	}

	m.data.Users[wallace.ID] = wallace
	m.data.Users[john.ID] = john
	m.data.Users[jane.ID] = jane

	// Create test resumes for Wallace
	m.data.Resumes["res_001"] = &Resume{
		ID:           "res_001",
		UserID:       "usr_wallace",
		Name:         "Software Engineer Resume",
		StoragePath:  "/storage/resumes/wallace_swe.pdf",
		CreatedAt:    now.AddDate(0, -1, -20),
		LastModified: now.AddDate(0, 0, -5),
	}

	m.data.Resumes["res_002"] = &Resume{
		ID:           "res_002",
		UserID:       "usr_wallace",
		Name:         "Data Scientist Resume",
		StoragePath:  "/storage/resumes/wallace_ds.pdf",
		CreatedAt:    now.AddDate(0, -1, -15),
		LastModified: now.AddDate(0, -1, -15),
	}

	m.data.Resumes["res_003"] = &Resume{
		ID:           "res_003",
		UserID:       "usr_wallace",
		Name:         "Product Manager Resume",
		StoragePath:  "/storage/resumes/wallace_pm.pdf",
		CreatedAt:    now.AddDate(0, 0, -30),
		LastModified: now.AddDate(0, 0, -30),
	}

	// Create test jobs for Wallace
	appliedAt := now.AddDate(0, 0, -1)
	m.data.Jobs["job_101"] = &Job{
		ID:        "job_101",
		UserID:    "usr_wallace",
		Company:   "Google",
		Position:  "Software Engineer",
		Status:    "applied",
		AppliedAt: &appliedAt,
		CreatedAt: now.AddDate(0, 0, -1),
		UpdatedAt: now.AddDate(0, 0, -1),
	}

	savedAt := now.AddDate(0, 0, -2)
	m.data.Jobs["job_102"] = &Job{
		ID:        "job_102",
		UserID:    "usr_wallace",
		Company:   "Meta",
		Position:  "Backend Engineer",
		Status:    "saved",
		SavedAt:   &savedAt,
		CreatedAt: now.AddDate(0, 0, -2),
		UpdatedAt: now.AddDate(0, 0, -2),
	}

	appliedAt2 := now.AddDate(0, 0, -3)
	m.data.Jobs["job_103"] = &Job{
		ID:        "job_103",
		UserID:    "usr_wallace",
		Company:   "Amazon",
		Position:  "Senior Software Engineer",
		Status:    "applied",
		AppliedAt: &appliedAt2,
		CreatedAt: now.AddDate(0, 0, -3),
		UpdatedAt: now.AddDate(0, 0, -3),
	}

	// Add more jobs for stats
	for i := 1; i <= 9; i++ {
		applied := now.AddDate(0, 0, -i-3)
		m.data.Jobs[fmt.Sprintf("job_%d", 103+i)] = &Job{
			ID:        fmt.Sprintf("job_%d", 103+i),
			UserID:    "usr_wallace",
			Company:   fmt.Sprintf("Company %d", i),
			Position:  "Software Engineer",
			Status:    "applied",
			AppliedAt: &applied,
			CreatedAt: now.AddDate(0, 0, -i-3),
			UpdatedAt: now.AddDate(0, 0, -i-3),
		}
	}

	for i := 1; i <= 3; i++ {
		saved := now.AddDate(0, 0, -i-12)
		m.data.Jobs[fmt.Sprintf("job_saved_%d", i)] = &Job{
			ID:        fmt.Sprintf("job_saved_%d", i),
			UserID:    "usr_wallace",
			Company:   fmt.Sprintf("Startup %d", i),
			Position:  "Full Stack Engineer",
			Status:    "saved",
			SavedAt:   &saved,
			CreatedAt: now.AddDate(0, 0, -i-12),
			UpdatedAt: now.AddDate(0, 0, -i-12),
		}
	}
}

// User operations
func (m *MockDB) GetUser(ctx context.Context, userID string) (*User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, exists := m.data.Users[userID]
	if !exists {
		return nil, errors.New("user not found")
	}

	return user, nil
}

func (m *MockDB) GetUserByEmail(ctx context.Context, email string) (*User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, user := range m.data.Users {
		if user.Email == email {
			return user, nil
		}
	}

	return nil, errors.New("user not found")
}

func (m *MockDB) CreateUser(ctx context.Context, user *User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	m.data.Users[user.ID] = user

	return m.save()
}

func (m *MockDB) UpdateUser(ctx context.Context, user *User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.data.Users[user.ID]; !exists {
		return errors.New("user not found")
	}

	user.UpdatedAt = time.Now()
	m.data.Users[user.ID] = user

	return m.save()
}

// Session operations
func (m *MockDB) CreateSession(ctx context.Context, session *Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session.CreatedAt = time.Now()
	session.UpdatedAt = time.Now()
	m.data.Sessions[session.Token] = session

	return m.save()
}

func (m *MockDB) GetSession(ctx context.Context, token string) (*Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	session, exists := m.data.Sessions[token]
	if !exists {
		return nil, errors.New("session not found")
	}

	// Check if session is expired
	if time.Now().After(session.ExpiresAt) {
		return nil, errors.New("session expired")
	}

	return session, nil
}

func (m *MockDB) DeleteSession(ctx context.Context, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.data.Sessions, token)
	return m.save()
}

func (m *MockDB) UpdateSessionActivity(ctx context.Context, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	session, exists := m.data.Sessions[token]
	if !exists {
		return errors.New("session not found")
	}

	session.UpdatedAt = time.Now()
	// Extend expiration (sliding window)
	session.ExpiresAt = time.Now().Add(7 * 24 * time.Hour)

	return m.save()
}

// Resume operations
func (m *MockDB) ListResumes(ctx context.Context, userID string) ([]*Resume, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var resumes []*Resume
	for _, resume := range m.data.Resumes {
		if resume.UserID == userID {
			resumes = append(resumes, resume)
		}
	}

	return resumes, nil
}

func (m *MockDB) GetResume(ctx context.Context, resumeID string) (*Resume, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	resume, exists := m.data.Resumes[resumeID]
	if !exists {
		return nil, errors.New("resume not found")
	}

	return resume, nil
}

func (m *MockDB) CreateResume(ctx context.Context, resume *Resume) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	resume.CreatedAt = time.Now()
	resume.LastModified = time.Now()
	m.data.Resumes[resume.ID] = resume

	return m.save()
}

func (m *MockDB) UpdateResume(ctx context.Context, resume *Resume) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.data.Resumes[resume.ID]; !exists {
		return errors.New("resume not found")
	}

	resume.LastModified = time.Now()
	m.data.Resumes[resume.ID] = resume

	return m.save()
}

func (m *MockDB) DeleteResume(ctx context.Context, resumeID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.data.Resumes, resumeID)
	return m.save()
}

// Job operations
func (m *MockDB) ListJobs(ctx context.Context, userID string) ([]*Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var jobs []*Job
	for _, job := range m.data.Jobs {
		if job.UserID == userID {
			jobs = append(jobs, job)
		}
	}

	return jobs, nil
}

func (m *MockDB) GetJob(ctx context.Context, jobID string) (*Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	job, exists := m.data.Jobs[jobID]
	if !exists {
		return nil, errors.New("job not found")
	}

	return job, nil
}

func (m *MockDB) CreateJob(ctx context.Context, job *Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	job.CreatedAt = time.Now()
	job.UpdatedAt = time.Now()
	m.data.Jobs[job.ID] = job

	return m.save()
}

func (m *MockDB) UpdateJob(ctx context.Context, job *Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.data.Jobs[job.ID]; !exists {
		return errors.New("job not found")
	}

	job.UpdatedAt = time.Now()
	m.data.Jobs[job.ID] = job

	return m.save()
}

func (m *MockDB) DeleteJob(ctx context.Context, jobID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.data.Jobs, jobID)
	return m.save()
}

// Health check
func (m *MockDB) Ping(ctx context.Context) error {
	return nil
}

func (m *MockDB) Close() error {
	return m.save()
}
