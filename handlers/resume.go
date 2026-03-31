package handlers

import (
	"fmt"
	"go-resume/config"
	"go-resume/models"
	"net/http"
	"time"

	"go-resume/utils"

	"github.com/gin-gonic/gin"
)

// GetResume serves the resume data
func GetResume(c *gin.Context) {
	var results []models.ResumeRecord

	// Try to fetch from Supabase
	// We limit to 1 since this is a personal website
	// We order by updated_at descending to get the latest resume (in case of multiple)
	err := config.Client.DB.From("resumes").Select("*").Limit(1).Execute(&results)
	// err := config.Client.DB.From("resumes").Select("*").Order("updated_at", &supabase.OrderOptions{Ascending: false}).Limit(1).Execute(&results)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch resume data: " + err.Error()})
		return
	}

	if len(results) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "No resume data found"})
		return
	}

	resume := results[0]

	// Fetch Journey and Projects in parallel using goroutines for better performance
	journeyChan := make(chan []models.JourneyRecord)
	projectChan := make(chan []models.ProjectRecord)
	errChan := make(chan error, 2)

	go func() {
		var journeys []models.JourneyRecord
		err := config.Client.DB.From("journey").Select("*").Eq("resume_id", resume.ID).Execute(&journeys)
		if err != nil {
			errChan <- fmt.Errorf("error fetching journey: %w", err)
			return
		}
		journeyChan <- journeys
	}()

	go func() {
		var projects []models.ProjectRecord
		err := config.Client.DB.From("projects").Select("*").Eq("resume_id", resume.ID).Execute(&projects)
		if err != nil {
			errChan <- fmt.Errorf("error fetching projects: %w", err)
			return
		}
		projectChan <- projects
	}()

	// Collect results with timeout
	var journeys []models.JourneyRecord
	var projects []models.ProjectRecord

	for i := 0; i < 2; i++ {
		select {
		case j := <-journeyChan:
			journeys = j
		case p := <-projectChan:
			projects = p
		case err := <-errChan:
			fmt.Println(err) // Log error but continue
		case <-time.After(5 * time.Second):
			fmt.Println("Timeout fetching related data")
		}
	}

	// Map to ResumeData
	responseData := models.ResumeData{
		Home: models.Home{
			Name:           resume.Name,
			Subtitle:       resume.Subtitle,
			Slogan:         resume.Slogan,
			ResumeDownload: resume.ResumeDownload,
			Email:          resume.Email,
			Github:         resume.Github,
		},
		About: models.About{
			Text:                resume.AboutText,
			TechnicalHighlights: resume.TechnicalHighlights,
			WorkEthic:           resume.WorkEthic,
		},
		Contact: models.Contact{
			Email:    resume.ContactEmail,
			Whatsapp: resume.Whatsapp,
			Location: resume.Location,
		},
		Footer: models.Footer{
			Copywrite: resume.Copywrite,
			Github:    resume.FooterGithub,
			LinkedIn:  resume.Linkedin,
		},
	}

	// Map Journeys
	responseData.Journey = make([]models.Journey, len(journeys))
	for i, j := range journeys {
		responseData.Journey[i] = models.Journey{
			Type:        j.Type,
			Title:       j.Title,
			Company:     j.Company,
			DateRange:   j.DateRange,
			Description: j.Description,
		}
	}

	// Map Projects
	responseData.Projects = make([]models.Project, len(projects))
	for i, p := range projects {
		responseData.Projects[i] = models.Project{
			Title:       p.Title,
			Description: p.Description,
			ImageURL:    p.ImageURL,
			Link:        p.Link,
			Tags:        p.Tags,
		}
	}

	c.JSON(http.StatusOK, responseData)
}

// UpdateResume updates the resume data
func UpdateResume(c *gin.Context) {
	// Get user ID from context (set by auth middleware)
	userID, exists := c.Get("user_id")
	if !exists || userID == "" {
		fmt.Println("❌ No user_id in context - auth middleware may be misconfigured")
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized - please login again"})
		return
	}

	userIDStr := userID.(string)
	fmt.Printf("✅ User authenticated: %s\n", userIDStr)

	// Bind JSON data
	var data models.ResumeData
	if err := c.ShouldBindJSON(&data); err != nil {
		fmt.Printf("❌ Error binding JSON: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format: " + err.Error()})
		return
	}

	fmt.Printf("📦 Received payload: Home.Name=%s, Journeys=%d, Projects=%d\n",
		data.Home.Name, len(data.Journey), len(data.Projects))

	// Validate required fields
	if data.Home.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Home name is required"})
		return
	}

	// Prepare ResumeRecord (Main Table)
	resumeRecord := models.ResumeRecord{
		UserID: userIDStr,

		Name:           data.Home.Name,
		Subtitle:       data.Home.Subtitle,
		Slogan:         data.Home.Slogan,
		ResumeDownload: data.Home.ResumeDownload,
		Email:          data.Home.Email,
		Github:         data.Home.Github,

		AboutText:           data.About.Text,
		TechnicalHighlights: data.About.TechnicalHighlights,
		WorkEthic:           data.About.WorkEthic,

		ContactEmail: data.Contact.Email,
		Whatsapp:     data.Contact.Whatsapp,
		Location:     data.Contact.Location,

		Copywrite:    data.Footer.Copywrite,
		FooterGithub: data.Footer.Github,
		Linkedin:     data.Footer.LinkedIn,

		UpdatedAt: time.Now().Format(time.RFC3339),
	}

	// Check if resume exists for this user
	var existing []models.ResumeRecord
	err := config.AdminClient.DB.From("resumes").
		Select("id").
		Eq("user_id", userIDStr).
		Execute(&existing)

	if err != nil {
		fmt.Printf("❌ Error checking existence: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error checking resume"})
		return
	}

	var resumeID string
	var operation string

	if len(existing) > 0 {
		// Update existing
		resumeID = existing[0].ID
		operation = "update"
		fmt.Printf("🔄 Updating existing resume ID: %s\n", resumeID)

		// Update main table (don't update UserID)
		var updated []models.ResumeRecord
		err = config.AdminClient.DB.From("resumes").
			Update(resumeRecord).
			Eq("id", resumeID).
			Execute(&updated)

		if err != nil {
			fmt.Printf("❌ Error updating resume: %v\n", err)
			utils.ShowNativeAlert("Error", "Failed to update resume: "+err.Error(), true)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update resume"})
			return
		}

		fmt.Printf("✅ Resume main record updated\n")

		// Delete existing sub-records
		if err := deleteRelatedRecords(resumeID); err != nil {
			fmt.Printf("⚠️ Warning deleting related records: %v\n", err)
			// Continue anyway - we'll try to insert new ones
		}

	} else {
		// Insert new
		operation = "insert"
		fmt.Println("➕ Inserting new resume")

		var inserted []models.ResumeRecord
		err = config.AdminClient.DB.From("resumes").
			Insert(resumeRecord).
			Execute(&inserted)

		if err != nil {
			fmt.Printf("❌ Error inserting resume: %v\n", err)
			utils.ShowNativeAlert("Error", "Failed to create resume: "+err.Error(), true)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create resume"})
			return
		}

		if len(inserted) == 0 {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve new resume ID"})
			return
		}

		resumeID = inserted[0].ID
		fmt.Printf("✅ New resume created with ID: %s\n", resumeID)
	}

	// Insert Journeys
	if err := insertJourneys(resumeID, data.Journey); err != nil {
		fmt.Printf("⚠️ Warning inserting journeys: %v\n", err)
		// Continue - partial success is better than failure
	}

	// Insert Projects
	if err := insertProjects(resumeID, data.Projects); err != nil {
		fmt.Printf("⚠️ Warning inserting projects: %v\n", err)
		// Continue - partial success is better than failure
	}

	fmt.Printf("✅ Resume %s completed successfully for user %s\n", operation, userIDStr)
	utils.ShowNativeAlert("Success", "Resume updated successfully!", false)
	c.JSON(http.StatusOK, gin.H{
		"message": "Resume updated successfully",
		"id":      resumeID,
	})
}

// Helper function to delete related records
func deleteRelatedRecords(resumeID string) error {
	var deleted interface{}

	// Delete journeys
	err := config.AdminClient.DB.From("journey").
		Delete().
		Eq("resume_id", resumeID).
		Execute(&deleted)
	if err != nil {
		return fmt.Errorf("error deleting journeys: %w", err)
	}

	// Delete projects
	err = config.AdminClient.DB.From("projects").
		Delete().
		Eq("resume_id", resumeID).
		Execute(&deleted)
	if err != nil {
		return fmt.Errorf("error deleting projects: %w", err)
	}

	return nil
}

// Helper function to insert journeys
func insertJourneys(resumeID string, journeys []models.Journey) error {
	if len(journeys) == 0 {
		fmt.Println("📭 No journeys to insert")
		return nil
	}

	var journeyRecords []models.JourneyRecord
	for i, j := range journeys {
		journeyRecords = append(journeyRecords, models.JourneyRecord{
			ResumeID:     resumeID,
			Type:         j.Type,
			Title:        j.Title,
			Company:      j.Company,
			DateRange:    j.DateRange,
			Description:  j.Description,
			DisplayOrder: i,
		})
	}

	var insertedJ []interface{}
	err := config.AdminClient.DB.From("journey").
		Insert(journeyRecords).
		Execute(&insertedJ)

	if err != nil {
		return fmt.Errorf("failed to insert journeys: %w", err)
	}

	fmt.Printf("✅ Inserted %d journeys\n", len(journeyRecords))
	return nil
}

// Helper function to insert projects
func insertProjects(resumeID string, projects []models.Project) error {
	if len(projects) == 0 {
		fmt.Println("📭 No projects to insert")
		return nil
	}

	var projectRecords []models.ProjectRecord
	for i, p := range projects {
		projectRecords = append(projectRecords, models.ProjectRecord{
			ResumeID:     resumeID,
			Title:        p.Title,
			Description:  p.Description,
			ImageURL:     p.ImageURL,
			Link:         p.Link,
			Tags:         p.Tags,
			DisplayOrder: i,
		})
	}

	var insertedP []interface{}
	err := config.AdminClient.DB.From("projects").
		Insert(projectRecords).
		Execute(&insertedP)

	if err != nil {
		return fmt.Errorf("failed to insert projects: %w", err)
	}

	fmt.Printf("✅ Inserted %d projects\n", len(projectRecords))
	return nil
}

// AdminDashboard serves the admin dashboard HTML
func AdminDashboard(c *gin.Context) {
	c.File("./public/admin.html")
}
