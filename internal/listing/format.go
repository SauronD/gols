package listing

import (
	"bufio"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/rivo/uniseg"
)

type FormatOptions struct {
	Long          bool
	HumanReadable bool
	Terminal      bool
	Width         int
	Color         bool
}

// 返回东八区的日期和时间(时-分-秒)
func TransTime(t time.Time) (string, string) {
	loc := time.FixedZone("CST", 8*3600)
	date := t.In(loc).Format("2006-01-02")
	clock := t.In(loc).Format("15:04:05")
	return date, clock
}

// 格式化输出
func FormatFiles(files []FileEntry, opt FormatOptions, log *slog.Logger) int {

	w := bufio.NewWriter(os.Stdout)

	switch {
	// 一行为一个文件的完整输出
	case opt.Long:
		writeLong(w, files, opt.HumanReadable, opt.Color)
		// 在终端输出，且仅输出文件(目录名)
	case opt.Terminal && opt.Width > 0 && len(files) > 0:
		writeColumns(w, files, opt.Width, opt.Color)
		// 单列输出
	default:
		for _, f := range files {
			fmt.Fprintln(w, displayName(f, opt.Color))
		}
	}
	if err := w.Flush(); err != nil {
		log.Error("写入输出失败", "err", err)
		return 1
	}
	return 0
}

// 输出一行格式：GNU长格式
func writeLong(w io.Writer, files []FileEntry, humanReadable bool, color bool) {
	sizes := make([]string, len(files))
	width := 0
	for i, f := range files {
		// 整理每个文件的大小(B/KB)
		sizes[i] = formatSize(f.size, humanReadable)
		width = max(width, len(sizes[i]))
	}
	for i, f := range files {
		fmt.Fprintf(w, "%s %*s %s %s %s\n",
			f.mode,
			width, sizes[i],
			f.modDate, f.modClock,
			displayName(f, color),
		)
	}
}

// formatSize 转换文件大小格式
func formatSize(size int64, humanReadable bool) string {
	if !humanReadable || size < 1024 {
		return strconv.FormatInt(size, 10)
	}
	const units = "KMGTPE"
	n := uint64(size)
	divisor := uint64(1024)
	unit := 0
	// 计算最大单位，向上取整：1023K+1->1MB
	for (n-1)/divisor+1 >= 1024 {
		divisor *= 1024
		unit++
	}
	// 小于10时保留一位小数，向上取整：1537->1.6k;
	whole, remainder := n/divisor, n%divisor
	if whole < 10 {
		tenths := whole*10 + (remainder*10+divisor-1)/divisor
		if tenths < 100 {
			return fmt.Sprintf("%d.%d%c", tenths/10, tenths%10, units[unit])
		}
	}
	// 大于等于10时，向上取整保留到整数位；9.9k+1->10K
	rounded := (n-1)/divisor + 1
	return fmt.Sprintf("%d%c", rounded, units[unit])
}

// 每列打印文件名
func writeColumns(w io.Writer, files []FileEntry, width int, color bool) {
	const gap = 2
	n := len(files)
	nameWidths := make([]int, n)
	for i, f := range files {
		nameWidths[i] = uniseg.StringWidth(f.name)
	}
	// 从多列往少列尝试，选第一个能放进窗口的布局
	for cols := min(n, width/gap+1); cols >= 1; cols-- {
		rows := (n + cols - 1) / cols
		actualCols := (n + rows - 1) / rows
		colWidths := make([]int, actualCols)
		for i, nameWidth := range nameWidths {
			col := i / rows
			colWidths[col] = max(colWidths[col], nameWidth)
		}
		needed := gap * (actualCols - 1)
		for _, colWidth := range colWidths {
			needed += colWidth
		}
		// 当前列数无法放进窗口
		if actualCols > 1 && needed > width {
			continue
		}
		for row := 0; row < rows; row++ {
			for i := row; i < n; i += rows {
				io.WriteString(w, displayName(files[i], color))
				if i+rows < n {
					padding := colWidths[i/rows] - nameWidths[i] + gap
					io.WriteString(w, strings.Repeat(" ", padding))
				}
			}
			io.WriteString(w, "\n")
		}
		return

	}
}
func displayName(f FileEntry, color bool) string {
	if color && f.isDir {
		// 目录使用蓝色显示
		return "\x1b[94m" + f.name + "\x1b[39m"
	}
	return f.name
}
