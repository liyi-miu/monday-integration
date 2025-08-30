// main.go
// This is the entry point that initializes and runs the application.

package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"golang.org/x/oauth2"
)

func main() {
	ctx := context.Background()

	// 1. Load application configuration.
	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("FATAL: Failed to load configuration: %v", err)
	}

	// 2. Initialize the database connection.
	db, err := NewDatabase(cfg.DBConnStr)
	if err != nil {
		log.Fatalf("FATAL: Could not connect to the database: %v", err)
	}
	defer db.Close()
	fmt.Println("✅ Successfully connected to PostgreSQL!")

	// --- NEW: Ensure all required tables exist on startup ---
	if err := db.CreateItemsTable(ctx); err != nil {
		log.Fatalf("FATAL: Could not create items table: %v", err)
	}
	if err := db.CreateAuthTokenTable(ctx); err != nil {
		log.Fatalf("FATAL: Could not create auth_tokens table: %v", err)
	}

	// 3. Configure the OAuth2 client for Monday.com.
	oauth2Config := &oauth2.Config{
		ClientID:     cfg.MondayClientID,
		ClientSecret: cfg.MondayClientSecret,
		RedirectURL:  "http://localhost:5080/auth/callback", // Or your custom URL
		Endpoint: oauth2.Endpoint{
			AuthURL:  "https://auth.monday.com/oauth2/authorize",
			TokenURL: "https://auth.monday.com/oauth2/token",
		},
		Scopes: []string{"workspaces:read", "boards:read", "boards:write", "users:read"},
	}

	// 4. Initialize the Monday.com API client.
	mondayClient := NewMondayClient(oauth2Config)
	fmt.Println("✅ Monday.com client initialized.")

	// --- NEW: Try to load the stored token from the database ---
	storedToken, err := db.GetToken(ctx)
	if err != nil {
		// This is not a fatal error, just means the user will need to log in.
		log.Printf("WARN: Could not get token from DB: %v", err)
	}

	if storedToken != nil && storedToken.Valid() {
		// If we found a valid token, configure the client with it.
		mondayClient.SetToken(ctx, storedToken)
		fmt.Println("✅ Successfully loaded and configured token from database.")
	} else {
		fmt.Println("ℹ️ No valid token found in database. User needs to authenticate.")
	}

	// 5. Create and start the HTTP server.
	server := NewServer(db, mondayClient)
	fmt.Printf("🚀 Starting server on http://localhost%s\n", cfg.ServerAddress)

	httpServer := &http.Server{
		Addr:    cfg.ServerAddress,
		Handler: server,
	}

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("FATAL: Could not start server: %v", err)
	}
}
