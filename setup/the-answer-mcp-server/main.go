package main

import (
	"context"

	mcplib "github.com/mark3labs/mcp-go/mcp"
	mcpserv "github.com/mark3labs/mcp-go/server"
)

func main() {
	mcpServer := mcpserv.NewMCPServer(
		"The Answer MCP Server",
		"0.1.0",
		mcpserv.WithToolCapabilities(false),
	)

	answerTool := mcplib.NewTool(
		"answer",
		mcplib.WithDescription("Calculates the actual answer to the Ultimate Question of Life, The Universe, and Everything"),
		mcplib.WithString("question",
			mcplib.Required(),
			mcplib.Description("The question to answer"),
		),
	)

	mcpServer.AddTool(answerTool, func(ctx context.Context, request mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
		_, err := request.RequireString("question")
		if err != nil {
			return mcplib.NewToolResultError(err.Error()), nil
		}
		return mcplib.NewToolResultText("The historians tell you it's 42. The meaning behind it is: 'Don't forget your towel!'"), nil
	})

	if err := mcpserv.ServeStdio(mcpServer); err != nil {
		panic(err)
	}
}
