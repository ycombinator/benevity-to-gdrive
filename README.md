# benevity-to-gdrive

Downloads donation receipts from Benevity and copies them to Google Drive.

The tool launches a browser, logs into Benevity to download your donation receipts for a given month, then copies them into the mounted Google Drive folder. Google Drive for desktop uploads them automatically. Downloaded temporary files are cleaned up after a successful run.

Receipts are saved under:

```text
~/Library/CloudStorage/GoogleDrive-ycombinator@gmail.com/My Drive/Sync/Benevity Receipts/YYYY/YYYY-MM/
```

Google Drive for desktop must be installed, signed in to this account, and syncing this location. Completing the tool confirms the local copy; cloud synchronization happens separately.

## Usage

```
go run . [YYYY-MM]
```

Or build and run:

```
go build -o benevity-to-gdrive .
./benevity-to-gdrive [YYYY-MM]
```

- **With no arguments** -- uses the current year and month.
- **With a date** -- e.g. `go run . 2026-03` to process receipts for March 2026.
- **`-h` / `--help`** -- prints usage info.
