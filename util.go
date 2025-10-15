package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
)

func getSubCMD(cmd Command, values params) []SubCommandData {
	//fmt.Println(values)
	var sub_cmd_data []SubCommandData
	var sub_cmd = make(map[string]SubCommand)

	for _, sub_v := range cmd.SubCMD {
		sub_cmd[sub_v.CMD] = sub_v
	}
	i := 0
	for _, v := range values {
		v = strings.TrimSpace(v)

		if len(sub_cmd_data) <= i {
			sub_cmd_data = append(sub_cmd_data, SubCommandData{CMD: "", Value: ""})
		}

		if regeCMD(v) {
			sub_cmd_data[i].CMD = v
		} else {
			if len(sub_cmd_data[i].Value) > 0 {
				sub_cmd_data[i].Value += " " + v
			} else {
				sub_cmd_data[i].Value = v
			}
			i++
		}
	}
	// fmt.Println("sub_cmd ", sub_cmd)
	// fmt.Println("sub_cmd_data ", sub_cmd_data)
	// 去除不是子命令的数据
	var n_sub_cmd_data []SubCommandData
	for ix, s_data := range sub_cmd_data {
		if s_c_d, ok := sub_cmd[s_data.CMD]; ok {
			// 数据类型验证
			if checkParam(s_c_d.CheckType, s_data.Value) {
				n_sub_cmd_data = append(n_sub_cmd_data, s_data)
			}
		} else if len(cmd.SubCMD) > ix {
			s_c_d := cmd.SubCMD[ix]
			if checkParam(s_c_d.CheckType, s_data.Value) {
				n_sub_cmd_data = append(n_sub_cmd_data, s_data)
			}
		}
	}
	//fmt.Println("n_sub_cmd_data: ", n_sub_cmd_data)
	return n_sub_cmd_data
}

func checkParam(t reflect.Value, value string) bool {
	switch t.Type().Kind() {
	case reflect.Int:
		return regeInt(value)
	case reflect.String:
		var t_val PathString
		//fmt.Println("reflect.String: ", t.Type(), " ", reflect.TypeOf(t_val), " ", t.Type() == reflect.TypeOf(t_val))
		if t.Type() == reflect.TypeOf(t_val) {
			return regePath(value)
		}
		return false
	}
	return false
}

func regeInt(value string) bool {
	re := regexp.MustCompile(`^[1-9]{1}\d*$`)

	return re.MatchString(value)
}

func regePath(value string) bool {
	//fmt.Println("value: ", value)
	//re := regexp.MustCompile(`^[a-zA-Z]{1}:\\{1}(\\\w+)*`)
	re := regexp.MustCompile(`^([a-zA-Z]:|\.){1}(\\\w+)*(.{1}[a-zA-Z]+)?$`)
	// (.{1}[a-zA-Z]+)?$
	//fmt.Println("FIND: ", re.FindStringSubmatch(value))
	return re.MatchString(value)
}

func regeCMD(value string) bool {
	re := regexp.MustCompile(`^-[a-zA-Z]+`)
	return re.MatchString(value)
}

// 删除文件 is_ask是否访问确认
func removeFile(path string, is_ask bool) error {
	if is_ask {
		scaner := bufio.NewReader(os.Stdin)

		fmt.Printf("%s 是否删除(Y): ", path)
		input, err := scaner.ReadString('\n')
		if err != nil {
			return err
		}
		input = strings.TrimSpace(input)
		input = strings.ToLower(input)
		// 为空就是默认Y或者输入Y才进行删除文件
		if input == "y" || len(input) == 0 {
			os.Remove(path)
			return nil
		}
	} else {
		err := os.Remove(path)
		return err
	}

	return nil
}

// 删除目录 is_ask是否访问确认
func removeDir(path string, is_ask bool) error {
	dir, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	if len(dir) == 0 {
		return removeFile(path, is_ask)
	}
	for _, d := range dir {
		if d.IsDir() {
			n_dir := filepath.Join(path, d.Name())
			removeDir(n_dir, is_ask)
		} else {
			f_path := filepath.Join(path, d.Name())
			err := removeFile(f_path, is_ask)
			if err != nil {
				return err
			} else {
				continue
			}
		}
	}

	return os.Remove(path)
}
