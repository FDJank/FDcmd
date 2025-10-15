package main

import "testing"

func TestRegexPath(t *testing.T) {
	v := "1"
	if regePath(v) == true {
		t.Errorf("%s 异常", v)
	}

	v = "E:\\goProj\\FDcmd\\targetsrc.ppt"
	if regePath(v) == false {
		t.Errorf("%s 异常", v)
	}
}
