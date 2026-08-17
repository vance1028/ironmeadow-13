package integrity_test

import (
	"context"
	"testing"
	"time"

	"ingestqc/internal/integrity"
	"ingestqc/internal/manifest"
)

func TestCheckAcceptsFileAtMaximumSize(t *testing.T) {
	dir := t.TempDir()
	content := []byte("exact-limit")
	writeArtwork(t, dir, "exact.tif", content)
	item := manifest.Item{
		ID:                "ART-EXACT",
		FilePath:          "exact.tif",
		ExpectedHash:      sha256hex(content),
		ExpectedSizeBytes: int64(len(content)),
	}
	checker := integrity.NewChecker(dir, "sha256", int64(len(content)), 30*time.Second)
	result := checker.Check(context.Background(), item)
	if result.Status != integrity.StatusPassed {
		t.Fatalf("file at maximum size: got %s (%s), want passed", result.Status, result.Reason)
	}
}
