// server.go
// Sets up the HTTP server, routes, and handlers.

package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"strconv"
)

// Server holds dependencies for our HTTP server.
type Server struct {
	db        *Database
	monday    *MondayClient
	router    *http.ServeMux
	templates *template.Template
}

// NewServer creates and configures a new server.
func NewServer(db *Database, monday *MondayClient) *Server {
	s := &Server{
		db:     db,
		monday: monday,
		router: http.NewServeMux(),
	}
	s.templates = template.Must(template.ParseGlob("templates/*.html"))
	s.routes()
	return s
}

// routes sets up all the application's routes.
func (s *Server) routes() {
	s.router.HandleFunc("GET /", s.handleIndex())
	s.router.HandleFunc("GET /auth/monday", s.handleAuthMonday())
	s.router.HandleFunc("GET /auth/callback", s.handleAuthMondayCallback())

	// --- New/Updated API Routes ---
	s.router.HandleFunc("GET /api/workspaces-and-boards", s.handleGetWorkspacesAndBoards())
	s.router.HandleFunc("GET /api/boards", s.handleBoards())
	s.router.HandleFunc("POST /api/create-item", s.handleCreateItem())
	s.router.HandleFunc("POST /api/sync-board/{boardID}", s.handleSyncBoard()) // Kept for testing
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

// --- Page Rendering Handlers ---

func (s *Server) handleIndex() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := struct {
			IsAuthenticated bool
		}{
			IsAuthenticated: s.monday.IsAuthenticated(),
		}
		s.templates.ExecuteTemplate(w, "index.html", data)
	}
}

// --- Auth Handlers ---

func (s *Server) handleAuthMonday() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		url := s.monday.GetAuthCodeURL()
		http.Redirect(w, r, url, http.StatusTemporaryRedirect)
	}
}

func (s *Server) handleAuthMondayCallback() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			s.respondError(w, http.StatusBadRequest, "Authorization code not found")
			return
		}
		_, err := s.monday.ExchangeCodeForToken(r.Context(), code)
		if err != nil {
			log.Printf("ERROR: Could not exchange code for token: %v", err)
			s.respondError(w, http.StatusInternalServerError, "Failed to get access token")
			return
		}

		http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
	}
}

// --- API Handlers ---

// handleGetWorkspacesAndBoards fetches workspaces and their boards for the UI.
func (s *Server) handleGetWorkspacesAndBoards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.monday.IsAuthenticated() {
			s.respondError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}
		workspaces, err := s.monday.GetWorkspacesAndBoards(r.Context())
		if err != nil {
			s.respondError(w, http.StatusInternalServerError, "Failed to fetch workspaces and boards")
			return
		}
		s.respondJSON(w, http.StatusOK, workspaces)
	}
}

func (s *Server) handleBoards() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.monday.IsAuthenticated() {
			s.respondError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}
		workspaces, err := s.monday.GetBoards(r.Context())
		if err != nil {
			s.respondError(w, http.StatusInternalServerError, "Failed to fetch workspaces and boards")
			return
		}
		s.respondJSON(w, http.StatusOK, workspaces)
	}
}

// handleCreateItem handles the form submission to create a new item.
func (s *Server) handleCreateItem() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.monday.IsAuthenticated() {
			s.respondError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}

		// Parse the form data from the request body.
		if err := r.ParseForm(); err != nil {
			s.respondError(w, http.StatusBadRequest, "Invalid form data")
			return
		}

		boardIDStr := r.FormValue("boardId")
		boardID, err := strconv.ParseInt(boardIDStr, 10, 64)
		if err != nil {
			s.respondError(w, http.StatusBadRequest, "Invalid Board ID")
			return
		}

		// Create the data struct to pass to the Monday client.
		itemData := CreateItemData{
			BoardID: boardID,
			Name:    r.FormValue("name"),
			Email:   r.FormValue("email"),
			Phone:   r.FormValue("phone"),
		}

		// Call the client to create the item.
		newItem, err := s.monday.CreateBoardItem(r.Context(), itemData)
		if err != nil {
			log.Printf("ERROR: Failed to create Monday.com item: %v", err)
			s.respondError(w, http.StatusInternalServerError, "Failed to create item")
			return
		}

		log.Printf("INFO: Successfully created item %d on board %d", newItem.ID, boardID)
		s.respondJSON(w, http.StatusCreated, newItem)
	}
}

// handleSyncBoard is kept for testing purposes.
func (s *Server) handleSyncBoard() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// ... (implementation is the same as before)
	}
}

// --- JSON Helper Functions ---

func (s *Server) respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func (s *Server) respondError(w http.ResponseWriter, code int, message string) {
	s.respondJSON(w, code, map[string]string{"error": message})
}
