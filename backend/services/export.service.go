package services

import (
	"alexandrie/repositories"
	"alexandrie/types"
	"alexandrie/utils"
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/minio/minio-go/v7"
)

const (
	exportExpiryHours = 24
	// Smallest part size S3 accepts: bounds the memory used while streaming the archive.
	exportUploadPartSize = 5 * 1024 * 1024
)

// ExportService builds downloadable archives of a user's documents (Markdown files in a folder tree).
type ExportService interface {
	CreateExportAsync(userId types.Snowflake, options types.ExportOptions, minioClient *minio.Client, signerClient *minio.Client) (string, error)
	GetExportStatus(userId types.Snowflake, jobId string) (*types.ExportJob, error)
	CancelExport(userId types.Snowflake, jobId string) error
}

type exportService struct {
	nodeRepo repositories.NodeRepository
	jobs     map[string]*types.ExportJob
	cancel   map[string]context.CancelFunc
	mu       sync.RWMutex
	seq      atomic.Uint64
}

func NewExportService(nodeRepo repositories.NodeRepository) ExportService {
	return &exportService{
		nodeRepo: nodeRepo,
		jobs:     make(map[string]*types.ExportJob),
		cancel:   make(map[string]context.CancelFunc),
	}
}

func exportObjectName(userId types.Snowflake, runSeq uint64, createdAt time.Time) string {
	return fmt.Sprintf("%d/export-%d-%d.zip", userId, createdAt.UnixNano(), runSeq)
}

func (s *exportService) CreateExportAsync(userId types.Snowflake, options types.ExportOptions, minioClient *minio.Client, signerClient *minio.Client) (string, error) {
	if minioClient == nil || signerClient == nil {
		return "", errors.New("minio client not initialized")
	}
	if options.Format == "" {
		options.Format = types.ExportFormatMarkdown
	}
	if !options.Format.IsValid() {
		return "", fmt.Errorf("unsupported export format: %s", options.Format)
	}

	jobId := fmt.Sprintf("user-%d-export", userId)
	ctx, cancel := context.WithCancel(context.Background())
	job := &types.ExportJob{
		ID:        jobId,
		UserID:    userId,
		Status:    types.ExportStatusPending,
		Options:   options,
		Message:   "Initializing export...",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	s.mu.Lock()
	// Only one export per user: a new request replaces the previous one.
	if previous, ok := s.cancel[jobId]; ok {
		previous()
	}
	s.jobs[jobId] = job
	s.cancel[jobId] = cancel
	s.mu.Unlock()

	objectName := exportObjectName(userId, s.seq.Add(1), job.CreatedAt)
	go s.process(ctx, job, objectName, minioClient, signerClient)
	return jobId, nil
}

func (s *exportService) GetExportStatus(userId types.Snowflake, jobId string) (*types.ExportJob, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	job, ok := s.jobs[jobId]
	if !ok || job.UserID != userId {
		return nil, errors.New("export job not found")
	}
	if job.Status == types.ExportStatusCompleted && time.Now().After(job.ExpiresAt) {
		return nil, errors.New("export job expired")
	}
	// Return a copy: the job keeps being updated by the worker goroutine.
	snapshot := *job
	snapshot.Stats.SkippedFiles = append([]types.SkippedFile(nil), job.Stats.SkippedFiles...)
	return &snapshot, nil
}

func (s *exportService) CancelExport(userId types.Snowflake, jobId string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	job, ok := s.jobs[jobId]
	if !ok || job.UserID != userId {
		return errors.New("export job not found")
	}
	if job.Status == types.ExportStatusCompleted || job.Status == types.ExportStatusFailed {
		return errors.New("export job already finished")
	}
	if cancel, ok := s.cancel[jobId]; ok {
		cancel()
		delete(s.cancel, jobId)
	}
	job.Status = types.ExportStatusFailed
	job.Message = "Export cancelled"
	job.Error = "Export cancelled by user"
	job.UpdatedAt = time.Now()
	return nil
}

func (s *exportService) update(job *types.ExportJob, fn func(j *types.ExportJob)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	fn(job)
	job.UpdatedAt = time.Now()
}

func (s *exportService) setProgress(job *types.ExportJob, progress int, message string) {
	s.update(job, func(j *types.ExportJob) {
		if j.Status == types.ExportStatusFailed {
			return
		}
		j.Status = types.ExportStatusProcessing
		j.Progress = progress
		j.Message = message
	})
}

func (s *exportService) fail(ctx context.Context, job *types.ExportJob, err error) {
	if ctx.Err() != nil {
		return // cancelled: the job state was already set by CancelExport or replaced by a new job
	}
	s.update(job, func(j *types.ExportJob) {
		j.Status = types.ExportStatusFailed
		j.Message = "Export failed"
		j.Error = err.Error()
	})
}

func (s *exportService) process(ctx context.Context, job *types.ExportJob, objectName string, minioClient *minio.Client, signerClient *minio.Client) {
	defer func() {
		if r := recover(); r != nil {
			s.fail(ctx, job, fmt.Errorf("export failed: %v", r))
		}
		s.mu.Lock()
		if s.jobs[job.ID] == job {
			delete(s.cancel, job.ID)
		}
		s.mu.Unlock()
	}()

	s.setProgress(job, 5, "Fetching documents...")
	nodes, err := s.nodeRepo.GetAllForBackup(job.UserID)
	if err != nil {
		s.fail(ctx, job, fmt.Errorf("failed to fetch documents: %w", err))
		return
	}

	plan := buildExportPlan(nodes, job.Options.IncludeAttachments, ".md")
	s.update(job, func(j *types.ExportJob) {
		j.Stats.TotalFolders = len(plan.Folders)
		j.Stats.TotalDocuments = len(plan.Documents)
	})

	bucket := utils.GetBackupBucketName()

	// Stream the archive straight to storage: the zip is never held in memory.
	pr, pw := io.Pipe()
	counter := &countingWriter{w: pw}
	uploadDone := make(chan error, 1)
	go func() {
		_, err := minioClient.PutObject(ctx, bucket, objectName, pr, -1, minio.PutObjectOptions{
			ContentType: "application/zip",
			PartSize:    exportUploadPartSize,
		})
		_ = pr.CloseWithError(err)
		uploadDone <- err
	}()

	if err := s.writeArchive(ctx, job, plan, counter, minioClient); err != nil {
		_ = pw.CloseWithError(err)
		<-uploadDone
		if ctx.Err() != nil {
			return // cancelled or replaced by a newer export: the aborted upload left no object
		}
		_ = minioClient.RemoveObject(context.Background(), bucket, objectName, minio.RemoveObjectOptions{})
		s.fail(ctx, job, err)
		return
	}
	_ = pw.Close()

	s.setProgress(job, 97, "Finalizing export...")
	if err := <-uploadDone; err != nil {
		s.fail(ctx, job, fmt.Errorf("failed to upload export: %w", err))
		return
	}

	reqParams := make(url.Values)
	reqParams.Set("response-content-disposition",
		`attachment; filename="alexandrie-export-markdown-`+time.Now().Format("2006-01-02_15-04-05")+`.zip"`)
	presignedURL, err := signerClient.PresignedGetObject(context.Background(), bucket, objectName, exportExpiryHours*time.Hour, reqParams)
	if err != nil {
		s.fail(ctx, job, fmt.Errorf("failed to generate download URL: %w", err))
		return
	}

	s.update(job, func(j *types.ExportJob) {
		if ctx.Err() != nil {
			return
		}
		j.Status = types.ExportStatusCompleted
		j.Progress = 100
		j.Message = "Export completed successfully"
		j.Stats.TotalSize = counter.n
		j.DownloadURL = presignedURL.String()
		j.ExpiresAt = time.Now().Add(exportExpiryHours * time.Hour)
	})
}

func (s *exportService) writeArchive(ctx context.Context, job *types.ExportJob, plan *exportPlan, w io.Writer, minioClient *minio.Client) error {
	zw := zip.NewWriter(w)
	now := time.Now()

	for _, dir := range plan.Folders {
		if _, err := zw.CreateHeader(&zip.FileHeader{Name: dir + "/", Modified: now}); err != nil {
			return fmt.Errorf("failed to create folder %s: %w", dir, err)
		}
	}

	total := len(plan.Documents) + len(plan.Attachments)
	done := 0
	progress := func(message string) {
		done++
		if total > 0 {
			s.setProgress(job, 10+done*85/total, fmt.Sprintf("%s (%d/%d)...", message, done, total))
		}
	}

	for _, doc := range plan.Documents {
		if err := ctx.Err(); err != nil {
			return err
		}
		header := &zip.FileHeader{Name: doc.Path, Method: zip.Deflate, Modified: zipModTime(doc.Node.UpdatedTimestamp, now)}
		entry, err := zw.CreateHeader(header)
		if err != nil {
			return fmt.Errorf("failed to add %s: %w", doc.Path, err)
		}
		if job.Options.IncludeFrontMatter {
			if _, err := io.WriteString(entry, buildFrontMatter(doc.Node)); err != nil {
				return err
			}
		}
		if doc.Node.Content != nil {
			if _, err := io.WriteString(entry, plan.rewriteLinks(*doc.Node.Content, doc.Path, job.UserID)); err != nil {
				return err
			}
		}
		progress("Writing documents")
	}

	if len(plan.Attachments) > 0 {
		storageBucket := os.Getenv("MINIO_BUCKET")
		for _, att := range plan.Attachments {
			if err := ctx.Err(); err != nil {
				return err
			}
			if err := s.copyAttachment(ctx, zw, minioClient, storageBucket, job, att); err != nil {
				var skip *skippedFileError
				if ctx.Err() != nil || !errors.As(err, &skip) {
					return err
				}
				s.update(job, func(j *types.ExportJob) {
					j.Stats.SkippedFiles = append(j.Stats.SkippedFiles, types.SkippedFile{ID: att.Node.Id, Name: att.Node.Name, Reason: err.Error()})
				})
			} else {
				s.update(job, func(j *types.ExportJob) { j.Stats.TotalAttachments++ })
			}
			progress("Copying attachments")
		}
	}

	return zw.Close()
}

// Already compressed formats are stored as-is: deflating them wastes CPU for no gain.
var storedExtensions = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".avif": true,
	".mp4": true, ".webm": true, ".mov": true, ".mp3": true, ".ogg": true, ".m4a": true,
	".zip": true, ".gz": true, ".7z": true, ".pdf": true,
}

func (s *exportService) copyAttachment(ctx context.Context, zw *zip.Writer, minioClient *minio.Client, bucket string, job *types.ExportJob, att *exportAttachment) error {
	obj, err := minioClient.GetObject(ctx, bucket, fmt.Sprintf("%d/%s", job.UserID, att.ObjectKey), minio.GetObjectOptions{})
	if err != nil {
		return &skippedFileError{fmt.Errorf("failed to get file: %w", err)}
	}
	defer obj.Close()

	// Stat before creating the zip entry, so a missing file leaves no empty entry behind.
	if _, err := obj.Stat(); err != nil {
		return &skippedFileError{errors.New("file not found in storage")}
	}

	method := zip.Deflate
	if storedExtensions[strings.ToLower(path.Ext(att.Path))] {
		method = zip.Store
	}
	entry, err := zw.CreateHeader(&zip.FileHeader{Name: att.Path, Method: method, Modified: zipModTime(att.Node.UpdatedTimestamp, time.Now())})
	if err != nil {
		return fmt.Errorf("failed to create zip entry: %w", err)
	}
	if _, err := io.Copy(entry, obj); err != nil {
		// The zip entry is incomplete: abort the whole archive rather than ship a corrupted file.
		return fmt.Errorf("failed to copy %s: %w", att.Path, err)
	}
	return nil
}

// zipModTime converts a millisecond Unix timestamp to time.Time, falling back when unset.
func zipModTime(ts int64, fallback time.Time) time.Time {
	if ts <= 0 {
		return fallback
	}
	return time.UnixMilli(ts)
}

// skippedFileError marks an attachment that could not be read: it is left out and the export goes on.
type skippedFileError struct{ error }

type countingWriter struct {
	w io.Writer
	n int64
}

func (c *countingWriter) Write(p []byte) (int, error) {
	n, err := c.w.Write(p)
	c.n += int64(n)
	return n, err
}
