package main

import "reflect"

type params []string

// 命令
type Command struct {
	CMD     string
	Desc    string
	Handler func(values []SubCommandData) error
	SubCMD  []SubCommand
}

// 子命令
type SubCommand struct {
	CMD       string
	Desc      string
	Required  bool
	CheckType reflect.Value
}

// 子命令数据集
type SubCommandData struct {
	CMD   string
	Value string
}

type PathString string
