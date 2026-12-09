package services

import (
	"alexandrie/models"
	"alexandrie/types"
	"archive/zip"
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
)

func TestCreateExportAsyncValidation(t *testing.T) {
	svc := NewExportService(nil)
	client := &minio.Client{}

	cases := []struct {
		name         string
		options      types.ExportOptions
		minioClient  *minio.Client
		signerClient *minio.Client
		wantErrSub   string
	}{
		{
			name:         "nil minioClient",
			options:      types.ExportOptions{Format: types.ExportFormatMarkdown},
			minioClient:  nil,
			signerClient: client,
			wantErrSub:   "minio client not initialized",
		},
		{
			name:         "nil signerClient",
			options:      types.ExportOptions{Format: types.ExportFormatMarkdown},
			minioClient:  client,
			signerClient: nil,
			wantErrSub:   "minio client not initialized",
		},
		{
			name:         "both clients nil",
			options:      types.ExportOptions{Format: types.ExportFormatMarkdown},
			minioClient:  nil,
			signerClient: nil,
			wantErrSub:   "minio client not initialized",
		},
		{
			name:         "unsupported format",
			options:      types.ExportOptions{Format: types.ExportFormat("html")},
			minioClient:  client,
			signerClient: client,
			wantErrSub:   "unsupported export format",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			jobID, err := svc.CreateExportAsync(42, tc.options, tc.minioClient, tc.signerClient)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil (jobID=%q)", tc.wantErrSub, jobID)
			}
			if !strings.Contains(err.Error(), tc.wantErrSub) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.wantErrSub)
			}
		})
	}
}

func TestGetExportStatus(t *testing.T) {
	svc := NewExportService(nil).(*exportService)
	owner := types.Snowflake(42)
	other := types.Snowflake(7)

	svc.jobs["job-active"] = &types.ExportJob{
		ID:        "job-active",
		UserID:    owner,
		Status:    types.ExportStatusCompleted,
		ExpiresAt: time.Now().Add(time.Hour),
		Stats: types.ExportStats{
			SkippedFiles: []types.SkippedFile{
				{ID: 99, Name: "missing.png", Reason: "file not found in storage"},
			},
		},
	}
	svc.jobs["job-expired"] = &types.ExportJob{
		ID:        "job-expired",
		UserID:    owner,
		Status:    types.ExportStatusCompleted,
		ExpiresAt: time.Now().Add(-time.Minute),
	}

	if _, err := svc.GetExportStatus(other, "job-active"); err == nil || err.Error() != "export job not found" {
		t.Errorf("other user GetExportStatus err = %v, want %q", err, "export job not found")
	}

	if _, err := svc.GetExportStatus(owner, "does-not-exist"); err == nil || err.Error() != "export job not found" {
		t.Errorf("missing job GetExportStatus err = %v, want %q", err, "export job not found")
	}

	if _, err := svc.GetExportStatus(owner, "job-expired"); err == nil || err.Error() != "export job expired" {
		t.Errorf("expired job GetExportStatus err = %v, want %q", err, "export job expired")
	}

	snap, err := svc.GetExportStatus(owner, "job-active")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(snap.Stats.SkippedFiles) != 1 {
		t.Fatalf("len(snap.Stats.SkippedFiles) = %d, want 1", len(snap.Stats.SkippedFiles))
	}

	// Mutating the returned snapshot must not affect internal job state.
	snap.Stats.SkippedFiles[0].Name = "mutated.png"
	snap.Stats.SkippedFiles = append(snap.Stats.SkippedFiles, types.SkippedFile{ID: 100, Name: "extra.png"})

	internal := svc.jobs["job-active"].Stats.SkippedFiles
	if len(internal) != 1 || internal[0].Name != "missing.png" {
		t.Errorf("internal SkippedFiles mutated: %+v", internal)
	}
}

func TestCancelExport(t *testing.T) {
	svc := NewExportService(nil).(*exportService)
	owner := types.Snowflake(42)
	other := types.Snowflake(7)

	pendingCancelled := false
	processingCancelled := false

	svc.jobs["job-pending"] = &types.ExportJob{
		ID:     "job-pending",
		UserID: owner,
		Status: types.ExportStatusPending,
	}
	svc.cancel["job-pending"] = func() { pendingCancelled = true }

	svc.jobs["job-processing"] = &types.ExportJob{
		ID:     "job-processing",
		UserID: owner,
		Status: types.ExportStatusProcessing,
	}
	svc.cancel["job-processing"] = func() { processingCancelled = true }

	svc.jobs["job-completed"] = &types.ExportJob{
		ID:     "job-completed",
		UserID: owner,
		Status: types.ExportStatusCompleted,
	}

	if err := svc.CancelExport(other, "job-pending"); err == nil || err.Error() != "export job not found" {
		t.Errorf("other user CancelExport err = %v, want %q", err, "export job not found")
	}
	if pendingCancelled {
		t.Errorf("cancel func invoked for unauthorized user")
	}

	if err := svc.CancelExport(owner, "job-pending"); err != nil {
		t.Fatalf("CancelExport(pending) unexpected error: %v", err)
	}
	if !pendingCancelled {
		t.Errorf("pending cancel func was not invoked")
	}
	if got := svc.jobs["job-pending"]; got.Status != types.ExportStatusFailed || got.Error == "" {
		t.Errorf("pending job after cancel = {Status:%q Error:%q}, want failed with error", got.Status, got.Error)
	}

	if err := svc.CancelExport(owner, "job-processing"); err != nil {
		t.Fatalf("CancelExport(processing) unexpected error: %v", err)
	}
	if !processingCancelled {
		t.Errorf("processing cancel func was not invoked")
	}
	if got := svc.jobs["job-processing"]; got.Status != types.ExportStatusFailed || got.Error == "" {
		t.Errorf("processing job after cancel = {Status:%q Error:%q}, want failed with error", got.Status, got.Error)
	}

	for _, id := range []string{"job-pending", "job-completed"} {
		if err := svc.CancelExport(owner, id); err == nil || err.Error() != "export job already finished" {
			t.Errorf("CancelExport(%s) err = %v, want %q", id, err, "export job already finished")
		}
	}
}

func TestExportObjectNameUnique(t *testing.T) {
	svc := NewExportService(nil).(*exportService)
	userID := types.Snowflake(42)
	ts := time.Unix(1796201089, 123456789)

	first := exportObjectName(userID, svc.seq.Add(1), ts)
	second := exportObjectName(userID, svc.seq.Add(1), ts)
	if first == second {
		t.Errorf("consecutive exportObjectName calls collided: %q", first)
	}
	if !strings.HasPrefix(first, "42/export-") || !strings.HasSuffix(first, ".zip") {
		t.Errorf("unexpected first key format: %q", first)
	}
	if !strings.HasPrefix(second, "42/export-") || !strings.HasSuffix(second, ".zip") {
		t.Errorf("unexpected second key format: %q", second)
	}
}

func TestWriteArchiveZeroTimestampFallback(t *testing.T) {
	content := "hello"
	nodes := []*models.Node{
		{
			Id:               1,
			Name:             "NoTimestamp",
			Role:             roleDocument,
			UpdatedTimestamp: 0,
			Content:          &content,
		},
	}
	job := &types.ExportJob{
		UserID:  42,
		Options: types.ExportOptions{Format: types.ExportFormatMarkdown},
	}
	svc := NewExportService(nil).(*exportService)

	before := time.Now()
	var buf bytes.Buffer
	if err := svc.writeArchive(context.Background(), job, buildExportPlan(nodes, false, ".md"), &buf, nil); err != nil {
		t.Fatalf("writeArchive failed: %v", err)
	}
	after := time.Now()

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader failed: %v", err)
	}
	if len(zr.File) != 1 {
		t.Fatalf("len(zr.File) = %d, want 1", len(zr.File))
	}

	mod := zr.File[0].Modified
	if mod.Year() != before.Year() && mod.Year() != after.Year() {
		t.Errorf("Modified = %v (year %d), want current year (%d or %d)", mod, mod.Year(), before.Year(), after.Year())
	}
}
