/*
MCP Learning Server in Go
==========================

This is a simple MCP (Model Context Protocol) server for learning purposes.
MCP allows AI assistants (like Claude) to call "tools" that you define.

Think of it like this:
- You define functions (tools) that do specific things
- AI can discover these tools and call them when needed
- The results are returned to the AI to use in its response

This server includes several example tools to help you learn!
*/

package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// Helper function to create error results
func newErrorResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			mcp.TextContent{
				Type: "text",
				Text: text,
			},
		},
		IsError: true,
	}
}

// ============================================================================
// STEP 1: In-Memory Storage (Simple State)
// ============================================================================

// Note represents a simple note with title and content
type Note struct {
	ID        string
	Title     string
	Content   string
	CreatedAt time.Time
}

// Global notes storage (in a real app, use a database!)
var notes = make(map[string]*Note)
var noteCounter = 0

// ============================================================================
// STEP 2: Define Tool Handlers
// ============================================================================

// calculatorHandler performs basic math operations
// This demonstrates: multiple parameters, enum-like choices, error handling
func calculatorHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	// Extract parameters from the request
	operation, _ := request.Params.Arguments["operation"].(string)
	a, _ := request.Params.Arguments["a"].(float64)
	b, _ := request.Params.Arguments["b"].(float64)

	var result float64
	var symbol string

	switch operation {
	case "add":
		result = a + b
		symbol = "+"
	case "subtract":
		result = a - b
		symbol = "-"
	case "multiply":
		result = a * b
		symbol = "×"
	case "divide":
		if b == 0 {
			return newErrorResult("Error: Cannot divide by zero!"), nil
		}
		result = a / b
		symbol = "÷"
	default:
		return newErrorResult("Unknown operation: " + operation), nil
	}

	text := fmt.Sprintf("%.2f %s %.2f = %.2f", a, symbol, b, result)
	return mcp.NewToolResultText(text), nil
}

// greetHandler generates personalized greetings
// This demonstrates: optional parameters with defaults, string handling
func greetHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	name, _ := request.Params.Arguments["name"].(string)
	style, _ := request.Params.Arguments["style"].(string)

	// Default style if not provided
	if style == "" {
		style = "casual"
	}

	var greeting string
	switch style {
	case "formal":
		greeting = fmt.Sprintf("Good day, %s. It is a pleasure to make your acquaintance.", name)
	case "enthusiastic":
		greeting = fmt.Sprintf("Hey %s!!! 🎉 SO GREAT to see you! How's it going?!", name)
	case "casual":
		greeting = fmt.Sprintf("Hey %s! How are you doing today?", name)
	default:
		greeting = fmt.Sprintf("Hello, %s!", name)
	}

	return mcp.NewToolResultText(greeting), nil
}

// createNoteHandler creates a new note
// This demonstrates: state management, generating IDs
func createNoteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	title, _ := request.Params.Arguments["title"].(string)
	content, _ := request.Params.Arguments["content"].(string)

	noteCounter++
	id := fmt.Sprintf("note_%d", noteCounter)

	note := &Note{
		ID:        id,
		Title:     title,
		Content:   content,
		CreatedAt: time.Now(),
	}
	notes[id] = note

	text := fmt.Sprintf("✅ Note created successfully!\nID: %s\nTitle: %s", id, title)
	return mcp.NewToolResultText(text), nil
}

// listNotesHandler lists all notes
// This demonstrates: returning multiple items, handling empty state
func listNotesHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	if len(notes) == 0 {
		return mcp.NewToolResultText("📝 No notes found. Create one using create_note!"), nil
	}

	var sb strings.Builder
	sb.WriteString("📝 Your Notes:\n\n")

	for _, note := range notes {
		sb.WriteString(fmt.Sprintf("• [%s] %s\n", note.ID, note.Title))
		sb.WriteString(fmt.Sprintf("  Created: %s\n\n", note.CreatedAt.Format(time.RFC1123)))
	}

	return mcp.NewToolResultText(sb.String()), nil
}

// getNoteHandler retrieves a specific note
// This demonstrates: lookup by ID, error handling for missing items
func getNoteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, _ := request.Params.Arguments["id"].(string)

	note, exists := notes[id]
	if !exists {
		return newErrorResult(fmt.Sprintf("❌ Note with ID \"%s\" not found.", id)), nil
	}

	text := fmt.Sprintf("📄 Note: %s\n\n%s\n\n---\nCreated: %s",
		note.Title, note.Content, note.CreatedAt.Format(time.RFC1123))
	return mcp.NewToolResultText(text), nil
}

// deleteNoteHandler deletes a note
// This demonstrates: delete operations, confirmation messages
func deleteNoteHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	id, _ := request.Params.Arguments["id"].(string)

	if _, exists := notes[id]; !exists {
		return newErrorResult(fmt.Sprintf("❌ Note with ID \"%s\" not found.", id)), nil
	}

	delete(notes, id)
	return mcp.NewToolResultText(fmt.Sprintf("🗑️ Note \"%s\" deleted successfully.", id)), nil
}

// getTimeHandler returns current date and time
// This demonstrates: simple tool with no parameters
func getTimeHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	now := time.Now()

	text := fmt.Sprintf("🕐 Current time: %s\n📅 Date: %s\n⏰ Time: %s",
		now.Format(time.RFC1123),
		now.Format("Monday, January 2, 2006"),
		now.Format("15:04:05 MST"))

	return mcp.NewToolResultText(text), nil
}

// echoHandler echoes back a message
// This demonstrates: simple input/output, optional transformation
func echoHandler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	message, _ := request.Params.Arguments["message"].(string)
	uppercase, _ := request.Params.Arguments["uppercase"].(bool)

	result := message
	if uppercase {
		result = strings.ToUpper(message)
	}

	return mcp.NewToolResultText(fmt.Sprintf("Echo: %s", result)), nil
}

// ============================================================================
// STEP 3: Main - Create Server and Register Tools
// ============================================================================

func main() {
	// Create a new MCP server with name and version
	s := server.NewMCPServer(
		"mcp-learning-server",
		"1.0.0",
		server.WithToolCapabilities(true),
	)

	// ========================================================================
	// Register Tool 1: Calculator
	// ========================================================================
	calculatorTool := mcp.NewTool("calculator",
		mcp.WithDescription("Perform basic math operations (add, subtract, multiply, divide)"),
		mcp.WithString("operation",
			mcp.Required(),
			mcp.Description("The math operation to perform"),
			mcp.Enum("add", "subtract", "multiply", "divide"),
		),
		mcp.WithNumber("a",
			mcp.Required(),
			mcp.Description("First number"),
		),
		mcp.WithNumber("b",
			mcp.Required(),
			mcp.Description("Second number"),
		),
	)
	s.AddTool(calculatorTool, calculatorHandler)

	// ========================================================================
	// Register Tool 2: Greet
	// ========================================================================
	greetTool := mcp.NewTool("greet",
		mcp.WithDescription("Generate a personalized greeting message"),
		mcp.WithString("name",
			mcp.Required(),
			mcp.Description("Name of the person to greet"),
		),
		mcp.WithString("style",
			mcp.Description("Style of greeting: formal, casual, or enthusiastic"),
			mcp.Enum("formal", "casual", "enthusiastic"),
		),
	)
	s.AddTool(greetTool, greetHandler)

	// ========================================================================
	// Register Tool 3: Create Note
	// ========================================================================
	createNoteTool := mcp.NewTool("create_note",
		mcp.WithDescription("Create a new note with a title and content"),
		mcp.WithString("title",
			mcp.Required(),
			mcp.Description("Title of the note"),
		),
		mcp.WithString("content",
			mcp.Required(),
			mcp.Description("Content of the note"),
		),
	)
	s.AddTool(createNoteTool, createNoteHandler)

	// ========================================================================
	// Register Tool 4: List Notes
	// ========================================================================
	listNotesTool := mcp.NewTool("list_notes",
		mcp.WithDescription("List all stored notes"),
	)
	s.AddTool(listNotesTool, listNotesHandler)

	// ========================================================================
	// Register Tool 5: Get Note
	// ========================================================================
	getNoteTool := mcp.NewTool("get_note",
		mcp.WithDescription("Get the full content of a specific note by ID"),
		mcp.WithString("id",
			mcp.Required(),
			mcp.Description("The ID of the note to retrieve"),
		),
	)
	s.AddTool(getNoteTool, getNoteHandler)

	// ========================================================================
	// Register Tool 6: Delete Note
	// ========================================================================
	deleteNoteTool := mcp.NewTool("delete_note",
		mcp.WithDescription("Delete a note by ID"),
		mcp.WithString("id",
			mcp.Required(),
			mcp.Description("The ID of the note to delete"),
		),
	)
	s.AddTool(deleteNoteTool, deleteNoteHandler)

	// ========================================================================
	// Register Tool 7: Get Time
	// ========================================================================
	getTimeTool := mcp.NewTool("get_time",
		mcp.WithDescription("Get the current date and time"),
	)
	s.AddTool(getTimeTool, getTimeHandler)

	// ========================================================================
	// Register Tool 8: Echo
	// ========================================================================
	echoTool := mcp.NewTool("echo",
		mcp.WithDescription("Echo back the provided message (useful for testing)"),
		mcp.WithString("message",
			mcp.Required(),
			mcp.Description("The message to echo back"),
		),
		mcp.WithBoolean("uppercase",
			mcp.Description("Convert the message to uppercase"),
		),
	)
	s.AddTool(echoTool, echoHandler)

	// ========================================================================
	// Start the server using stdio transport
	// ========================================================================
	// Stdio means communication happens via stdin/stdout
	// This is how MCP clients (like Claude Desktop) talk to the server
	if err := server.ServeStdio(s); err != nil {
		fmt.Printf("Server error: %v\n", err)
	}
}
