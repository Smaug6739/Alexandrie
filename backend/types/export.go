package types

import "time"

// ExportStatus represents the current state of an export job
type ExportStatus string

const (
	ExportStatusPending    ExportStatus = "pending"
	ExportStatusProcessing ExportStatus = "processing"
	ExportStatusCompleted  ExportStatus = "completed"
	ExportStatusFailed     ExportStatus = "failed"
)

// ExportFormat is the output format of an export job
type ExportFormat string

const (
	ExportFormatMarkdown ExportFormat = "markdown"
)

// IsValid reports whether the format is supported
func (f ExportFormat) IsValid() bool {
	return f == ExportFormatMarkdown
}

// ExportOptions defines how the export archive is built
type ExportOptions struct {
	Format             ExportFormat `json:"format"`
	IncludeFrontMatter bool         `json:"include_front_matter"` // Prepend YAML front-matter (title, description, tags, dates)
	IncludeAttachments bool         `json:"include_attachments"`  // Copy uploaded files into _attachments/ and rewrite links to relative paths
}

// ExportStats contains statistics about the export contents
type ExportStats struct {
	TotalFolders     int           `json:"total_folders"`
	TotalDocuments   int           `json:"total_documents"`
	TotalAttachments int           `json:"total_attachments"`
	TotalSize        int64         `json:"total_size_bytes"`
	SkippedFiles     []SkippedFile `json:"skipped_files,omitempty"`
}

// ExportJob represents an ongoing or completed export job
type ExportJob struct {
	ID          string        `json:"id"`
	UserID      Snowflake     `json:"user_id"`
	Status      ExportStatus  `json:"status"`
	Options     ExportOptions `json:"options"`
	Progress    int           `json:"progress"` // 0-100
	Message     string        `json:"message"`
	Stats       ExportStats   `json:"stats"`
	DownloadURL string        `json:"download_url,omitempty"`
	Error       string        `json:"error,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	ExpiresAt   time.Time     `json:"expires_at,omitempty"`
}
