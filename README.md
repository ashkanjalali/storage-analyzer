# Storage Analyzer

Local Windows storage analyzer with a Go backend and React + TypeScript frontend.

## Requirements
- Go 1.22+
- Node.js 20+

## Run the backend
```powershell
cd backend
go run ./cmd/server
```
The API listens on `http://localhost:8080`.

## Run the frontend
In another terminal:
```powershell
cd frontend
npm install
npm run dev
```
Open the URL printed by Vite (usually http://localhost:5173).

## Notes
- The scanner calculates recursive folder sizes and keeps only the largest files/folders in memory.
- It skips inaccessible entries and symbolic links.
- Scanning can take a while on large drives.
- This starter does not delete files yet. Deletion should be added only after implementing strict server-side path validation and Windows Recycle Bin support.
- The API currently accepts local directory paths. Keep the backend bound to localhost; do not expose it to your network.
