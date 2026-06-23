package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type handler struct{}

type ReadRangeArgs struct {
	SpreadsheetID string `json:"spreadsheet_id" jsonschema:"Spreadsheet ID (from its URL)"`
	Range         string `json:"range" jsonschema:"A1 range, e.g. Sheet1!A1:C10"`
}

type WriteRangeArgs struct {
	SpreadsheetID string     `json:"spreadsheet_id" jsonschema:"Spreadsheet ID"`
	Range         string     `json:"range" jsonschema:"A1 range to overwrite, e.g. Sheet1!A1"`
	Values        [][]string `json:"values" jsonschema:"Rows of cell values to write"`
}

type AppendArgs struct {
	SpreadsheetID string     `json:"spreadsheet_id" jsonschema:"Spreadsheet ID"`
	Range         string     `json:"range" jsonschema:"A1 range/table to append after, e.g. Sheet1!A1"`
	Values        [][]string `json:"values" jsonschema:"Rows of cell values to append"`
}

type CreateArgs struct {
	Title string `json:"title" jsonschema:"Title of the new spreadsheet"`
}

type ListTabsArgs struct {
	SpreadsheetID string `json:"spreadsheet_id" jsonschema:"Spreadsheet ID"`
}

func textResult(s string) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: s}}}
}

func errResult(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Error: " + err.Error()}}, IsError: true}
}

// toInterface converts [][]string args into the [][]interface{} the API wants.
func toInterface(rows [][]string) [][]interface{} {
	out := make([][]interface{}, len(rows))
	for i, r := range rows {
		cells := make([]interface{}, len(r))
		for j, c := range r {
			cells[j] = c
		}
		out[i] = cells
	}
	return out
}

func (h *handler) Read(ctx context.Context, _ *mcp.CallToolRequest, a ReadRangeArgs) (*mcp.CallToolResult, any, error) {
	rows, err := ReadRange(ctx, a.SpreadsheetID, a.Range)
	if err != nil {
		return errResult(err), nil, nil
	}
	if len(rows) == 0 {
		return textResult("No data in range."), nil, nil
	}
	var b strings.Builder
	for _, r := range rows {
		cells := make([]string, len(r))
		for i, c := range r {
			cells[i] = fmt.Sprint(c)
		}
		b.WriteString(strings.Join(cells, "\t"))
		b.WriteString("\n")
	}
	return textResult(b.String()), nil, nil
}

func (h *handler) Write(ctx context.Context, _ *mcp.CallToolRequest, a WriteRangeArgs) (*mcp.CallToolResult, any, error) {
	n, err := WriteRange(ctx, a.SpreadsheetID, a.Range, toInterface(a.Values))
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf("Updated %d cells.", n)), nil, nil
}

func (h *handler) Append(ctx context.Context, _ *mcp.CallToolRequest, a AppendArgs) (*mcp.CallToolResult, any, error) {
	n, err := AppendRows(ctx, a.SpreadsheetID, a.Range, toInterface(a.Values))
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf("Appended %d cells.", n)), nil, nil
}

func (h *handler) Create(ctx context.Context, _ *mcp.CallToolRequest, a CreateArgs) (*mcp.CallToolResult, any, error) {
	id, err := CreateSpreadsheet(ctx, a.Title)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult(fmt.Sprintf("Created spreadsheet %q (id: %s)", a.Title, id)), nil, nil
}

func (h *handler) ListTabs(ctx context.Context, _ *mcp.CallToolRequest, a ListTabsArgs) (*mcp.CallToolResult, any, error) {
	tabs, err := ListTabs(ctx, a.SpreadsheetID)
	if err != nil {
		return errResult(err), nil, nil
	}
	return textResult("Tabs: " + strings.Join(tabs, ", ")), nil, nil
}

// RunMCPServer registers tools and serves over stdio.
func RunMCPServer() {
	h := &handler{}
	server := mcp.NewServer(&mcp.Implementation{Name: "oido-gsheets", Version: "1.0.0"}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "sheets_read_range",
		Description: "Read cell values from an A1 range of a spreadsheet.",
	}, h.Read)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "sheets_write_range",
		Description: "Overwrite an A1 range with rows of values.",
	}, h.Write)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "sheets_append",
		Description: "Append rows after the last row of a range/table.",
	}, h.Append)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "sheets_create",
		Description: "Create a new spreadsheet and return its ID.",
	}, h.Create)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "sheets_list_tabs",
		Description: "List the sheet (tab) titles in a spreadsheet.",
	}, h.ListTabs)

	log.Println("Oido Google Sheets MCP Server starting on stdio...")
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
