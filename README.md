# MCP Learning Server (Go) 🎓

A simple **Model Context Protocol (MCP)** server written in Go for learning purposes.

## 🤔 What is MCP?

**Model Context Protocol (MCP)** is an open protocol that allows AI assistants (like Claude) to securely connect to external tools and data sources.

Think of it like this:
```
┌─────────────┐     MCP Protocol      ┌─────────────────┐
│   Claude    │ ◄──────────────────► │  Your MCP Server │
│  (AI Client)│                       │   (Your Tools)   │
└─────────────┘                       └─────────────────┘
```

- **You** define tools (functions) that do specific things
- **AI** discovers these tools and decides when to call them
- **Results** are returned to the AI to use in responses

## 🛠️ Available Tools in This Server

| Tool | Description | Parameters |
|------|-------------|------------|
| `calculator` | Basic math operations | `operation` (add/subtract/multiply/divide), `a`, `b` |
| `greet` | Personalized greetings | `name`, `style` (formal/casual/enthusiastic) |
| `create_note` | Create a new note | `title`, `content` |
| `list_notes` | List all notes | none |
| `get_note` | Get a note by ID | `id` |
| `delete_note` | Delete a note | `id` |
| `get_time` | Current date/time | none |
| `echo` | Echo a message | `message`, `uppercase` (optional) |

## 🚀 Getting Started

### Prerequisites
- Go 1.21 or later installed

### Step 1: Build the Server

```bash
cd c:\Users\nehap\keploy\mcp-learning-server
go mod tidy
go build -o mcp-server.exe .
```

### Step 2: Test with MCP Inspector

The easiest way to test is using the MCP Inspector (a web-based testing tool):

```bash
npx @modelcontextprotocol/inspector .\mcp-server.exe
```

This opens a browser where you can:
- See all available tools
- Test each tool with different inputs
- View responses in real-time

### Step 3: Use with Claude Desktop

Add this to your Claude Desktop config file:

**Windows:** `%APPDATA%\Claude\claude_desktop_config.json`

```json
{
  "mcpServers": {
    "learning-server": {
      "command": "C:\\Users\\nehap\\mcp-learning-server\\mcp-server.exe"
    }
  }
}
```

Then restart Claude Desktop. You can now ask Claude to:
- "Calculate 15 times 23"
- "Create a note about my meeting tomorrow"
- "List all my notes"
- "What time is it?"

## 📖 Understanding the Code

### How MCP Tools Work

Each tool has 3 parts:

```go
// 1. TOOL DEFINITION - What the tool looks like
tool := mcp.NewTool("tool_name",
    mcp.WithDescription("What this tool does"),
    mcp.WithString("param1", mcp.Required(), mcp.Description("...")),
    mcp.WithNumber("param2", mcp.Description("...")),
)

// 2. HANDLER FUNCTION - What the tool does
func handler(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
    // Get parameters
    param1 := request.Params.Arguments["param1"].(string)
    
    // Do something
    result := doSomething(param1)
    
    // Return result
    return mcp.NewToolResultText(result), nil
}

// 3. REGISTRATION - Connect them together
server.AddTool(tool, handler)
```

### Code Structure

```
main.go
├── Note struct         # Data model for notes
├── notes map           # In-memory storage
├── Tool Handlers       # Functions that do the work
│   ├── calculatorHandler
│   ├── greetHandler
│   ├── createNoteHandler
│   ├── listNotesHandler
│   ├── getNoteHandler
│   ├── deleteNoteHandler
│   ├── getTimeHandler
│   └── echoHandler
└── main()              # Creates server & registers tools
```

## 🎯 Learning Exercises

Try these to deepen your understanding:

### Exercise 1: Add a Random Number Tool
Create a tool that generates random numbers:
```go
mcp.NewTool("random",
    mcp.WithDescription("Generate a random number"),
    mcp.WithNumber("min", mcp.Required()),
    mcp.WithNumber("max", mcp.Required()),
)
```

### Exercise 2: Add Word Counter
Create a tool that counts words in text:
```go
mcp.NewTool("count_words",
    mcp.WithDescription("Count words in text"),
    mcp.WithString("text", mcp.Required()),
)
```

### Exercise 3: Add Note Search
Create a tool that searches notes by keyword:
```go
mcp.NewTool("search_notes",
    mcp.WithDescription("Search notes by keyword"),
    mcp.WithString("query", mcp.Required()),
)
```

### Exercise 4: Add Update Note
Create a tool to update an existing note's content.

## 🔍 How Communication Works

MCP uses **JSON-RPC 2.0** over **stdio** (stdin/stdout):

```
Client (Claude) → stdin  → Your Server
Client (Claude) ← stdout ← Your Server
```

Example message flow:
```json
// Client asks: "What tools do you have?"
→ {"jsonrpc":"2.0","method":"tools/list","id":1}

// Server responds with tool list
← {"jsonrpc":"2.0","result":{"tools":[...]},"id":1}

// Client calls a tool
→ {"jsonrpc":"2.0","method":"tools/call","params":{"name":"calculator","arguments":{"operation":"add","a":5,"b":3}},"id":2}

// Server returns result
← {"jsonrpc":"2.0","result":{"content":[{"type":"text","text":"5.00 + 3.00 = 8.00"}]},"id":2}
```

## 📚 Key Concepts

| Concept | Description |
|---------|-------------|
| **Tool** | A function the AI can call (like `calculator`) |
| **Handler** | The Go function that executes when a tool is called |
| **Transport** | How messages are sent (stdio = stdin/stdout) |
| **Schema** | Definition of what parameters a tool accepts |

## 🐛 Troubleshooting

**"go: command not found"**
- Install Go from https://go.dev/dl/

**"module not found"**
- Run `go mod tidy` to download dependencies

**Server doesn't respond**
- MCP servers don't output to terminal directly
- Use MCP Inspector to test: `npx @modelcontextprotocol/inspector .\mcp-server.exe`

**Changes not working**
- Rebuild: `go build -o mcp-server.exe .`
- Restart Claude Desktop after config changes

## 📚 Resources

- [MCP Official Docs](https://modelcontextprotocol.io/)
- [MCP Go SDK](https://github.com/mark3labs/mcp-go)
- [MCP Specification](https://spec.modelcontextprotocol.io/)

## 📝 License

MIT - Feel free to use for learning!
