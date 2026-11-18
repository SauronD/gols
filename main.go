package main

// windows平台下的ls：支持powershell/cmd
import (
	"fmt"
	"os"

	flag "github.com/spf13/pflag"
)

func main() {
	// 定义布尔标志：长名称为 "all"，短名称为 "a"
	showAll := flag.BoolP("all", "a", false, "显示隐藏文件")

	// 定义布尔标志：长名称为 "long"，短名称为 "l"
	longFormat := flag.BoolP("long", "l", false, "长格式输出")

	//
	humanReadable := flag.BoolP("human-readable", "h", false, "人类可读格式")

	// 解析命令行参数
	flag.Parse()

	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}
	if flag.NArg() > 1 {
		fmt.Fprintln(os.Stderr, "用法:ls [选项] [目录]")
		os.Exit(2)
	}

	fmt.Printf("all:%v\nlong:%v\nhuman-reabable:%v\ndir:%s\n", *showAll, *longFormat, *humanReadable, dir)

}
