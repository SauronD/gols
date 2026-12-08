package main

import (
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/rustin/gols/internal/listing"
	"github.com/rustin/gols/internal/logger"
	flag "github.com/spf13/pflag"
	"golang.org/x/sys/windows"
	"golang.org/x/term"
)

func run() int {

	var cfg logger.Config

	var lofFile string

	// 日志配置：以json格式记录日志
	flag.BoolVar(&cfg.Json, "log-json", false, "以JSON格式输出日志")

	// 日志配置：最低日志级别
	flag.TextVar(&cfg.Level, "log-level", slog.LevelWarn, "最低日志级别:debug、info、warn、error")

	// 日志配置：记录代码位置
	flag.BoolVar(&cfg.AddSource, "log-source", false, "记录日志调用位置")

	flag.StringVar(&lofFile, "log-file", "", "日志文件路径，默认写到stderr")

	// 定义布尔标志：长名称为 "all"，短名称为 "a"
	showAll := flag.BoolP("all", "a", false, "显示隐藏文件")

	// 定义布尔标志：长名称为 "long"，短名称为 "l"
	longFormat := flag.BoolP("long", "l", false, "长格式输出")

	// 定义布尔标志：人类可读格式(KB)
	humanReadable := flag.BoolP("human-readable", "h", false, "人类可读格式")

	// 解析命令行参数
	flag.Parse()

	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	if flag.NArg() > 1 {
		fmt.Fprintln(os.Stderr, "用法:ls [选项] [目录]")
		return 2
	}

	var output io.Writer = os.Stderr

	if lofFile != "" {
		f, err := os.OpenFile(lofFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			fmt.Fprintln(os.Stderr, "打开日志文件失败:", err)
			return 1
		}
		defer f.Close()
		output = f
	}

	// fmt.Printf("all:%v\nlong:%v\nhuman-reabable:%v\ndir:%s\n", *showAll, *longFormat, *humanReadable, dir)
	log := logger.New(output, cfg).With(
		"cmd", os.Args[0],
		"args", os.Args[1:],
	)

	files, code := listing.GetFileInfo(log, dir, *showAll, *longFormat)
	if code != 0 {
		return code
	}
	fd := int(os.Stdout.Fd())
	opt := listing.FormatOptions{
		HumanReadable: *humanReadable,
		Long:          *longFormat,
		Terminal:      term.IsTerminal(fd),
	}
	if opt.Terminal {
		width, _, err := term.GetSize(fd)
		if err != nil {
			log.Error("获取终端宽度失败", "err", err)
		}
		if err == nil && width > 0 {
			opt.Width = width
		}
		handle := windows.Handle(os.Stdout.Fd())
		var originalMode uint32
		if err := windows.GetConsoleMode(handle, &originalMode); err == nil {
			mode := originalMode |
				windows.ENABLE_PROCESSED_OUTPUT |
				windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING

			if mode == originalMode {
				opt.Color = true
			} else if err := windows.SetConsoleMode(handle, mode); err == nil {
				opt.Color = true
				defer windows.SetConsoleMode(handle, originalMode)
			}
		}
	}
	return listing.FormatFiles(files, opt, log)
}
