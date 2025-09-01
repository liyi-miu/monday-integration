// server.go
// Sets up the HTTP server, routes, and handlers.

package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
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

// handleCreateItem decodes a JSON request with a dynamic map of column data to create a new item.
func (s *Server) handleCreateItem() http.HandlerFunc {
	// This request struct matches the flexible JSON payload we expect from the frontend.
	// It uses the ColumnData struct defined in your monday_client.go file.
	type createItemRequest struct {
		BoardID      int64                 `json:"BoardID"`
		Name         string                `json:"Name"`
		GroupName    string                `json:"GroupName"`
		ColumnValues map[string]ColumnData `json:"ColumnValues"`
	}

	return func(w http.ResponseWriter, r *http.Request) {
		if !s.monday.IsAuthenticated() {
			s.respondError(w, http.StatusUnauthorized, "Not authenticated")
			return
		}

		// Decode the incoming JSON payload into our request struct.
		var req createItemRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			s.respondError(w, http.StatusBadRequest, "Invalid JSON request body")
			return
		}

		// Basic validation for the incoming data.
		if req.BoardID <= 0 || req.Name == "" {
			s.respondError(w, http.StatusBadRequest, "BoardID and Name are required fields.")
			return
		}

		// The request struct's shape matches CreateItemData, so we can use its fields directly.
		itemData := CreateItemData{
			BoardID:      req.BoardID,
			Name:         req.Name,
			ColumnValues: req.ColumnValues,
			GroupName:    req.GroupName,
		}

		// Call the client to create the item using the flexible data structure.
		newItem, err := s.monday.CreateBoardItem(r.Context(), itemData)
		if err != nil {
			log.Printf("ERROR: Failed to create Monday.com item: %v", err)
			s.respondError(w, http.StatusInternalServerError, err.Error())
			return
		}

		log.Printf("INFO: Successfully created item with ID %s on board %d", newItem.ID, itemData.BoardID)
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
