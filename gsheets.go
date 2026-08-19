package main

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/oauth2"
	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

// sheetsService builds a Sheets client from the injected access token.
func sheetsService(ctx context.Context) (*sheets.Service, error) {
	tok := os.Getenv("GOOGLE_ACCESS_TOKEN")
	if tok == "" {
		return nil, fmt.Errorf("not connected: GOOGLE_ACCESS_TOKEN is empty — open the extension settings and click Connect with Google")
	}
	ts := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: tok})
	return sheets.NewService(ctx, option.WithTokenSource(ts))
}

// ReadRange returns the cell values of an A1 range.
func ReadRange(ctx context.Context, spreadsheetID, rng string) ([][]interface{}, error) {
	svc, err := sheetsService(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := svc.Spreadsheets.Values.Get(spreadsheetID, rng).Context(ctx).Do()
	if err != nil {
		return nil, err
	}
	return resp.Values, nil
}

// WriteRange overwrites an A1 range with the given rows (USER_ENTERED parsing).
func WriteRange(ctx context.Context, spreadsheetID, rng string, values [][]interface{}) (int64, error) {
	svc, err := sheetsService(ctx)
	if err != nil {
		return 0, err
	}
	resp, err := svc.Spreadsheets.Values.Update(spreadsheetID, rng, &sheets.ValueRange{Values: values}).
		ValueInputOption("USER_ENTERED").Context(ctx).Do()
	if err != nil {
		return 0, err
	}
	return resp.UpdatedCells, nil
}

// AppendRows appends rows after the last row of a range/table.
func AppendRows(ctx context.Context, spreadsheetID, rng string, values [][]interface{}) (int64, error) {
	svc, err := sheetsService(ctx)
	if err != nil {
		return 0, err
	}
	resp, err := svc.Spreadsheets.Values.Append(spreadsheetID, rng, &sheets.ValueRange{Values: values}).
		ValueInputOption("USER_ENTERED").Context(ctx).Do()
	if err != nil {
		return 0, err
	}
	if resp.Updates != nil {
		return resp.Updates.UpdatedCells, nil
	}
	return 0, nil
}

// CreateSpreadsheet creates a new spreadsheet and returns its ID.
func CreateSpreadsheet(ctx context.Context, title string) (string, error) {
	svc, err := sheetsService(ctx)
	if err != nil {
		return "", err
	}
	ss, err := svc.Spreadsheets.Create(&sheets.Spreadsheet{
		Properties: &sheets.SpreadsheetProperties{Title: title},
	}).Context(ctx).Do()
	if err != nil {
		return "", err
	}
	return ss.SpreadsheetId, nil
}

// ListTabs returns the sheet (tab) titles in a spreadsheet.
func ListTabs(ctx context.Context, spreadsheetID string) ([]string, error) {
	svc, err := sheetsService(ctx)
	if err != nil {
		return nil, err
	}
	ss, err := svc.Spreadsheets.Get(spreadsheetID).Fields("sheets.properties.title").Context(ctx).Do()
	if err != nil {
		return nil, err
	}
	var tabs []string
	for _, s := range ss.Sheets {
		if s.Properties != nil {
			tabs = append(tabs, s.Properties.Title)
		}
	}
	return tabs, nil
}
