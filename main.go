package main

import (
	"fmt"
	"os"
	"strings"
)

// 命令行小工具
// 目前只在win10系统测试通过

func main() {
	// 初始化cmd_map
	initData()

	// 没有输入命令时候，显示帮助
	if len(os.Args) == 1 {
		CMDHelp(CMD)
		return
	}

	cmd_s := strings.ToLower(os.Args[1])
	// 输入-h显示帮助
	if cmd_s == "-h" {
		CMDHelp(CMD)
		return
	}
	// 判断命令是否已经定义,没有就显示帮助信息
	if cmd, ok := CMD_map[cmd_s]; ok {
		sub_cmd_data := getSubCMD(cmd, os.Args[2:])
		// fmt.Println("sub_cmd_data: ", sub_cmd_data)
		err := cmd.Handler(sub_cmd_data)
		if err != nil {
			fmt.Println(err)
		}
	} else {
		CMDHelp(CMD)
	}
}
