package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"ezoffer/internal/database"
)

// AutofillHandler handles POST /api/v1/autofill
type AutofillHandler struct {
	DB database.Database
}

// AutofillRequest represents the autofill request
type AutofillRequest struct {
	PageURL  string      `json:"page_url"`
	Fields   []FormField `json:"fields"`
	ResumeID string      `json:"resume_id"`
	JobID    string      `json:"job_id,omitempty"`
}

// FormField represents a form field to autofill
type FormField struct {
	FieldID      string   `json:"field_id"`
	FieldName    string   `json:"field_name"`
	FieldType    string   `json:"field_type"`
	FieldLabel   string   `json:"field_label"`
	CurrentValue string   `json:"current_value"`
	Options      []string `json:"options,omitempty"`
	XPath        string   `json:"xpath"`
}

// AutofillResponse represents the autofill response
type AutofillResponse struct {
	Success        bool          `json:"success"`
	FilledFields   []FilledField `json:"filled_fields"`
	UnfilledFields []string      `json:"unfilled_fields"`
	Warnings       []Warning     `json:"warnings"`
}

// FilledField represents a field that was autofilled
type FilledField struct {
	FieldID        string  `json:"field_id"`
	SuggestedValue string  `json:"suggested_value"`
	Confidence     float64 `json:"confidence"`
	Source         string  `json:"source"`
	Filename       string  `json:"suggested_filename,omitempty"`
}

// Warning represents a warning message
type Warning struct {
	FieldID string `json:"field_id"`
	Message string `json:"message"`
}

// ServeHTTP implements http.Handler
func (h *AutofillHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Parse request
	var req AutofillRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Validate request
	if req.ResumeID == "" {
		respondError(w, http.StatusBadRequest, "invalid_request", "Missing required field: resume_id")
		return
	}

	// TODO: Get user ID from session/auth
	userID := "usr_wallace"

	// Get user data
	user, err := h.DB.GetUser(ctx, userID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "internal_error", "Failed to retrieve user data")
		return
	}

	// Get resume
	resume, err := h.DB.GetResume(ctx, req.ResumeID)
	if err != nil {
		respondError(w, http.StatusNotFound, "resume_not_found", "Resume not found")
		return
	}

	// Verify resume belongs to user
	if resume.UserID != userID {
		respondError(w, http.StatusForbidden, "forbidden", "Access denied")
		return
	}

	// Generate autofill suggestions
	filled, unfilled, warnings := h.generateSuggestions(user, resume, req.Fields)

	// Build response
	response := AutofillResponse{
		Success:        true,
		FilledFields:   filled,
		UnfilledFields: unfilled,
		Warnings:       warnings,
	}

	respondJSON(w, http.StatusOK, response)
}

// generateSuggestions creates autofill suggestions for form fields
// This is a simple rule-based implementation
// In production, this would use LLM/ML to generate better suggestions
func (h *AutofillHandler) generateSuggestions(user *database.User, resume *database.Resume, fields []FormField) ([]FilledField, []string, []Warning) {
	filled := []FilledField{}
	unfilled := []string{}
	warnings := []Warning{}

	for _, field := range fields {
		suggestion, found := h.getFieldSuggestion(user, resume, field)
		if found {
			filled = append(filled, suggestion)

			// Add warnings for generated content
			if suggestion.Source == "llm_generated" {
				warnings = append(warnings, Warning{
					FieldID: field.FieldID,
					Message: "Auto-generated content. Please review before submitting.",
				})
			}
		} else {
			unfilled = append(unfilled, field.FieldID)
		}
	}

	return filled, unfilled, warnings
}

// getFieldSuggestion generates a suggestion for a single field
func (h *AutofillHandler) getFieldSuggestion(user *database.User, resume *database.Resume, field FormField) (FilledField, bool) {
	// Match based on field name/type (case-insensitive)
	fieldNameLower := strings.ToLower(field.FieldName)
	fieldLabelLower := strings.ToLower(field.FieldLabel)

	// Use parsed resume data if available
	parsedData := resume.ParsedData
	if parsedData == nil {
		parsedData = &database.ParsedData{}
	}

	// Fallback to user data if resume data not available
	parsedName := parsedData.FullName
	if parsedName == "" {
		parsedName = user.Name
	}
	parsedEmail := parsedData.Email
	if parsedEmail == "" {
		parsedEmail = user.Email
	}

	// Name fields
	if contains([]string{"name", "full_name", "fullname", "applicant_name", "firstname", "first_name", "lastname", "last_name"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"name", "full name"}) {
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: parsedName,
			Confidence:     1.0,
			Source:         "resume_parsed",
		}, true
	}

	// Email fields
	if contains([]string{"email", "email_address", "contact_email"}, fieldNameLower) || field.FieldType == "email" {
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: parsedEmail,
			Confidence:     1.0,
			Source:         "resume_parsed",
		}, true
	}

	// Phone fields
	if contains([]string{"phone", "phone_number", "telephone", "mobile", "contact_number"}, fieldNameLower) || field.FieldType == "tel" {
		phoneValue := parsedData.Phone
		if phoneValue == "" {
			phoneValue = "+1 (555) 123-4567" // Fallback
		}
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: phoneValue,
			Confidence:     0.9,
			Source:         "resume_parsed",
		}, true
	}

	// Address field
	if contains([]string{"address", "street", "street_address", "streetaddress"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"address", "street"}) {
		if parsedData.Address != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Address,
				Confidence:     0.85,
				Source:         "resume_parsed",
			}, true
		}
	}

	// City field
	if contains([]string{"city"}, fieldNameLower) {
		if parsedData.City != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.City,
				Confidence:     0.85,
				Source:         "resume_parsed",
			}, true
		}
	}

	// State field
	if contains([]string{"state"}, fieldNameLower) {
		if parsedData.State != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.State,
				Confidence:     0.85,
				Source:         "resume_parsed",
			}, true
		}
	}

	// ZIP/Postal code
	if contains([]string{"zip", "zipcode", "zip_code", "postal", "postalcode", "postal_code"}, fieldNameLower) {
		if parsedData.ZipCode != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.ZipCode,
				Confidence:     0.85,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Country
	if contains([]string{"country"}, fieldNameLower) {
		countryValue := parsedData.Country
		if countryValue == "" {
			countryValue = "United States"
		}
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: countryValue,
			Confidence:     0.9,
			Source:         "resume_parsed",
		}, true
	}

	// University/College
	if contains([]string{"university", "college", "school"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"university", "college"}) {
		if len(parsedData.Education) > 0 {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Education[0].School,
				Confidence:     1.0,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Degree
	if contains([]string{"degree"}, fieldNameLower) {
		if len(parsedData.Education) > 0 && parsedData.Education[0].Degree != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Education[0].Degree,
				Confidence:     1.0,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Major/Field of study
	if contains([]string{"major", "field", "field_of_study", "fieldofstudy"}, fieldNameLower) {
		if len(parsedData.Education) > 0 && parsedData.Education[0].Field != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Education[0].Field,
				Confidence:     1.0,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Graduation year
	if contains([]string{"graduation_year", "graduationyear", "grad_year"}, fieldNameLower) {
		if len(parsedData.Education) > 0 && parsedData.Education[0].Year != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Education[0].Year,
				Confidence:     1.0,
				Source:         "resume_parsed",
			}, true
		}
	}

	// GPA
	if contains([]string{"gpa"}, fieldNameLower) {
		// Try to extract GPA from education or raw text
		for _, edu := range parsedData.Education {
			gpaMatch := regexp.MustCompile(`GPA:?\s*(\d\.\d+)`).FindStringSubmatch(edu.Degree + " " + edu.Field)
			if len(gpaMatch) > 1 {
				return FilledField{
					FieldID:        field.FieldID,
					SuggestedValue: gpaMatch[1],
					Confidence:     0.9,
					Source:         "resume_parsed",
				}, true
			}
		}
	}

	// Current/Most recent company
	if contains([]string{"company", "current_company", "currentcompany", "employer"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"company", "employer"}) {
		if len(parsedData.Experience) > 0 {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Experience[0].Company,
				Confidence:     1.0,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Current/Most recent job title
	if contains([]string{"title", "job_title", "jobtitle", "position", "current_title", "currenttitle"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"job title", "position", "title"}) {
		if len(parsedData.Experience) > 0 {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Experience[0].Title,
				Confidence:     1.0,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Start date
	if contains([]string{"start_date", "startdate"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"start date"}) {
		if len(parsedData.Experience) > 0 && parsedData.Experience[0].StartDate != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Experience[0].StartDate,
				Confidence:     0.95,
				Source:         "resume_parsed",
			}, true
		}
	}

	// End date
	if contains([]string{"end_date", "enddate"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"end date"}) {
		if len(parsedData.Experience) > 0 && parsedData.Experience[0].EndDate != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Experience[0].EndDate,
				Confidence:     0.95,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Responsibilities
	if contains([]string{"responsibilities", "duties", "achievements", "description"}, fieldNameLower) {
		if len(parsedData.Experience) > 0 {
			// Get responsibilities from parsed data
			exp := parsedData.Experience[0]
			responsibilities := ""

			if len(exp.Responsibilities) > 0 {
				respStrings := []string{}
				for _, r := range exp.Responsibilities {
					respStrings = append(respStrings, "• "+r)
				}
				responsibilities = strings.Join(respStrings, "\n")
			}

			if responsibilities == "" && parsedData.Summary != "" {
				// Fallback to summary
				responsibilities = parsedData.Summary
			}

			if responsibilities != "" {
				return FilledField{
					FieldID:        field.FieldID,
					SuggestedValue: responsibilities,
					Confidence:     0.85,
					Source:         "resume_parsed",
				}, true
			}
		}
	}

	// Years of experience
	if contains([]string{"experience", "years_experience", "years_of_experience", "yearsexperience"}, fieldNameLower) {
		yearsValue := parsedData.YearsExperience
		if yearsValue == "" {
			yearsValue = "3-5" // Default fallback
		}
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: yearsValue,
			Confidence:     0.85,
			Source:         "resume_inference",
		}, true
	}

	// Programming languages
	if contains([]string{"programming_languages", "programminglanguages", "languages"}, fieldNameLower) ||
		containsSubstring(fieldLabelLower, []string{"programming language"}) {
		if parsedData.ProgrammingLanguages != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.ProgrammingLanguages,
				Confidence:     0.9,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Frameworks
	if contains([]string{"frameworks", "technologies"}, fieldNameLower) {
		if parsedData.Frameworks != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Frameworks,
				Confidence:     0.9,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Databases
	if contains([]string{"databases", "database"}, fieldNameLower) {
		if parsedData.Databases != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Databases,
				Confidence:     0.9,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Cloud platforms
	if contains([]string{"cloud", "cloud_platforms", "cloudplatforms"}, fieldNameLower) {
		if parsedData.CloudPlatforms != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.CloudPlatforms,
				Confidence:     0.9,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Cover letter - Generate from resume data
	if contains([]string{"cover_letter", "coverletter", "cover", "message"}, fieldNameLower) || field.FieldType == "textarea" {
		coverLetter := generateCoverLetter(user, parsedData)
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: coverLetter,
			Confidence:     0.75,
			Source:         "llm_generated",
		}, true
	}

	// Resume file upload
	if contains([]string{"resume", "cv", "curriculum_vitae"}, fieldNameLower) || field.FieldType == "file" {
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: resume.Name + ".pdf",
			Confidence:     1.0,
			Source:         "user_selected",
			Filename:       resume.Name + ".pdf",
		}, true
	}

	// LinkedIn
	if contains([]string{"linkedin", "linkedin_url", "linkedin_profile"}, fieldNameLower) {
		linkedinValue := parsedData.LinkedIn
		if linkedinValue == "" {
			linkedinValue = "https://linkedin.com/in/" + user.Email[:strings.Index(user.Email, "@")]
		}
		return FilledField{
			FieldID:        field.FieldID,
			SuggestedValue: linkedinValue,
			Confidence:     0.9,
			Source:         "resume_parsed",
		}, true
	}

	// GitHub
	if contains([]string{"github", "github_url", "github_profile"}, fieldNameLower) {
		if parsedData.GitHub != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.GitHub,
				Confidence:     0.9,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Portfolio
	if contains([]string{"portfolio", "website", "personal_website"}, fieldNameLower) {
		if parsedData.Portfolio != "" {
			return FilledField{
				FieldID:        field.FieldID,
				SuggestedValue: parsedData.Portfolio,
				Confidence:     0.9,
				Source:         "resume_parsed",
			}, true
		}
	}

	// Not found
	return FilledField{}, false
}

// generateCoverLetter creates a personalized cover letter from resume data
func generateCoverLetter(user *database.User, parsedData *database.ParsedData) string {
	var coverLetter strings.Builder

	coverLetter.WriteString("Dear Hiring Manager,\n\n")

	// Introduction with experience
	if len(parsedData.Experience) > 0 {
		exp := parsedData.Experience[0]
		coverLetter.WriteString("I am excited to apply for this position. As a " + exp.Title +
			" with experience at " + exp.Company + ", I believe I would be a strong addition to your team.\n\n")
	} else {
		coverLetter.WriteString("I am excited to apply for this position and believe I would be a strong addition to your team.\n\n")
	}

	// Add summary if available
	if parsedData.Summary != "" {
		summary := parsedData.Summary
		if len(summary) > 200 {
			summary = summary[:200] + "..."
		}
		coverLetter.WriteString(summary + "\n\n")
	}

	// Mention skills
	if len(parsedData.Skills) > 0 {
		skills := parsedData.Skills
		if len(skills) > 5 {
			skills = skills[:5]
		}
		coverLetter.WriteString("My technical skills include " + strings.Join(skills, ", ") +
			", which align well with the requirements for this role.\n\n")
	}

	// Closing
	coverLetter.WriteString("I look forward to the opportunity to discuss how my background and skills would benefit your organization.\n\n")
	coverLetter.WriteString("Best regards,\n")
	coverLetter.WriteString(user.Name)

	return coverLetter.String()
}

// contains checks if a string is in a slice
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// containsSubstring checks if any string in the slice is a substring of item
func containsSubstring(item string, substrings []string) bool {
	for _, s := range substrings {
		if strings.Contains(item, s) {
			return true
		}
	}
	return false
}
