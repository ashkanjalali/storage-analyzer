package scanner

import "time"

type Config struct {
	Root       string
	TopFiles   int
	TopFolders int
}

type FileInfo struct {
	Path     string    `json:"path"`
	Name     string    `json:"name"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified_at"`
}

type FolderInfo struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
}

type Progress struct {
	CurrentPath    string `json:"current_path"`
	FilesScanned   uint64 `json:"files_scanned"`
	FoldersScanned uint64 `json:"folders_scanned"`
	BytesScanned   int64  `json:"bytes_scanned"`
	SkippedEntries uint64 `json:"skipped_entries"`
}

type Result struct {
	ID             string       `json:"id"`
	Root           string       `json:"root"`
	TotalBytes     int64        `json:"total_bytes"`
	FileCount      uint64       `json:"file_count"`
	FolderCount    uint64       `json:"folder_count"`
	SkippedEntries uint64       `json:"skipped_entries"`
	Complete       bool         `json:"complete"`
	DurationMs     int64        `json:"duration_ms"`
	LargestFiles   []FileInfo   `json:"largest_files"`
	LargestFolders []FolderInfo `json:"largest_folders"`
}

type ProgressFunc func(Progress)
