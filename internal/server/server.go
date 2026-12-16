// Package server assembles the HTTP routes for the application.
package server

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"bookmarks/internal/bookmark"
	"bookmarks/internal/push"
	"bookmarks/internal/science"
)

// Renderer renders a named template to w.
type Renderer interface {
	Render(w io.Writer, name string, data any) error
}

// AuthHandler serves the login/logout routes.
type AuthHandler interface {
	LoginForm(w http.ResponseWriter, r *http.Request)
	Login(w http.ResponseWriter, r *http.Request)
	Logout(w http.ResponseWriter, r *http.Request)
}

func NewMux(bookmarks *bookmark.Handler, pushes *push.Handler, auth AuthHandler, protect, rateLimit func(http.Handler) http.Handler, authed func(*http.Request) bool, renderer Renderer, ping func(context.Context) error, staticDir, secret string, logger *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(staticDir))))

	mux.HandleFunc("GET /healthz", healthCheck(ping))

	mux.HandleFunc("GET /login", auth.LoginForm)
	mux.HandleFunc("POST /login", auth.Login)
	mux.HandleFunc("POST /logout", auth.Logout)

	mux.HandleFunc("GET /{$}", homePage(renderer, logger, authed))
	mux.HandleFunc("GET /jwt-decoder", toolPage(renderer, logger, "jwt-decoder"))
	handleScience(mux, renderer, paperLock{secret: secret}, rateLimit, logger)

	mux.HandleFunc("GET /push-notifications", pushes.Page)
	mux.HandleFunc("GET /sw.js", pushes.ServiceWorker)
	mux.HandleFunc("GET /push/manifest.webmanifest", pushes.Manifest)
	mux.Handle("GET /push/static/", pushes.Static())
	mux.Handle("POST /push/subscribe", rateLimit(http.HandlerFunc(pushes.Subscribe)))
	mux.HandleFunc("POST /push/unsubscribe", pushes.Unsubscribe)
	mux.HandleFunc("POST /push/topics", pushes.Topics)
	mux.Handle("POST /push/send", rateLimit(http.HandlerFunc(pushes.Send)))

	mux.Handle("GET /bookmarks", protect(http.HandlerFunc(bookmarks.Page)))
	mux.Handle("GET /bookmarks/list", protect(http.HandlerFunc(bookmarks.List)))
	mux.Handle("POST /bookmarks", protect(http.HandlerFunc(bookmarks.Create)))
	mux.Handle("GET /bookmarks/new", protect(http.HandlerFunc(bookmarks.NewForm)))
	mux.Handle("GET /bookmarks/{id}", protect(http.HandlerFunc(bookmarks.Row)))
	mux.Handle("GET /bookmarks/{id}/edit", protect(http.HandlerFunc(bookmarks.EditForm)))
	mux.Handle("GET /bookmarks/{id}/confirm-delete", protect(http.HandlerFunc(bookmarks.ConfirmDelete)))
	mux.Handle("PUT /bookmarks/{id}", protect(http.HandlerFunc(bookmarks.Update)))
	mux.Handle("DELETE /bookmarks/{id}", protect(http.HandlerFunc(bookmarks.Delete)))

	return mux
}

func homePage(renderer Renderer, logger *slog.Logger, authed func(*http.Request) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := map[string]any{"LoggedIn": authed(r)}
		if err := renderer.Render(w, "home", data); err != nil {
			logger.Error("render template", "template", "home", "error", err)
		}
	}
}

func toolPage(renderer Renderer, logger *slog.Logger, name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := renderer.Render(w, name, nil); err != nil {
			logger.Error("render template", "template", name, "error", err)
		}
	}
}

// handleScience adds the menu of levels and the paper routes for every level,
// such as /p3-science.
func handleScience(mux *http.ServeMux, renderer Renderer, lock paperLock, rateLimit func(http.Handler) http.Handler, logger *slog.Logger) {
	mux.HandleFunc("GET /science", scienceHome(renderer, logger))
	for _, level := range science.Levels() {
		mux.HandleFunc("GET "+level.Path(), scienceList(level, renderer, logger))
		mux.HandleFunc("GET "+level.Path()+"/{number}", sciencePaper(level, renderer, lock, logger))
		mux.Handle("POST "+level.Path()+"/{number}/unlock", rateLimit(scienceUnlock(level, renderer, lock, logger)))
		mux.HandleFunc("POST "+level.Path()+"/{number}/answers", scienceAnswers(level, lock, logger))
	}
}

func scienceHome(renderer Renderer, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := renderer.Render(w, "science-home", science.Levels()); err != nil {
			logger.Error("render template", "template", "science-home", "error", err)
		}
	}
}

func scienceList(level science.Level, renderer Renderer, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := renderer.Render(w, "science-list", level); err != nil {
			logger.Error("render template", "template", "science-list", "error", err)
		}
	}
}

func sciencePaper(level science.Level, renderer Renderer, lock paperLock, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		paper, ok := requestedPaper(level, r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		// Always ask the server, so that a locked paper is not shown from a cache.
		w.Header().Set("Cache-Control", "no-cache")
		if !lock.unlocked(r, paper) {
			renderLock(w, renderer, logger, paper, "")
			return
		}
		if err := renderer.Render(w, "science-paper", paper); err != nil {
			logger.Error("render template", "template", "science-paper", "error", err)
		}
	}
}

func scienceUnlock(level science.Level, renderer Renderer, lock paperLock, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		paper, ok := requestedPaper(level, r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4096)
		if !paper.Open() && !paper.CheckPassword(r.PostFormValue("password")) {
			w.WriteHeader(http.StatusUnauthorized)
			renderLock(w, renderer, logger, paper, "That password is not right for this paper. Please try again.")
			return
		}
		lock.unlock(w, r, paper)
		http.Redirect(w, r, paper.Path(), http.StatusSeeOther)
	}
}

func renderLock(w http.ResponseWriter, renderer Renderer, logger *slog.Logger, paper science.Paper, message string) {
	data := map[string]any{"Paper": paper, "Error": message}
	if err := renderer.Render(w, "science-lock", data); err != nil {
		logger.Error("render template", "template", "science-lock", "error", err)
	}
}

func scienceAnswers(level science.Level, lock paperLock, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		paper, ok := requestedPaper(level, r)
		if !ok {
			http.NotFound(w, r)
			return
		}
		if !lock.unlocked(r, paper) {
			http.Error(w, "this paper is locked", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if err := json.NewEncoder(w).Encode(paper.Answers()); err != nil {
			logger.Error("write science answers", "error", err)
		}
	}
}

// requestedPaper finds the paper named by the {number} part of the URL.
func requestedPaper(level science.Level, r *http.Request) (science.Paper, bool) {
	number, err := strconv.Atoi(r.PathValue("number"))
	if err != nil {
		return science.Paper{}, false
	}
	return level.Find(number)
}

func healthCheck(ping func(context.Context) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := ping(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	}
}
