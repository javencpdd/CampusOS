// Command campusos-mcp serves an approved public library over stdio.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/campusos/CampusOS/internal/connectors/mcp"
)

func main() {
	client, err := mcp.New(os.Getenv("CAMPUSOS_MCP_URL"), os.Getenv("CAMPUSOS_MCP_TOKEN"))
	if err != nil {
		fmt.Fprintln(os.Stderr, "Set CAMPUSOS_MCP_URL and CAMPUSOS_MCP_TOKEN to an approved site and service credential.")
		os.Exit(2)
	}
	if err = client.Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "MCP stream closed with an error.")
		os.Exit(1)
	}
}
