package listing

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"syscall"
)

type FileEntry struct {
	name     string
	modDate  string
	modClock string
	isDir    bool
	mode     string
	size     int64
}

type winFileID struct {
	vol   uint32
	index uint64
}

// GetFileInfo 获取目标目录下的文件
func GetFileInfo(log *slog.Logger, dir string, showAll bool, longFormat bool) ([]FileEntry, int) {

	log.Debug("开始读取目录:", "dir", dir)

	entries, err := os.ReadDir(dir)
	if err != nil {
		log.Error("读取目录失败:", "err", err)
		return nil, 1
	}
	fileEntries := make([]FileEntry, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			log.Error("读取文件失败:", "file", entry.Name(), "err", err)
			continue
		}
		// 当前文件为隐藏文件,并且不要求展示所有文件时跳过
		if !showAll && isWindowsHidden(info) {
			continue
		}

		date, clock := TransTime(info.ModTime())
		fileEntry := FileEntry{
			name:     info.Name(),
			isDir:    info.IsDir(),
			mode:     info.Mode().String(),
			modDate:  date,
			modClock: clock,
			size:     info.Size(),
		}
		if fileEntry.isDir && longFormat {
			childDirPath := filepath.Join(dir, fileEntry.name)
			fileEntry.size, err = geiDirSize(childDirPath, log)
			if err != nil {
				log.Error("统计目录占用大小出错", "dir", childDirPath, "err", err)
				return nil, 1
			}
		}

		fileEntries = append(fileEntries, fileEntry)
	}

	return fileEntries, 0
}

// isWindowsHidden 当该文件为隐藏是返回true
func isWindowsHidden(info os.FileInfo) bool {
	attrs, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && (attrs.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN) != 0
}

func geiDirSize(dir string, log *slog.Logger) (int64, error) {
	var total int64
	// 对硬链接去重
	seen := map[winFileID]struct{}{}

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			// 读取出错，跳过当前错误继续处理
			log.Error("读取目录大小失败", "err", err)
			return nil
		}
		// 继续递归
		if !d.Type().IsRegular() {
			return nil
		}
		// 检查硬链接，打开出错则直接返回
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		var fileInfo syscall.ByHandleFileInformation
		if err := syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &fileInfo); err == nil {
			if fileInfo.NumberOfLinks > 1 {
				id := winFileID{
					vol:   fileInfo.VolumeSerialNumber,
					index: (uint64(fileInfo.FileIndexHigh) << 32) | uint64(fileInfo.FileIndexLow),
				}
				if _, exists := seen[id]; exists {
					return nil
				}
				seen[id] = struct{}{}
			}
			total += (int64(fileInfo.FileSizeHigh) << 32) | int64(fileInfo.FileSizeLow)
			return nil
		}
		return nil
	})

	return total, err
}
