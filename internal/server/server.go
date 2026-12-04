// Package server serves the web UI, where the digests are read and Bica is
// set up, and the REST API behind it, which populators send sections to.
// The API implements api.ServerInterface, which the contract,
// api/openapi.json, generates: routes, parameters and types come from it.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"strings"

	"github.com/rrvieira/bica/api"
	"github.com/rrvieira/bica/internal/desk"
	"github.com/rrvieira/bica/internal/digest"
	"github.com/rrvieira/bica/internal/media"
	"github.com/rrvieira/bica/internal/problems"
	"github.com/rrvieira/bica/internal/settings"
	"github.com/rrvieira/bica/internal/store"
)

const (
	// maxBody bounds the size of JSON request bodies other than sections'.
	maxBody = 64 << 10
	// maxSection bounds the size of a section: 300 items with long texts
	// and Reddit threads.
	maxSection = 16 << 20
)

// SettingsService keeps the settings, and puts changes to them into effect.
type SettingsService interface {
	Settings() settings.Settings
	// UpdateSettings saves s and puts it into effect. It returns
	// problems.Problems, and changes nothing, when s cannot be used.
	UpdateSettings(ctx context.Context, s settings.Settings) (settings.Settings, error)
}

// Services are what the API relies on.
type Services struct {
	Desk     *desk.Desk
	Store    *store.Store
	Media    *media.Library
	Settings SettingsService
}

type server struct {
	Services
	logger *slog.Logger
}

var _ api.ServerInterface = (*server)(nil)

// New returns the handler of the web UI and of its API, which relies on svc.
// assets holds the built UI and must contain index.html.
func New(svc Services, assets fs.FS, logger *slog.Logger) (http.Handler, error) {
	ui, err := spa(assets)
	if err != nil {
		return nil, err
	}
	s := &server{Services: svc, logger: logger}

	mux := http.NewServeMux()
	api.HandlerWithOptions(s, api.StdHTTPServerOptions{
		BaseRouter: mux,
		ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			writeError(w, http.StatusBadRequest, err.Error())
		},
	})
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete} {
		mux.HandleFunc(method+" /api/", func(w http.ResponseWriter, r *http.Request) {
			writeError(w, http.StatusNotFound, "not found: see /api/openapi.json")
		})
	}
	mux.Handle("GET /", ui)

	// Other sites can't have browsers send Bica requests that change
	// anything. Populators aren't browsers: they send no Origin.
	cop := http.NewCrossOriginProtection()
	cop.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusForbidden, "cross-origin requests are not allowed")
	}))
	return withHeaders(cop.Handler(mux)), nil
}

func (s *server) GetHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok"))
}

func (s *server) GetOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(api.Spec)
}

func (s *server) GetStatus(w http.ResponseWriter, r *http.Request) {
	days, err := s.Store.Days(r.Context())
	if err != nil {
		s.internalError(w, "listing the days", err)
		return
	}
	files, size := s.Media.Usage()
	st := api.Status{
		Today:         string(s.Desk.Today()),
		Days:          len(days),
		RetentionDays: s.Settings.Settings().RetentionDays,
		Media:         api.MediaUsage{Files: files, Bytes: size, MaxFileSize: media.MaxSize},
	}
	if len(days) > 0 {
		st.Latest = string(days[0].Date)
		st.Oldest = string(days[len(days)-1].Date)
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *server) ListDays(w http.ResponseWriter, r *http.Request) {
	days, err := s.Store.Days(r.Context())
	if err != nil {
		s.internalError(w, "listing the days", err)
		return
	}
	resp := api.Days{Today: string(s.Desk.Today()), Days: []api.Day{}}
	for _, d := range days {
		day := api.Day{Date: string(d.Date), Sections: []api.DaySection{}}
		for _, sec := range d.Sections {
			day.Sections = append(day.Sections, api.DaySection{Key: sec.Key, Title: sec.Title, Items: sec.ItemCount})
			if sec.UpdatedAt.After(day.UpdatedAt) {
				day.UpdatedAt = sec.UpdatedAt
			}
		}
		resp.Days = append(resp.Days, day)
	}
	writeJSON(w, http.StatusOK, resp)
}

// defaultResults is how many results a search returns unless asked.
const defaultResults = 50

func (s *server) Search(w http.ResponseWriter, r *http.Request, params api.SearchParams) {
	limit := params.Limit
	if limit == 0 {
		limit = defaultResults
	}
	switch {
	case len([]rune(params.Q)) > 200:
		writeError(w, http.StatusBadRequest, "q is longer than 200 characters")
		return
	case params.Offset < 0:
		writeError(w, http.StatusBadRequest, "offset is negative")
		return
	case limit < 1 || limit > 100:
		writeError(w, http.StatusBadRequest, "limit isn't between 1 and 100")
		return
	}
	hits, total, err := s.Store.Search(r.Context(), params.Q, params.Offset, limit)
	if errors.Is(err, store.ErrNoWords) {
		writeError(w, http.StatusBadRequest, "q has no word to look for")
		return
	}
	if err != nil {
		s.internalError(w, "searching", err)
		return
	}
	resp := api.SearchResults{Total: total, Results: []api.SearchResult{}}
	for _, h := range hits {
		resp.Results = append(resp.Results, api.SearchResult{
			Date:         string(h.Date),
			Section:      h.Key,
			SectionTitle: h.SectionTitle,
			Item:         h.Item,
			Type:         api.SearchResultType(h.Type),
			Source:       h.Source,
			Title:        excerpt(h.Title),
			Excerpt:      excerpt(h.Excerpt),
			InComments:   h.InComments,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

func excerpt(fs []store.Fragment) api.Excerpt {
	out := api.Excerpt{}
	for _, f := range fs {
		out = append(out, api.Fragment{Text: f.Text, Match: f.Match})
	}
	return out
}

func (s *server) GetDigest(w http.ResponseWriter, r *http.Request, dateParam api.Date) {
	date, ok := s.date(w, dateParam)
	if !ok {
		return
	}
	sections, err := s.Store.Digest(r.Context(), date)
	if err != nil {
		s.internalError(w, "reading a digest", err)
		return
	}
	resp := api.Digest{Date: string(date), Sections: []api.Section{}}
	for _, sec := range sections {
		j, err := sectionToAPI(sec)
		if err != nil {
			s.internalError(w, "reading a digest", err)
			return
		}
		resp.Sections = append(resp.Sections, j)
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *server) GetSection(w http.ResponseWriter, r *http.Request, dateParam api.Date, key api.Key) {
	date, ok := s.date(w, dateParam)
	if !ok {
		return
	}
	sec, found, err := s.Store.Section(r.Context(), date, key)
	if err != nil {
		s.internalError(w, "reading a section", err)
		return
	}
	if !found {
		writeError(w, http.StatusNotFound, fmt.Sprintf("%s has no section %q", date, key))
		return
	}
	j, err := sectionToAPI(sec)
	if err != nil {
		s.internalError(w, "reading a section", err)
		return
	}
	writeJSON(w, http.StatusOK, j)
}

// PutSection keeps the section sent, in place of the one there was. It
// answers once the files it shows are fetched.
func (s *server) PutSection(w http.ResponseWriter, r *http.Request, dateParam api.Date, key api.Key) {
	date, ok := s.date(w, dateParam)
	if !ok {
		return
	}
	var in api.SectionInput
	if !decodeBody(w, r, &in, maxSection) {
		return
	}
	res, err := s.Desk.Put(r.Context(), date, key, in)
	if p, ok := problems.As(err); ok {
		writeProblems(w, p)
		return
	}
	if errors.Is(err, desk.ErrDate) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		s.internalError(w, "keeping a section", err)
		return
	}
	j, err := sectionToAPI(res.Section)
	if err != nil {
		s.internalError(w, "keeping a section", err)
		return
	}
	writeJSON(w, http.StatusOK, api.PutResult{Section: j, Warnings: res.Warnings})
}

func (s *server) DeleteSection(w http.ResponseWriter, r *http.Request, dateParam api.Date, key api.Key) {
	date, ok := s.date(w, dateParam)
	if !ok {
		return
	}
	deleted, err := s.Store.DeleteSection(r.Context(), date, key)
	if err != nil {
		s.internalError(w, "deleting a section", err)
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, fmt.Sprintf("%s has no section %q", date, key))
		return
	}
	s.logger.Info("section deleted", "date", date, "section", key)
	w.WriteHeader(http.StatusNoContent)
}

// UploadMedia keeps the file in the body, for a section to show by the url
// it answers with: one Bica can't fetch itself.
func (s *server) UploadMedia(w http.ResponseWriter, r *http.Request) {
	body := http.MaxBytesReader(w, r.Body, media.MaxSize)
	f, err := s.Media.Add(body, r.Header.Get("Content-Type"))
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge || errors.Is(err, media.ErrTooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, media.ErrTooLarge.Error())
		return
	}
	if errors.Is(err, media.ErrUnsupported) || errors.Is(err, media.ErrEmpty) {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	if err != nil {
		s.internalError(w, "keeping an upload", err)
		return
	}
	writeJSON(w, http.StatusCreated, api.File{
		URL:    digest.LocalPrefix + f.Name,
		Type:   api.MediaType(f.Type),
		Size:   f.Size,
		Width:  f.Width,
		Height: f.Height,
	})
}

// GetMedia serves a file kept. Its name is its content's hash: it never
// changes.
func (s *server) GetMedia(w http.ResponseWriter, r *http.Request, name api.MediaName) {
	f, contentType, err := s.Media.Open(name)
	if errors.Is(err, media.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		s.internalError(w, "opening a file", err)
		return
	}
	defer func() { _ = f.Close() }() // Only read.
	info, err := f.Stat()
	if err != nil {
		s.internalError(w, "opening a file", err)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	// ServeContent answers range requests, which Safari plays videos with.
	http.ServeContent(w, r, name, info.ModTime(), f)
}

func (s *server) GetSettings(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, settingsToAPI(s.Settings.Settings()))
}

func (s *server) PutSettings(w http.ResponseWriter, r *http.Request) {
	var in api.Settings
	if !decodeBody(w, r, &in, maxBody) {
		return
	}
	saved, err := s.Settings.UpdateSettings(r.Context(), settings.Settings{RetentionDays: in.RetentionDays})
	if p, ok := problems.As(err); ok {
		writeProblems(w, p)
		return
	}
	if err != nil {
		s.internalError(w, "saving settings", err)
		return
	}
	writeJSON(w, http.StatusOK, settingsToAPI(saved))
}

func settingsToAPI(st settings.Settings) api.Settings {
	return api.Settings{RetentionDays: st.RetentionDays}
}

// sectionToAPI returns sec as the API answers it: its items are the JSON
// stored, which their api types encoded.
func sectionToAPI(sec store.Section) (api.Section, error) {
	j := api.Section{
		Date:      string(sec.Date),
		Key:       sec.Key,
		Title:     sec.Title,
		Order:     sec.Order,
		Summary:   sec.Summary,
		UpdatedAt: sec.UpdatedAt,
	}
	if err := json.Unmarshal(sec.Items, &j.Items); err != nil {
		return api.Section{}, fmt.Errorf("decoding section %s of %s: %w", sec.Key, sec.Date, err)
	}
	return j, nil
}

// date returns the day a request names: YYYY-MM-DD or today. When it names
// none, it replies with an error and returns false.
func (s *server) date(w http.ResponseWriter, param api.Date) (digest.Date, bool) {
	date, err := s.Desk.Date(param)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return "", false
	}
	return date, true
}

func (s *server) internalError(w http.ResponseWriter, doing string, err error) {
	if errors.Is(err, context.Canceled) {
		return // The client went away.
	}
	s.logger.Error(doing, "error", err)
	writeError(w, http.StatusInternalServerError, err.Error())
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	// A failed write means the client went away: there is nothing to do.
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, api.Error{Error: msg})
}

// writeProblems replies that the request has problems, by field.
func writeProblems(w http.ResponseWriter, p problems.Problems) {
	writeJSON(w, http.StatusUnprocessableEntity, api.Problems{Error: "Some fields are missing or invalid", Problems: p})
}

// decodeBody decodes the JSON body of r, of at most max bytes, into v,
// refusing fields v doesn't have. When it can't, it replies with an error
// and returns false.
func decodeBody(w http.ResponseWriter, r *http.Request, v any, max int64) bool {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "expected a JSON body, with Content-Type: application/json")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, max))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("the body is larger than %d MB", max>>20))
			return false
		}
		writeError(w, http.StatusBadRequest, "invalid JSON: "+strings.TrimPrefix(err.Error(), "json: "))
		return false
	}
	if _, err := d.Token(); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid JSON: more than one value")
		return false
	}
	return true
}

func withHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// spa serves the built web UI. Paths that aren't files in assets get
// index.html, so the UI can route /settings and the days itself.
func spa(assets fs.FS) (http.Handler, error) {
	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return nil, fmt.Errorf("server: loading the web UI: %w", err)
	}
	files := http.FileServerFS(assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(r.URL.Path, "/")
		if info, err := fs.Stat(assets, name); err == nil && info.Mode().IsRegular() && name != "index.html" {
			if strings.HasPrefix(name, "assets/") {
				// Vite names assets after their content.
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(index)
	}), nil
}
