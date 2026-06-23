# Oido Google Sheets

Read and write Google Sheets. Authenticated with your own Google OAuth
connection (set up in the extension settings → Connect with Google).

## Setup

1. In Google Cloud, create an OAuth client (type: Web application) and add the
   redirect URI shown by your Oido studio: `https://<studio>/api/oauth/callback`.
2. In the extension settings, paste the **Client ID** and **Client secret**, Save.
3. Click **Connect with Google** and grant access.

## Tools

- `sheets_read_range` — read cell values from an A1 range.
- `sheets_write_range` — overwrite an A1 range with rows of values.
- `sheets_append` — append rows after the last row of a range/table.
- `sheets_create` — create a new spreadsheet.
- `sheets_list_tabs` — list the tab titles in a spreadsheet.
