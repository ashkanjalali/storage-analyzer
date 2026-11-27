export interface FileInfo {
  path: string
  name: string
  size: number
  modified_at: string
}
export interface FolderInfo {
  path: string
  name: string
  size: number
}
export interface Progress {
  current_path: string
  files_scanned: number
  folders_scanned: number
  bytes_scanned: number
  skipped_entries: number
}
export interface ScanResult {
  id: string
  root: string
  total_bytes: number
  file_count: number
  folder_count: number
  skipped_entries: number
  complete: boolean
  duration_ms: number
  largest_files: FileInfo[]
  largest_folders: FolderInfo[]
}
export interface ScanJob {
  id: string
  status: string
  progress: Progress
  result?: ScanResult
  error?: string
}
