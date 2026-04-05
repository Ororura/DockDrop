package deliveryhttp

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"share-qr/internal/domain"
	"share-qr/internal/platform"
	"share-qr/internal/usecase"
	"share-qr/web"
)

type QRCodeEncoder interface {
	PNG(content string, size int) ([]byte, error)
}

type Handler struct {
	service      *usecase.Service
	templates    *Templates
	qr           QRCodeEncoder
	static       http.Handler
	accessURLs   []string
	primaryURL   string
	shareTTL     time.Duration
	accessQRData template.URL
	authEnabled  bool
	username     string
	localOnly    bool
	rootPath     string
	appName      string
	tagline      string
	buildLabel   string
	versionLabel string
}

type shareView struct {
	URL         string
	ExpiresAt   time.Time
	QRData      template.URL
	IsDirectory bool
}

func NewHandler(service *usecase.Service, templates *Templates, qr QRCodeEncoder, accessURLs []string, primaryURL string, rootPath string, buildInfo platform.BuildInfo, shareTTL time.Duration, authEnabled bool, username string, localOnly bool) *Handler {
	handler := &Handler{
		service:      service,
		templates:    templates,
		qr:           qr,
		static:       http.StripPrefix("/static/", http.FileServer(http.FS(web.StaticFS()))),
		accessURLs:   accessURLs,
		primaryURL:   primaryURL,
		shareTTL:     shareTTL,
		authEnabled:  authEnabled,
		username:     username,
		localOnly:    localOnly,
		rootPath:     rootPath,
		appName:      platform.AppName,
		tagline:      platform.Tagline,
		buildLabel:   buildInfo.FooterLabel(),
		versionLabel: buildInfo.VersionLabel(),
	}
	if primaryURL != "" {
		handler.accessQRData = handler.mustQR(primaryURL)
	}
	return handler
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/static/", h.static)
	mux.HandleFunc("/healthz", h.handleHealth)
	mux.HandleFunc("/download", h.handleDownload)
	mux.HandleFunc("/zip", h.handleZip)
	mux.HandleFunc("/upload", h.handleUpload)
	mux.HandleFunc("/folders", h.handleCreateFolder)
	mux.HandleFunc("/delete", h.handleDelete)
	mux.HandleFunc("/share", h.handleCreateShare)
	mux.HandleFunc("/s/", h.handleShared)
	mux.HandleFunc("/", h.handleBrowse)
	return mux
}

func (h *Handler) handleBrowse(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	currentPath := r.URL.Query().Get("path")
	shareToken := r.URL.Query().Get("share")
	h.renderBrowse(w, r, currentPath, http.StatusOK, messageText(r.URL.Query().Get("msg")), "", shareToken)
}

func (h *Handler) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	resource, err := h.service.Download(r.Context(), r.URL.Query().Get("path"))
	if err != nil {
		h.writeHTTPError(w, r, err, true)
		return
	}
	defer resource.Reader.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", resource.Entry.Name))
	http.ServeContent(w, r, resource.Entry.Name, resource.Entry.ModTime, resource.Reader)
}

func (h *Handler) handleZip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	entry, err := h.service.GetEntry(r.Context(), r.URL.Query().Get("path"))
	if err != nil {
		h.writeHTTPError(w, r, err, true)
		return
	}
	if !entry.IsDir {
		h.writeHTTPError(w, r, domain.ErrNotDirectory, true)
		return
	}

	filename := entry.Name
	if filename == "" {
		filename = "archive"
	}
	filename += ".zip"

	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	if _, err := h.service.WriteZip(r.Context(), entry.RelativePath, w); err != nil {
		h.writeHTTPError(w, r, err, true)
	}
}

func (h *Handler) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	currentPath := r.URL.Query().Get("path")
	reader, err := r.MultipartReader()
	if err != nil {
		h.renderBrowse(w, r, currentPath, http.StatusBadRequest, "", "invalid multipart upload", "")
		return
	}

	uploaded := 0
	for {
		part, err := reader.NextPart()
		if err != nil {
			if errors.Is(err, http.ErrMissingBoundary) {
				h.renderBrowse(w, r, currentPath, http.StatusBadRequest, "", "missing upload boundary", "")
				return
			}
			if errors.Is(err, io.EOF) {
				break
			}
			h.renderBrowse(w, r, currentPath, http.StatusBadRequest, "", "failed to read upload stream", "")
			return
		}

		if part.FileName() == "" {
			_ = part.Close()
			continue
		}

		if _, err := h.service.Upload(r.Context(), currentPath, part.FileName(), part); err != nil {
			_ = part.Close()
			h.renderBrowse(w, r, currentPath, statusForError(err), "", userMessage(err), "")
			return
		}
		uploaded++
		_ = part.Close()
	}

	if uploaded == 0 {
		h.renderBrowse(w, r, currentPath, http.StatusBadRequest, "", "no files were selected", "")
		return
	}

	http.Redirect(w, r, browseURL(currentPath, "uploaded", ""), http.StatusSeeOther)
}

func (h *Handler) handleCreateFolder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	currentPath := r.FormValue("current")
	if err := h.service.CreateFolder(r.Context(), currentPath, r.FormValue("name")); err != nil {
		h.renderBrowse(w, r, currentPath, statusForError(err), "", userMessage(err), "")
		return
	}

	http.Redirect(w, r, browseURL(currentPath, "folder-created", ""), http.StatusSeeOther)
}

func (h *Handler) handleDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	currentPath := r.FormValue("current")
	if err := h.service.Delete(r.Context(), r.FormValue("target")); err != nil {
		h.renderBrowse(w, r, currentPath, statusForError(err), "", userMessage(err), "")
		return
	}

	http.Redirect(w, r, browseURL(currentPath, "deleted", ""), http.StatusSeeOther)
}

func (h *Handler) handleCreateShare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	currentPath := r.FormValue("current")
	share, err := h.service.CreateShare(r.Context(), r.FormValue("target"), h.shareTTL)
	if err != nil {
		h.renderBrowse(w, r, currentPath, statusForError(err), "", userMessage(err), "")
		return
	}

	http.Redirect(w, r, browseURL(currentPath, "share-created", share.Token), http.StatusSeeOther)
}

func (h *Handler) handleShared(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	token := strings.TrimPrefix(r.URL.Path, "/s/")
	if token == "" {
		http.NotFound(w, r)
		return
	}

	_, entry, err := h.service.ResolveShare(r.Context(), token)
	if err != nil {
		h.writeHTTPError(w, r, err, false)
		return
	}

	if entry.IsDir {
		filename := entry.Name
		if filename == "" {
			filename = "archive"
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename+".zip"))
		if _, _, err := h.service.WriteSharedZip(r.Context(), token, w); err != nil {
			h.writeHTTPError(w, r, err, false)
		}
		return
	}

	_, resource, err := h.service.DownloadShared(r.Context(), token)
	if err != nil {
		h.writeHTTPError(w, r, err, false)
		return
	}
	defer resource.Reader.Close()

	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", resource.Entry.Name))
	http.ServeContent(w, r, resource.Entry.Name, resource.Entry.ModTime, resource.Reader)
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

func (h *Handler) renderBrowse(w http.ResponseWriter, r *http.Request, currentPath string, status int, message string, pageError string, shareToken string) {
	dir, err := h.service.Browse(r.Context(), currentPath)
	if err != nil {
		h.writeHTTPError(w, r, err, false)
		return
	}

	var share *shareView
	if shareToken != "" {
		share, err = h.buildShareView(r.Context(), shareToken)
		if err != nil && pageError == "" {
			pageError = userMessage(err)
		}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)

	data := browsePageData{
		AppName:          h.appName,
		Tagline:          h.tagline,
		PageTitle:        pageTitle(dir.Path, h.appName),
		RootPath:         h.rootPath,
		CurrentPath:      dir.Path,
		CurrentPathLabel: displayPath(dir.Path),
		Breadcrumbs:      buildBreadcrumbs(dir.Path),
		Entries:          buildEntryViews(dir.Entries),
		Stats:            buildDirectoryStats(dir.Entries),
		AccessURLs:       buildAccessURLViews(h.accessURLs, h.primaryURL),
		PrimaryURL:       h.primaryURL,
		AccessQR:         h.accessQRData,
		Share:            share,
		Message:          message,
		Error:            pageError,
		AuthEnabled:      h.authEnabled,
		Username:         h.username,
		LocalOnly:        h.localOnly,
		ShareTTL:         h.shareTTL.String(),
		BuildLabel:       h.buildLabel,
		VersionLabel:     h.versionLabel,
		HasEntries:       len(dir.Entries) > 0,
		ShowZip:          dir.Path != "",
	}
	if err := h.templates.Render(w, "browse.html", data); err != nil {
		http.Error(w, "template render error", http.StatusInternalServerError)
	}
}

func (h *Handler) buildShareView(ctx context.Context, token string) (*shareView, error) {
	share, entry, err := h.service.ResolveShare(ctx, token)
	if err != nil {
		return nil, err
	}

	shareURL := h.primaryURL + "/s/" + url.PathEscape(token)
	view := &shareView{
		URL:         shareURL,
		ExpiresAt:   share.ExpiresAt,
		IsDirectory: entry.IsDir,
		QRData:      h.mustQR(shareURL),
	}
	return view, nil
}

func (h *Handler) mustQR(content string) template.URL {
	if h.qr == nil || content == "" {
		return ""
	}
	png, err := h.qr.PNG(content, 256)
	if err != nil {
		return ""
	}
	return template.URL("data:image/png;base64," + base64.StdEncoding.EncodeToString(png))
}

func (h *Handler) writeHTTPError(w http.ResponseWriter, r *http.Request, err error, plain bool) {
	status := statusForError(err)
	if plain {
		http.Error(w, userMessage(err), status)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	data := errorPageData{
		AppName:      h.appName,
		Tagline:      h.tagline,
		PageTitle:    h.appName,
		PrimaryURL:   h.primaryURL,
		Message:      userMessage(err),
		StatusCode:   status,
		VersionLabel: h.versionLabel,
		BuildLabel:   h.buildLabel,
	}
	if renderErr := h.templates.Render(w, "error.html", data); renderErr != nil {
		http.Error(w, userMessage(err), status)
	}
}

func browseURL(currentPath string, message string, shareToken string) string {
	values := url.Values{}
	if currentPath != "" {
		values.Set("path", currentPath)
	}
	if message != "" {
		values.Set("msg", message)
	}
	if shareToken != "" {
		values.Set("share", shareToken)
	}
	encoded := values.Encode()
	if encoded == "" {
		return "/"
	}
	return "/?" + encoded
}

func messageText(code string) string {
	switch code {
	case "uploaded":
		return "Upload complete."
	case "folder-created":
		return "Folder created."
	case "deleted":
		return "Item deleted."
	case "share-created":
		return "Share link generated."
	default:
		return ""
	}
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, domain.ErrInvalidPath),
		errors.Is(err, domain.ErrInvalidName),
		errors.Is(err, domain.ErrInvalidOperation),
		errors.Is(err, domain.ErrNotDirectory):
		return http.StatusBadRequest
	case errors.Is(err, domain.ErrForbidden):
		return http.StatusForbidden
	case errors.Is(err, domain.ErrNotFound),
		errors.Is(err, domain.ErrExpired):
		return http.StatusNotFound
	case errors.Is(err, domain.ErrConflict):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func userMessage(err error) string {
	switch {
	case errors.Is(err, domain.ErrInvalidPath):
		return "The requested path is invalid."
	case errors.Is(err, domain.ErrInvalidName):
		return "The name is invalid."
	case errors.Is(err, domain.ErrNotFound):
		return "The requested file or folder was not found."
	case errors.Is(err, domain.ErrConflict):
		return "A file or folder with the same name already exists."
	case errors.Is(err, domain.ErrForbidden):
		return "Access to that path is not allowed."
	case errors.Is(err, domain.ErrExpired):
		return "This share link has expired."
	case errors.Is(err, domain.ErrIsDirectory):
		return "That item is a folder. Use the zip action instead."
	case errors.Is(err, domain.ErrNotDirectory):
		return "That action requires a folder."
	case errors.Is(err, domain.ErrInvalidOperation):
		return "That action is not allowed."
	default:
		return "An unexpected error occurred."
	}
}
