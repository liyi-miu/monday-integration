package main

//import (
//	"bytes"
//	"encoding/json"
//	"fmt"
//	"io"
//	"log"
//	"net/http"
//	"net/url"
//)
//
//package main
//
//import (
//	"bytes"
//	"encoding/json"
//	"fmt"
//	"io"
//	"log"
//	"net/http"
//	"net/url"
//	_ "os"
//)
//
//// IMPORTANT: In a real application, use environment variables for these!
//const MONDAY_CLIENT_ID = "493d0b507bb8e06a7abd74dd5650cbbf"     // <-- PASTE YOUR CLIENT ID HERE
//const MONDAY_CLIENT_SECRET = "896a77c73da92fee680d7fe6a2c8b3be" // <-- PASTE YOUR CLIENT SECRET HERE
//
//const redirectURI = "http://localhost:5080/auth/callback"
//const port = ":5080"
//
//// TokenResponse matches the structure of the JSON response from monday.com
//type TokenResponse struct {
//	AccessToken string `json:"access_token"`
//	TokenType   string `json:"token_type"`
//	Scope       string `json:"scope"`
//}
//
//func main() {
//	if MONDAY_CLIENT_ID == "YOUR_CLIENT_ID" || MONDAY_CLIENT_SECRET == "YOUR_CLIENT_SECRET" {
//		log.Fatal("FATAL: Please replace YOUR_CLIENT_ID and YOUR_CLIENT_SECRET in main.go")
//	}
//
//	// 1. A root handler to serve the index.html front-end
//	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//		http.ServeFile(w, r, "index.html")
//	})
//
//	// 2. The /login handler to start the OAuth flow
//	http.HandleFunc("/login", handleLogin)
//
//	// 3. The /oauth/callback handler to process the redirect from monday.com
//	http.HandleFunc("/auth/callback", handleCallback)
//
//	// 4. *** NEW: Add the handler for our API call test ***
//	http.HandleFunc("/api/me", getMe)
//
//	http.HandleFunc("/api/workspace", getWorkSpaces)
//
//	http.HandleFunc("/api/create-board", createBoard)
//
//	log.Printf("Server starting on http://localhost%s\n", port)
//	if err := http.ListenAndServe(port, nil); err != nil {
//		log.Fatal(err)
//	}
//}
//
//// handleLogin redirects the user to monday.com's authorization page.
//func handleLogin(w http.ResponseWriter, r *http.Request) {
//	// 2. URL-encode the redirect URI
//	encodedRedirectURI := url.QueryEscape(redirectURI)
//
//	// 3. Use the encoded URI in the final URL
//	authURL := fmt.Sprintf(
//		"https://auth.monday.com/oauth2/authorize?client_id=%s&redirect_uri=%s",
//		MONDAY_CLIENT_ID,
//		encodedRedirectURI, // <-- Use the encoded variable here
//	)
//	http.Redirect(w, r, authURL, http.StatusFound)
//}
//
//// handleCallback receives the authorization code and exchanges it for an access token.
//func handleCallback(w http.ResponseWriter, r *http.Request) {
//	code := r.URL.Query().Get("code")
//	if code == "" {
//		http.Error(w, "Error: No code provided", http.StatusBadRequest)
//		return
//	}
//
//	// Prepare the request to exchange the code for a token
//	tokenURL := "https://auth.monday.com/oauth2/token"
//	requestBodyMap := map[string]string{
//		"client_id":     MONDAY_CLIENT_ID,
//		"client_secret": MONDAY_CLIENT_SECRET,
//		"code":          code,
//		"redirect_uri":  redirectURI,
//	}
//	requestBody, _ := json.Marshal(requestBodyMap)
//
//	resp, err := http.Post(tokenURL, "application/json", bytes.NewBuffer(requestBody))
//	if err != nil {
//		http.Error(w, fmt.Sprintf("Error making token request: %s", err), http.StatusInternalServerError)
//		return
//	}
//	defer resp.Body.Close()
//
//	// Read the response from monday.com
//	responseBody, err := io.ReadAll(resp.Body)
//	if err != nil {
//		http.Error(w, "Error reading token response", http.StatusInternalServerError)
//		return
//	}
//
//	// *** NEW PART: Parse the JSON response ***
//	var tokenResponse TokenResponse
//	if err := json.Unmarshal(responseBody, &tokenResponse); err != nil {
//		http.Error(w, "Error parsing JSON", http.StatusInternalServerError)
//		return
//	}
//
//	// Check if the access token is empty
//	if tokenResponse.AccessToken == "" {
//		http.Error(w, "Error: Could not retrieve access token", http.StatusInternalServerError)
//		log.Printf("Received unexpected response: %s", string(responseBody))
//		return
//	}
//
//	// *** MODIFIED PART: Display a success message and the token ***
//	w.Header().Set("Content-Type", "text/html")
//	fmt.Fprintf(w, "<h1>✅ Success!</h1>")
//	fmt.Fprintf(w, "<p>Your Access Token is: <code>%s</code></p>", tokenResponse.AccessToken)
//
//	// Add a link to test an API call
//	testApiLink := fmt.Sprintf(`<p><a href="/api/me?token=%s">Click here to test an API call (get user info)</a></p>`, tokenResponse.AccessToken)
//
//	fmt.Fprint(w, testApiLink)
//
//	testWorkspaceLink := fmt.Sprintf(`<p><a href="/api/workspace?token=%s">Click here to test an API call get work space</a></p>`, tokenResponse.AccessToken)
//	fmt.Fprint(w, testWorkspaceLink)
//
//	testCreateBoardLink := fmt.Sprintf(`<p><a href="/api/create-board?token=%s">Click here to test an API call create space</a></p>`, tokenResponse.AccessToken)
//	fmt.Fprint(w, testCreateBoardLink)
//}
//
//// handleApiCall uses the access token to make a GraphQL API call to monday.com
//func handleApiCall(w http.ResponseWriter, r *http.Request, query string) {
//	// NOTE: In a real app, you would not pass the token in the URL.
//	// You would store it securely in a user session or database.
//	token := r.URL.Query().Get("token")
//	if token == "" {
//		http.Error(w, "Error: Token is missing", http.StatusBadRequest)
//		return
//	}
//
//	apiURL := "https://api.monday.com/v2"
//
//	// Create a new request
//	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer([]byte(query)))
//	if err != nil {
//		http.Error(w, "Error creating API request", http.StatusInternalServerError)
//		return
//	}
//
//	// Set necessary headers
//	req.Header.Set("Content-Type", "application/json")
//	req.Header.Set("Authorization", token) // The token is sent as a Bearer token
//
//	// Execute the request
//	client := &http.Client{}
//	resp, err := client.Do(req)
//	if err != nil {
//		http.Error(w, "Error executing API request", http.StatusInternalServerError)
//		return
//	}
//	defer resp.Body.Close()
//
//	// Read the response and write it back to the user
//	responseBody, _ := io.ReadAll(resp.Body)
//	w.Header().Set("Content-Type", "application/json")
//	w.Write(responseBody)
//}
//
//func getWorkSpaces(w http.ResponseWriter, r *http.Request) {
//	//query := `{"query": "query {boards {id workspace {id name} name }}"}`
//	query := `{"query": "query {workspaces {id name kind description }}"}`
//	handleApiCall(w, r, query)
//}
//
//func createBoard(w http.ResponseWriter, r *http.Request) {
//	// 1. Define the mutation with variables
//	query := `mutation CreateBoard($boardName: String!, $workspaceId: ID!) {
//      create_board(board_name: $boardName, board_kind: public, workspace_id: $workspaceId) {
//          id
//      }
//  }`
//
//	// 2. Create a map for the variables
//	variables := map[string]interface{}{
//		"boardName":   "my board",
//		"workspaceId": "2231349",
//	}
//
//	// 3. Create the full request body (query + variables)
//	requestBody := map[string]interface{}{
//		"query":     query,
//		"variables": variables,
//	}
//
//	// You would then marshal requestBody into a JSON string to send in your API call
//	jsonBody, _ := json.Marshal(requestBody)
//	handleApiCall(w, r, string(jsonBody))
//}
//
//func getMe(w http.ResponseWriter, r *http.Request) {
//	// A simple GraphQL query to get the current user's info
//	query := `{"query": "query { me { id name email } }"}`
//
//	handleApiCall(w, r, query)
//}
