package common

import (
	"fmt"
	"os"
)

type FileEntry struct {
	name     string
	modDate  string
	modClock string
	isDir    bool
	mode     string
}

// GetFileInfo 获取目标目录下的文件
func GetFileInfo(dir string) ([]FileEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fileEntries := make([]FileEntry, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		date, clock := TransTime(info.ModTime())
		fileEntry := FileEntry{
			name:     info.Name(),
			isDir:    info.IsDir(),
			mode:     info.Mode().String(),
			modDate:  date,
			modClock: clock,
		}
		fileEntries = append(fileEntries, fileEntry)
	}
	return fileEntries, nil
}
