package deliveryhttp

import (
	"testing"
	"time"

	"share-qr/internal/domain"
)

func TestNewTemplates(t *testing.T) {
	t.Parallel()

	if _, err := NewTemplates(); err != nil {
		t.Fatalf("unexpected template parse error: %v", err)
	}
}

func TestBuildEntryViewsIncludesTypeAndSize(t *testing.T) {
	t.Parallel()

	entries := []domain.Entry{
		{Name: "notes.txt", RelativePath: "notes.txt", Size: 42, ModTime: time.Now()},
		{Name: "photos", RelativePath: "photos", IsDir: true, ModTime: time.Now()},
	}

	views := buildEntryViews(entries)
	if len(views) != 2 {
		t.Fatalf("got %d views, want 2", len(views))
	}

	if views[0].TypeLabel != "Text" {
		t.Fatalf("got %q want %q", views[0].TypeLabel, "Text")
	}
	if views[0].SizeLabel != "42 B" {
		t.Fatalf("got %q want %q", views[0].SizeLabel, "42 B")
	}
	if views[1].TypeLabel != "Folder" {
		t.Fatalf("got %q want %q", views[1].TypeLabel, "Folder")
	}
	if views[1].SizeLabel != "-" {
		t.Fatalf("got %q want %q", views[1].SizeLabel, "-")
	}
}
