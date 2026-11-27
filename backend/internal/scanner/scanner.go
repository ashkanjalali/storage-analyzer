package scanner

import (
	"container/heap"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

func Scan(ctx context.Context, cfg Config, progress ProgressFunc) (Result, error) {
	started := time.Now()
	if cfg.TopFiles <= 0 {
		cfg.TopFiles = 100
	}
	if cfg.TopFolders <= 0 {
		cfg.TopFolders = 100
	}

	root, err := filepath.Abs(cfg.Root)
	if err != nil {
		return Result{}, err
	}
	rootInfo, err := os.Lstat(root)
	if err != nil {
		return Result{}, fmt.Errorf("open scan root: %w", err)
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return Result{}, fmt.Errorf("scan root must be a real directory")
	}

	result := Result{
		Root: root, Complete: true,
		LargestFiles: []FileInfo{},
		LargestFolders: []FolderInfo{},
	}
	folderSizes := make(map[string]int64)
	files := &fileHeap{}
	heap.Init(files)

	var lastProgress time.Time
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			result.SkippedEntries++
			result.Complete = false
			if path == root {
				return walkErr
			}
			return nil
		}
		if entry == nil {
			return nil
		}

		info, infoErr := entry.Info()
		if infoErr != nil {
			result.SkippedEntries++
			result.Complete = false
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Do not follow symlinks. This also avoids scanning outside the chosen root.
		if info.Mode()&os.ModeSymlink != 0 {
			return nil
		}

		if entry.IsDir() {
			result.FolderCount++
			folderSizes[path] = 0
		} else if info.Mode().IsRegular() {
			size := info.Size()
			result.FileCount++
			result.TotalBytes += size
			parent := filepath.Dir(path)

			// Add the file size to every ancestor up to and including the root.
			for dir := parent; ; dir = filepath.Dir(dir) {
				folderSizes[dir] += size
				if dir == root || filepath.Dir(dir) == dir {
					break
				}
			}

			addLargest(files, FileInfo{
				Path: path, Name: info.Name(), Size: size, Modified: info.ModTime(),
			}, cfg.TopFiles)
		}

		now := time.Now()
		if progress != nil && (now.Sub(lastProgress) >= 250*time.Millisecond) {
			progress(Progress{
				CurrentPath: path, FilesScanned: result.FileCount,
				FoldersScanned: result.FolderCount, BytesScanned: result.TotalBytes,
				SkippedEntries: result.SkippedEntries,
			})
			lastProgress = now
		}
		return nil
	})
	if err != nil {
		return result, err
	}

	for path, size := range folderSizes {
		result.LargestFolders = append(result.LargestFolders, FolderInfo{
			Path: path, Name: filepath.Base(path), Size: size,
		})
	}
	sort.Slice(result.LargestFolders, func(i, j int) bool {
		return result.LargestFolders[i].Size > result.LargestFolders[j].Size
	})
	if len(result.LargestFolders) > cfg.TopFolders {
		result.LargestFolders = result.LargestFolders[:cfg.TopFolders]
	}

	for files.Len() > 0 {
		result.LargestFiles = append(result.LargestFiles, heap.Pop(files).(FileInfo))
	}
	sort.Slice(result.LargestFiles, func(i, j int) bool {
		return result.LargestFiles[i].Size > result.LargestFiles[j].Size
	})

	result.DurationMs = time.Since(started).Milliseconds()
	if progress != nil {
		progress(Progress{
			FilesScanned: result.FileCount, FoldersScanned: result.FolderCount,
			BytesScanned: result.TotalBytes, SkippedEntries: result.SkippedEntries,
		})
	}
	return result, nil
}
