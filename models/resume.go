package models

type Home struct {
	Name           string `json:"name"`
	Subtitle       string `json:"subtitle"`
	Slogan         string `json:"slogan"`
	ResumeDownload string `json:"resume_download"`
	Email          string `json:"email"`
	Github         string `json:"github"`
}

type About struct {
	Text                string   `json:"text"`
	TechnicalHighlights []string `json:"technical_highlights"` // desktop, web, mobile, mac
	WorkEthic           string   `json:"work_ethic"`
}

type Journey struct {
	Type        string `json:"type"` // contract, full-time, etc.
	Title       string `json:"title"`
	Company     string `json:"company"`
	DateRange   string `json:"date_range"`
	Description string `json:"description"`
}

type Project struct {
	Title       string   `json:"title"`
	Description string   `json:"description"`
	ImageURL    string   `json:"image_url"`
	Link        string   `json:"link"`
	Tags        []string `json:"tags"`
}

type Contact struct {
	Email    string `json:"email"`
	Whatsapp string `json:"whatsapp"`
	Location string `json:"location"`
}

type Footer struct {
	Copywrite string `json:"copywrite"`
	Github    string `json:"github"`
	LinkedIn  string `json:"linkedin"`
}

type ResumeData struct {
	Home     Home      `json:"home"`
	About    About     `json:"about"`
	Journey  []Journey `json:"journey"`
	Projects []Project `json:"projects"`
	Contact  Contact   `json:"contact"`
	Footer   Footer    `json:"footer"`
}

type ResumeRecord struct {
	ID        string `json:"id,omitempty"`
	UserID    string `json:"user_id,omitempty"`
	
	// Flattened fields matching DB columns
	Name           string `json:"name,omitempty"`
	Subtitle       string `json:"subtitle,omitempty"`
	Slogan         string `json:"slogan,omitempty"`
	ResumeDownload string `json:"resume_download,omitempty"`
	Email          string `json:"email,omitempty"`
	Github         string `json:"github,omitempty"`
	
	AboutText           string   `json:"about_text,omitempty"`
	TechnicalHighlights []string `json:"technical_highlights,omitempty"`
	WorkEthic           string   `json:"work_ethic,omitempty"`
	
	ContactEmail string `json:"contact_email,omitempty"`
	Whatsapp     string `json:"whatsapp,omitempty"`
	Location     string `json:"location,omitempty"`
	
	Copywrite     string `json:"copywrite,omitempty"`
	FooterGithub  string `json:"footer_github,omitempty"`
	Linkedin      string `json:"linkedin,omitempty"`

	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

type JourneyRecord struct {
	ID           string `json:"id,omitempty"`
	ResumeID     string `json:"resume_id,omitempty"`
	Type         string `json:"type"`
	Title        string `json:"title"`
	Company      string `json:"company"`
	DateRange    string `json:"date_range"`
	Description  string `json:"description"`
	DisplayOrder int    `json:"display_order"`
}

type ProjectRecord struct {
	ID           string   `json:"id,omitempty"`
	ResumeID     string   `json:"resume_id,omitempty"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	ImageURL     string   `json:"image_url"`
	Link         string   `json:"link"`
	Tags         []string `json:"tags"`
	DisplayOrder int      `json:"display_order"`
}
