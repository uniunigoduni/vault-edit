# vault-edit

vault-edit is a small CLI and Web UI for editing Markdown files in an Obsidian vault stored on Google Drive.

It reloads the current Google Drive folder whenever you navigate, so you can browse folders, create folders, create Markdown files, and edit Markdown files against the latest Drive state. It does not auto-discover Obsidian vaults. On first setup, you choose the vault root from your Google Drive folder list.

## Features

- The `vault-edit` command has no command-line options, except `--test` to launch [Test Mode](#test-mode).
- The Web UI starts automatically when the CLI starts.
- The Web UI displays only the local-network URL.
- The Web UI prefers port `18231`; if that port is busy, it tries `18232` through `18280`.
- The Web UI requires a login password. The password is stored in `vault-edit_data/web_password.txt`.
- PWA manifest and service worker files are included.
- All generated files live beside the executable in `vault-edit_data/`.
- Only `.md` files are editable. Non-Markdown files are listed but ignored when selected.

## Test Mode

```powershell
.\dist\vault-edit.exe --test
```

Starting vault-edit with the `--test` flag runs it in a self-contained test/verification mode:

- All data is stored under `vault-edit_data_test/` next to the executable, completely separate from the normal `vault-edit_data/`. A normal launch (no flag) never reads or writes this folder.
- A dummy vault folder is seeded on first run with a few sample Markdown files and one non-Markdown file, and is read/written through a local-filesystem implementation of the same Drive API interface the real Google Drive client uses, so newly added features keep working in test mode without extra mocking.
- Google OAuth is skipped entirely: dummy `oauth_client.json`/`token.json` files are written so the app boots straight into the Explorer, and no network calls to Google are ever made.
- The dummy folder persists between test-mode runs so you can verify that edits survive a restart. To start over, delete `vault-edit_data_test/`.

## Synchronization Model

Synchronization is vault-edit's defining feature. It grew out of not wanting to rely on the usual third-party Google Drive sync tools.

vault-edit is not a full local sync client for Google Drive. It does not keep a complete local copy of the vault. Instead, it asks the Google Drive API for the current state whenever it needs fresh information.

Every time you open a folder in Explorer, vault-edit reloads that folder from Google Drive. The folders, Markdown files, and other files shown on screen are the current Drive listing, classified and sorted at that moment. The list is also reloaded when you return to Explorer and after saves.

When you open an existing Markdown file, vault-edit downloads the current file content and metadata from Google Drive. It keeps a snapshot of the file ID, filename, modified time, checksum, and parent folder so it can detect conflicts later.

When saving an existing file, vault-edit fetches the Drive metadata and sibling filenames again before updating the original file. If the original file was deleted after editing began, was updated from another device, or now conflicts with another file of the same name, vault-edit does not overwrite the original target. Instead, it saves the current edited content as a new file in the same folder.

Conflict names use the smallest free number, such as `name.md`, `name (2).md`, and `name (3).md`. The same numbering rule is used for new Markdown files and new folders when a name already exists.

This is not real-time sync and it does not merge conflicting edits. When a conflict happens, vault-edit prefers keeping both versions on Drive instead of silently discarding one. Any cleanup or merge is left for the user to review after saving.

## Data Folder

vault-edit creates `vault-edit_data/` next to the executable.

That folder contains files such as:

- `oauth_client.json`: the OAuth client JSON downloaded from Google Cloud
- `token.json`: the OAuth refresh token
- `config.json`: the selected vault root
- `web_settings.json`: settings such as the selected theme and language
- `web_password.txt`: the Web UI login password
- `web_port.json`: the current Web UI URL information
- `auth_url.txt`: the OAuth authorization URL

Delete `vault-edit_data/` to reset authentication, vault settings, Web UI password, and other generated local files. If vault-edit cannot write beside the executable, startup fails with an error.

## Build

Go 1.23 or newer is required. Node.js and npm are required when rebuilding the Web UI editor bundle.

```powershell
npm install
npm run build:web
go build -o dist\vault-edit.exe .\cmd\vaultedit
```

On Linux or macOS:

```sh
npm install
npm run build:web
go build -o dist/vault-edit ./cmd/vaultedit
```

## Run

```powershell
.\dist\vault-edit.exe
```

There are no command-line options, except `--test` (see [Test Mode](#test-mode)). Any other argument exits the program.

When the app starts, the CLI header shows the Web UI URL and the path to the Web UI password file.

When started without a TTY, such as from systemd, vault-edit skips the CLI/TUI and runs the Web UI only. In that mode it stays running until the service is stopped, and prints the Web UI URL and password-file path to stdout, which can be checked with tools such as `journalctl -u vault-edit`.

## First-Time Setup

The steps below are for a normal (non-test-mode) run.

On first run, vault-edit needs a Google OAuth client JSON file.

1. Open Google Cloud Console.
   https://console.cloud.google.com/

2. Create a project or select an existing project.

3. Enable the Google Drive API.
   https://console.cloud.google.com/apis/library/drive.googleapis.com

4. Configure the OAuth consent screen.
   https://console.cloud.google.com/auth/overview

   If the app remains in Testing, add your own Google account to Test users.

5. Create an OAuth client ID.
   https://console.cloud.google.com/auth/clients

   Choose `Desktop app` as the application type. Download the JSON after creating it.

6. Put the downloaded JSON next to the executable at:

   ```text
   vault-edit_data/oauth_client.json
   ```

7. Start OAuth from the CLI or the Web UI.

Reference: Google's Desktop app OAuth documentation
https://developers.google.com/identity/protocols/oauth2/native-app

## OAuth

OAuth uses the Desktop app loopback flow. When OAuth starts, vault-edit opens a temporary callback server on `127.0.0.1`.

Some terminals wrap or truncate the CLI authorization URL when you click it. If that happens, start OAuth from the Web UI or copy the full URL from `vault-edit_data/auth_url.txt`.

If you authenticate in a browser on the same machine, Google's redirect to the `127.0.0.1` callback returns to vault-edit automatically.

If you authenticate from the Web UI on another local-network device, open the authorization page from the Web UI. After Google redirects the browser to a `127.0.0.1` error page, copy the full URL from the browser address bar, paste it into the Web UI OAuth field, and press `Complete OAuth`. This creates `token.json` without CLI interaction or SSH port forwarding.

Google's Device flow is designed for separate-device authorization, but for Google Drive it only supports limited scopes such as `drive.file` and `drive.appdata`. vault-edit needs the full Drive scope to list and edit an existing vault, so it continues to use the Desktop app OAuth client JSON.

If vault-edit is running on a remote machine over SSH and you want to authenticate from the CLI only, forward the callback port shown when OAuth starts:

```sh
ssh -L <port>:127.0.0.1:<port> <user>@<host>
```

After `token.json` exists, you can use the Web UI from another device on the local network.

## Choosing the Vault Root

After OAuth, choose the vault root from the Google Drive folder list. vault-edit does not search for Obsidian vaults automatically.

The selected vault root is saved in `vault-edit_data/config.json`. To choose again, use reset in the CLI, use Reset in the Web UI, or delete `vault-edit_data/`.

## CLI Controls

The main controls are arrow keys and Enter.

- `Up` / `Down`: move through items
- `Enter`: open or run the selected item
- `Right`: jump to "create a new md file in this folder"
- `Left`: unassigned in Explorer
- `Ctrl+C`: quit

Explorer entries are ordered as follows:

1. Go to parent folder
2. Create a child folder in this folder
3. Child folders
4. Create a new md file in this folder
5. `.md` files
6. Other files

At the vault root, the folder label is shown as `Current folder: <folder name> (root folder)`. If you move up from the first item at the root, the `vault-edit` title in the header becomes selected. Press Enter there to open the title menu. The title menu includes `Language`, OAuth reset, and root folder reset.

On first interactive CLI startup, vault-edit asks you to choose a language. The choice is saved in `vault-edit_data/web_settings.json`.

## Editor

The CLI editor colors only Markdown heading lines in green, and long lines wrap to the terminal width. The Web UI editor uses a locally bundled CodeMirror 6 editor for Markdown coloring, cursor positioning, selection, and wrapping without a separate preview pane.

Move above the first line to choose `Save` or `Back`. Choosing `Back` asks whether to discard changes first.

## Web UI

The Web UI starts when the CLI starts. Open the URL shown in the CLI header.

- Use the LAN URL shown by the CLI.

If another device cannot connect, check Windows Firewall or your router settings. The Web UI is meant for trusted local networks. Do not expose it directly to the internet.

The Web UI supports:

- Folder navigation
- Folder creation
- Markdown file creation
- Markdown editing
- Save
- Discard
- Server-saved theme selection from 35 built-in themes
- Server-saved language selection from the `Language` setting
- Resizable left Explorer column on desktop-sized screens
- Clickable version history from the version label next to the app title
- OAuth and vault setting reset
- Logout

When the editor has unsaved changes, opening another file, navigating folders, going back, logging out, or resetting settings opens a Web UI confirmation dialog. The dialog lets you choose `Save and exit`, `Exit without saving`, or `Cancel`. Closing the tab, reloading, or leaving the page through browser navigation uses the browser's built-in unsaved-change confirmation.

On mobile-sized screens, Explorer and Editor are separate views. On wider screens, they are shown together.

## Instant Diary

Instant Diary is a built-in feature that automatically creates and organizes daily diary files. **It is disabled by default.**

Enable and configure it from the Web UI settings menu (⚙) via "📔 Instant Diary".

- **Enable**: the toggle at the top of the dialog turns the feature on. While off, the background ticker does nothing and the diary icon is not shown in the topbar.
- **Root folder**: the base folder where diaries are saved (default: `diary`).
- **Template file**: an optional vault-relative path to a template file used for new diaries.

Once enabled, the backend checks every 5 minutes for as long as the vault-edit process runs (even with no Web UI tab open) and:

- Creates today's diary at `rootFolder/YYYY-MM/YYYY-MM-DD.md` if it doesn't exist yet (using the template file's content, if configured).
- Archives old `YYYY-MM` folders from a previous year into `YYYY/YYYY-MM`.

Enabling the feature also shows a 📔 icon in the topbar; clicking it opens the diary list view, with a divider between days. Rows open the same way as any other file in the existing Explorer/Editor. The "Create today's diary" button always creates a new file, appending a numbered suffix (e.g. `YYYY-MM-DD (2).md`) if one already exists for today.

Statistics such as total character counts and streak days are not implemented, since computing them would require downloading every diary file's content from Google Drive on every view, which gets expensive as the diary grows.

## Diagnostics (Web UI)

The settings menu (⚙) provides **診断ログを保存** (browser JSON) and **サーバーログを保存** (authenticated server ZIP). The two logs share session, operation, and request IDs so stalled edit/draft/API flows can be traced across the network.

- The browser records edit events, draft saves, API round trips, navigation, connectivity, event-loop delays, and a heartbeat every 15 seconds while visible. Failed uploads are retained locally and retried.
- The Go server records API timings, draft store lock/write steps and file-save stages as structured JSONL in `vault-edit_data/diagnostics/`, with rotation and seven-day retention. The same structured events are also written to stderr (captured by journald when running under systemd).
- Diagnostics intentionally exclude note contents, file names, cookies, OAuth tokens and request bodies.
- Instrumentation does not change draft save ordering, retries, or timeout behavior.

The browser retains the latest 450 events and discards older ones when full. Downloading server logs requires an authenticated Web UI session and only exports the allow-listed diagnostics files.

## PWA

The Web UI includes a PWA manifest and service worker.

If your browser allows it, open the Web UI and use "Install app" or "Add to Home Screen". Some browsers restrict service workers and PWA installation on plain HTTP except for `localhost`. Keep that browser limitation in mind when using the LAN URL from another device.

## Unsupported

- File deletion
- Folder deletion
- Editing non-Markdown files
- Editing local folders outside Google Drive
- Internet-facing Web UI authentication

## Tests

```sh
go test ./...
```

The tests cover behavior such as:

- Google Drive query construction
- Folder and file classification
- Explorer entry ordering
- Right-key jump behavior
- Conflict filename generation
- Folder rename-on-create behavior
- Settings directory resolution
