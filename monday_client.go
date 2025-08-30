// monday_client.go
// This file handles all OAuth and GraphQL communication with Monday.com.

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

// MondayClient manages interactions with the Monday.com API.
type MondayClient struct {
	oauthConfig *oauth2.Config
	token       *oauth2.Token // Stores the user's access token.
	httpClient  *http.Client  // Standard HTTP client for making requests.
}

// NewMondayClient creates a new client.
func NewMondayClient(config *oauth2.Config) *MondayClient {
	return &MondayClient{
		oauthConfig: config,
	}
}

// GetAuthCodeURL returns the URL for the user to authorize the application.
func (c *MondayClient) GetAuthCodeURL() string {
	return c.oauthConfig.AuthCodeURL("", oauth2.AccessTypeOffline)
}

// IsAuthenticated checks if we have a valid access token.
func (c *MondayClient) IsAuthenticated() bool {
	return c.token != nil && c.token.Valid()
}

// ExchangeCodeForToken gets an access token from Monday.com and returns it.
func (c *MondayClient) ExchangeCodeForToken(ctx context.Context, code string) (*oauth2.Token, error) {
	token, err := c.oauthConfig.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("oauth exchange failed: %w", err)
	}

	if token.Expiry.IsZero() {
		token.Expiry = time.Now().Add(time.Hour * 1)
		log.Println("WARN: Token expiry not provided, setting it to 1 hour.")
	}

	// Set the token on the client instance so it can be used immediately.
	c.SetToken(ctx, token)

	return token, nil
}

// SetToken configures the client with a provided token.
func (c *MondayClient) SetToken(ctx context.Context, token *oauth2.Token) {
	c.token = token
	// The oauth2 library provides an HTTP client that automatically
	// adds the "Authorization: Bearer <token>" header to all requests.
	c.httpClient = c.oauthConfig.Client(ctx, c.token)
	log.Println("INFO: Monday client configured with a token.")
}

// --- GraphQL Helper ---

// makeGraphQLRequest sends a request to the Monday.com API and decodes the response.
func (c *MondayClient) makeGraphQLRequest(ctx context.Context, query string, variables map[string]interface{}, responseData interface{}) error {
	if c.httpClient == nil {
		return fmt.Errorf("client not authenticated")
	}

	apiURL := "https://api.monday.com/v2"

	// Construct the GraphQL request body
	requestBodyMap := map[string]interface{}{
		"query": query,
	}
	if variables != nil {
		requestBodyMap["variables"] = variables
	}

	jsonBody, err := json.Marshal(requestBodyMap)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	// Create and execute the HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute http request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("api request failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}

	// Decode the response. We also check for GraphQL-level errors.
	var fullResponse struct {
		Data   interface{} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	fullResponse.Data = responseData // Point the Data field to our target struct

	if err := json.NewDecoder(resp.Body).Decode(&fullResponse); err != nil {
		return fmt.Errorf("failed to decode api response: %w", err)
	}

	if len(fullResponse.Errors) > 0 {
		return fmt.Errorf("graphql error: %s", fullResponse.Errors[0].Message)
	}

	return nil
}

// --- Structs for GraphQL responses ---

type Board struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	WorkspaceId string `json:"workspace_id"`
}

type Workspace struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Boards []Board `json:"boards"`
}

// --- GraphQL API Calls ---

// GetWorkspacesAndBoards fetches workspaces and their nested boards.
func (c *MondayClient) GetWorkspacesAndBoards(ctx context.Context) ([]Workspace, error) {
	query := `query {workspaces {id name kind description }}`

	// The GraphQL response is wrapped in a "data" object.
	var response struct {
		Workspaces []Workspace `json:"workspaces"`
	}

	err := c.makeGraphQLRequest(ctx, query, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("get workspaces failed: %w", err)
	}

	return response.Workspaces, nil
}

// GetWorkspacesAndBoards fetches workspaces and their nested boards.
func (c *MondayClient) GetBoards(ctx context.Context) ([]Board, error) {
	query := `query {boards {id name workspace_id }}`

	// The GraphQL response is wrapped in a "data" object.
	var response struct {
		Boards []Board `json:"boards"`
	}

	err := c.makeGraphQLRequest(ctx, query, nil, &response)
	if err != nil {
		return nil, fmt.Errorf("get boards failed: %w", err)
	}

	return response.Boards, nil
}

type Column struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Type  string `json:"type"`
}

// --- Add these two new methods to your MondayClient ---

// GetBoardColumns fetches all columns for a specific board and returns them in a map for easy lookup.
// GetBoardColumns fetches all columns for a specific board and returns them in a map
// keyed by the column's Title for easy lookup by name.
func (c *MondayClient) GetBoardColumns(ctx context.Context, boardID int64) (map[string]Column, error) {
	query := `query($boardID: [ID!]) { boards(ids: $boardID) { columns { id title type } } }`

	variables := map[string]interface{}{
		"boardID": []int64{boardID},
	}

	var response struct {
		Boards []struct {
			Columns []Column `json:"columns"`
		} `json:"boards"`
	}

	err := c.makeGraphQLRequest(ctx, query, variables, &response)
	if err != nil {
		return nil, fmt.Errorf("get board columns failed: %w", err)
	}

	if len(response.Boards) == 0 {
		return nil, fmt.Errorf("board with ID %d not found", boardID)
	}

	// Key the map by the column Title (name) instead of ID.
	columnMap := make(map[string]Column)
	for _, col := range response.Boards[0].Columns {
		columnMap[col.Title] = col
	}

	return columnMap, nil
}

// CreateItemData holds the input for creating a new item.
type CreateItemData struct {
	BoardID int64
	Name    string
	Email   string
	Phone   string
}

// CreateBoardColumn creates a new column on a board.
func (c *MondayClient) CreateBoardColumn(ctx context.Context, boardID int64, title string, columnType string) (Column, error) {
	// Note: The 'columnType' must be a valid Monday.com ColumnType enum, e.g., "email", "phone", "text".
	mutation := `mutation($boardID: ID!, $title: String!, $columnType: ColumnType!) {
        create_column(board_id: $boardID, title: $title, column_type: $columnType) {
            id
            title
            type
        }
    }`

	variables := map[string]interface{}{
		"boardID":    boardID,
		"title":      title,
		"columnType": columnType,
	}

	var response struct {
		CreateColumn Column `json:"create_column"`
	}

	err := c.makeGraphQLRequest(ctx, mutation, variables, &response)
	if err != nil {
		return Column{}, fmt.Errorf("create column failed: %w", err)
	}

	log.Printf("INFO: Successfully created column '%s' on board %d.\n", title, boardID)
	return response.CreateColumn, nil
}

// CreateBoardItem checks for required columns by name, creates them if they don't exist,
// and then creates a new item on the board with the correct data in the correct columns.
func (c *MondayClient) CreateBoardItem(ctx context.Context, data CreateItemData) (MondayItem, error) {
	// STEP 1: Fetch all existing columns for the board.
	existingColumns, err := c.GetBoardColumns(ctx, data.BoardID)
	if err != nil {
		return MondayItem{}, err
	}

	// This map will hold the final, correct IDs for the columns we need to populate.
	columnIDs := make(map[string]string)

	// STEP 2: Define the columns we need by NAME and check if they exist.
	requiredColumns := map[string]string{
		"Email": "email", // Key is the Title (Name), Value is the Type
		"Phone": "phone",
	}

	for title, colType := range requiredColumns {
		column, exists := existingColumns[title]
		if !exists {
			// The column does NOT exist by name, so we create it.
			log.Printf("WARN: Column with name '%s' not found on board %d. Creating it now.", title, data.BoardID)
			newColumn, createErr := c.CreateBoardColumn(ctx, data.BoardID, title, colType)
			if createErr != nil {
				return MondayItem{}, fmt.Errorf("failed to create required column '%s': %w", title, createErr)
			}
			// Store the new column's ID for later use.
			columnIDs[title] = newColumn.ID
		} else {
			// The column already exists, so we just store its ID.
			columnIDs[title] = column.ID
		}
	}

	// STEP 3: Build the mutation with the dynamically found (or created) column IDs.
	mutation := `
        mutation($boardID: ID!, $itemName: String!, $columnValues: JSON!) {
            create_item (board_id: $boardID, item_name: $itemName, column_values: $columnValues) {
                id
                name
            }
        }`

	// Use the IDs we just collected to build the column values map.
	columnValuesMap := map[string]interface{}{
		columnIDs["Email"]: map[string]string{"email": data.Email, "text": data.Email},
		columnIDs["Phone"]: map[string]string{"phone": data.Phone, "country": "US"},
	}
	columnValuesJSON, err := json.Marshal(columnValuesMap)
	if err != nil {
		return MondayItem{}, fmt.Errorf("failed to marshal column values: %w", err)
	}

	variables := map[string]interface{}{
		"boardID":      data.BoardID,
		"itemName":     data.Name,
		"columnValues": string(columnValuesJSON),
	}

	var response struct {
		CreateItem MondayItem `json:"create_item"`
	}

	err = c.makeGraphQLRequest(ctx, mutation, variables, &response)
	if err != nil {
		return MondayItem{}, fmt.Errorf("create item failed: %w", err)
	}

	return response.CreateItem, nil
}
