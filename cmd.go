package main

import "reflect"

var path_string_t PathString

var CMD = []Command{
	Command{
		CMD:  "-h",
		Desc: "帮助信息",
	},
	Command{
		CMD:     "-v",
		Desc:    "显示当前版本信息",
		Handler: ShowVersion,
	},
	Command{
		CMD:     "-ls",
		Desc:    "显示当前所有目录文件",
		Handler: ShowFilesAndDirs,
	},
	Command{
		CMD:     "-mv",
		Desc:    "移动源文件或者文件夹到新的位置",
		Handler: MoveFiles,
		SubCMD: []SubCommand{
			SubCommand{
				CMD:       "-s",
				Desc:      "源文件",
				Required:  false,
				CheckType: reflect.ValueOf(path_string_t),
			},
			SubCommand{
				CMD:       "-t",
				Desc:      "目标文件",
				Required:  false,
				CheckType: reflect.ValueOf(path_string_t),
			},
		},
	},
	Command{
		CMD:     "-rm",
		Desc:    "删除指定文件或者目录",
		Handler: RemoveFiles,
		SubCMD: []SubCommand{
			SubCommand{
				CMD:       "-i",
				Desc:      "交互式删除",
				Required:  false,
				CheckType: reflect.ValueOf(path_string_t),
			},
		},
	},
	Command{
		CMD:     "-mkdir",
		Desc:    "创建指定目录",
		Handler: CreateFiles,
		SubCMD: []SubCommand{
			SubCommand{
				CMD:       "-p",
				Desc:      "交互式删除",
				Required:  false,
				CheckType: reflect.ValueOf(path_string_t),
			},
		},
	},
}

var CMD_map map[string]Command = make(map[string]Command)

func initData() {
	for _, cmd := range CMD {
		CMD_map[cmd.CMD] = cmd
	}
}
