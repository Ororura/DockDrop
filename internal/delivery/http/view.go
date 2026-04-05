package deliveryhttp

import (
	"fmt"
	"html/template"
	"mime"
	"path/filepath"
	"strings"
	"time"

	"share-qr/internal/domain"
)

type breadcrumb struct {
	Name string
	Path string
}

type accessURLView struct {
	URL       string
	Label     string
	IsPrimary bool
}

type directoryStatsView struct {
	Total   int
	Files   int
	Folders int
}

type entryView struct {
	Name         string
	RelativePath string
	IsDir        bool
	TypeLabel    string
	TypeClass    string
	SizeLabel    string
	ModifiedAt   time.Time
}

type browsePageData struct {
	AppName          string
	Tagline          string
	PageTitle        string
	RootPath         string
	CurrentPath      string
	CurrentPathLabel string
	Breadcrumbs      []breadcrumb
	Entries          []entryView
	Stats            directoryStatsView
	AccessURLs       []accessURLView
	PrimaryURL       string
	AccessQR         template.URL
	Share            *shareView
	Message          string
	Error            string
	AuthEnabled      bool
	Username         string
	LocalOnly        bool
	ShareTTL         string
	BuildLabel       string
	VersionLabel     string
	HasEntries       bool
	ShowZip          bool
}

type errorPageData struct {
	AppName      string
	Tagline      string
	PageTitle    string
	PrimaryURL   string
	Message      string
	StatusCode   int
	VersionLabel string
	BuildLabel   string
}

func buildAccessURLViews(urls []string, primary string) []accessURLView {
	views := make([]accessURLView, 0, len(urls))
	for _, current := range urls {
		views = append(views, accessURLView{
			URL:       current,
			Label:     strings.TrimPrefix(strings.TrimPrefix(current, "http://"), "https://"),
			IsPrimary: current == primary,
		})
	}
	return views
}

func buildDirectoryStats(entries []domain.Entry) directoryStatsView {
	stats := directoryStatsView{Total: len(entries)}
	for _, entry := range entries {
		if entry.IsDir {
			stats.Folders++
			continue
		}
		stats.Files++
	}
	return stats
}

func buildEntryViews(entries []domain.Entry) []entryView {
	views := make([]entryView, 0, len(entries))
	for _, entry := range entries {
		views = append(views, entryView{
			Name:         entry.Name,
			RelativePath: entry.RelativePath,
			IsDir:        entry.IsDir,
			TypeLabel:    entryTypeLabel(entry),
			TypeClass:    entryTypeClass(entry),
			SizeLabel:    entrySizeLabel(entry),
			ModifiedAt:   entry.ModTime,
		})
	}
	return views
}

func entrySizeLabel(entry domain.Entry) string {
	if entry.IsDir {
		return "-"
	}
	return formatSize(entry.Size)
}

func entryTypeClass(entry domain.Entry) string {
	if entry.IsDir {
		return "folder"
	}

	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(entry.Name)), ".")
	switch ext {
	case "png", "jpg", "jpeg", "gif", "webp", "heic", "svg":
		return "image"
	case "mp4", "mov", "avi", "mkv", "webm":
		return "video"
	case "mp3", "wav", "m4a", "aac", "flac":
		return "audio"
	case "zip", "tar", "gz", "tgz", "bz2", "xz", "rar", "7z":
		return "archive"
	case "go", "js", "ts", "tsx", "jsx", "py", "rb", "java", "kt", "swift", "rs", "c", "cc", "cpp", "h", "hpp", "sh", "yaml", "yml", "json", "toml":
		return "code"
	case "pdf", "doc", "docx", "xls", "xlsx", "ppt", "pptx", "txt", "md":
		return "document"
	default:
		return "file"
	}
}

func entryTypeLabel(entry domain.Entry) string {
	if entry.IsDir {
		return "Folder"
	}

	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(entry.Name)), ".")
	if ext == "" {
		return "File"
	}

	switch ext {
	case "md":
		return "Markdown"
	case "txt":
		return "Text"
	case "pdf":
		return "PDF document"
	case "csv":
		return "CSV data"
	case "json":
		return "JSON file"
	case "yaml", "yml":
		return "YAML file"
	case "toml":
		return "TOML file"
	case "zip", "rar", "7z", "tar", "gz", "tgz", "bz2", "xz":
		return strings.ToUpper(ext) + " archive"
	}

	mimeType := mime.TypeByExtension("." + ext)
	if mimeType == "" {
		return strings.ToUpper(ext) + " file"
	}

	baseType, _, _ := strings.Cut(mimeType, ";")
	parts := strings.Split(baseType, "/")
	if len(parts) != 2 {
		return strings.ToUpper(ext) + " file"
	}

	switch parts[0] {
	case "image":
		return strings.ToUpper(ext) + " image"
	case "video":
		return strings.ToUpper(ext) + " video"
	case "audio":
		return strings.ToUpper(ext) + " audio"
	case "text":
		return strings.ToUpper(ext) + " text"
	case "application":
		switch parts[1] {
		case "pdf":
			return "PDF document"
		case "json":
			return "JSON file"
		case "xml":
			return "XML file"
		case "zip":
			return "ZIP archive"
		}
	}

	return strings.ToUpper(ext) + " file"
}

func buildBreadcrumbs(currentPath string) []breadcrumb {
	crumbs := []breadcrumb{{Name: "Home", Path: ""}}
	if currentPath == "" {
		return crumbs
	}

	parts := strings.Split(currentPath, "/")
	var accumulated []string
	for _, part := range parts {
		accumulated = append(accumulated, part)
		crumbs = append(crumbs, breadcrumb{
			Name: part,
			Path: strings.Join(accumulated, "/"),
		})
	}
	return crumbs
}

func pageTitle(currentPath string, appName string) string {
	if currentPath == "" {
		return appName
	}
	return fmt.Sprintf("%s • /%s", appName, currentPath)
}

func displayPath(currentPath string) string {
	if currentPath == "" {
		return "/"
	}
	return "/" + currentPath
}
