package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// 帮助信息
func CMDHelp(cmd_list []Command) {
	fmt.Println("fdcmd命令提示：")
	fmt.Println()
	for _, cmd := range CMD {
		var sub_cmd = ""
		for _, scmd := range cmd.SubCMD {

			sub_cmd = fmt.Sprintf("%s%s [%s(%s)] ", sub_cmd, scmd.CMD, scmd.Desc, scmd.CheckType.Type().Name())
		}

		if len(sub_cmd) == 0 {
			sub_cmd = "空"
		}

		num_space := 8 - len(cmd.CMD)

		fmt.Printf("     %s%*s%s\n", cmd.CMD, num_space, " ", sub_cmd)
		fmt.Printf("             %s\n", cmd.Desc)
		fmt.Println()
	}
}

// 显示当前版本信息
func ShowVersion(values []SubCommandData) error {
	fmt.Println("v0.0.1 beat")
	return nil
}

// 移动指定文件到新的位置
func MoveFiles(values []SubCommandData) error {
	if len(values) != 2 {
		//fmt.Println(values)
		return errors.New("请输入正确的参数个数(源路径、目标路径)")
	}
	d1, d2 := values[0], values[1]

	src, target := d1.Value, d2.Value
	if d1.CMD == "-t" || d2.CMD == "-s" {
		src, target = target, src
	}
	//n_src := strings.Split(src, "\\")
	//n_src = strings.Split(src, "/")
	//fmt.Println(n_src)
	//d := filepath.Join(n_src...)
	//fmt.Println(d)
	//fmt.Println(src)
	src = strings.TrimSpace(src)
	if _, err := os.Stat(src); os.IsExist(err) {
		fmt.Println("file is exist")
		return err
	}
	source_file, err := os.Open(src)
	if err != nil {
		fmt.Println("open error")
		return err
	}

	target_file, err := os.Create(target)
	if err != nil {
		fmt.Println("create error")
		return err
	}

	//_, err = io.Copy(target_file, source_file)
	//if err != nil {
	//	return err
	//}

	buffer := make([]byte, 4096)
	for {
		n, err := source_file.Read(buffer)
		//fmt.Println("buffer: ", n, len(buffer))
		if err == io.EOF {
			break
		} else if err != nil {
			//fmt.Println("Read error")
			return err
		} else {
			target_file.Write(buffer[:n])
		}
	}

	defer func() {
		os.RemoveAll(src)
	}()
	defer target_file.Close()
	defer source_file.Close()

	return nil
}

// 删除文件或者文件夹
func RemoveFiles(values []SubCommandData) error {
	// fmt.Println(values)
	sub_cmd_d := values[0]

	if file, err := os.Stat(sub_cmd_d.Value); err != nil {
		return err
	} else {
		if file.IsDir() {
			if sub_cmd_d.CMD == "-i" {
				return removeDir(sub_cmd_d.Value, true)
			} else {
				return removeDir(sub_cmd_d.Value, false)
			}

		} else {
			if sub_cmd_d.CMD == "-i" {
				return removeFile(sub_cmd_d.Value, true)
			} else {
				return removeFile(sub_cmd_d.Value, false)
			}
		}
	}

}

// 显示当前目录的文件和文件夹
func ShowFilesAndDirs(values []SubCommandData) error {
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	var all_dir string
	var all_file string
	for _, file := range files {
		// fmt.Println(file.Info())
		if file.IsDir() {
			all_dir = fmt.Sprintf("%s %s", all_dir, file.Name())
		} else {
			all_file = fmt.Sprintf("%s %s", all_file, file.Name())
		}
	}

	fmt.Printf("%s%s\n", all_dir, all_file)

	return nil
}

// 创建目录（可以递归创建）
func CreateFiles(values []SubCommandData) error {
	sub_data := values[0]
	//if _, err := os.Stat(sub_data.Value); os.IsExist(err) {
	//	return errors.New("文件夹已经存在")
	//}
	if sub_data.CMD == "-p" {
		err := os.MkdirAll(sub_data.Value, os.ModeDir)
		if err != nil {
			return err
		}
	} else {
		err := os.Mkdir(sub_data.Value, os.ModeDir)
		if err != nil {
			return err
		}
	}
	return nil
}
