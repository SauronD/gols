package main

// windows平台下的ls：支持powershell/cmd
import (
	"fmt"

	flag "github.com/spf13/pflag"
)

func main() {
	// 定义布尔标志：长名称为 "all"，短名称为 "a"
	showAll := flag.BoolP("all", "a", false, "Do not ignore entries starting with .")

	// 定义布尔标志：长名称为 "long"，短名称为 "l"
	longFormat := flag.BoolP("long", "l", false, "Use a long listing format")

	// 解析命令行参数
	flag.Parse()

	fmt.Println(*showAll, *longFormat)
}
