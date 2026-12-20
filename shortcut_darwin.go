package main

/*
#cgo LDFLAGS: -framework Carbon
int rncPoll(int);
*/
import "C"
import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
)

func detectDevice() string {
	b, _ := exec.Command("/usr/sbin/system_profiler", "SPHardwareDataType", "-json").Output()
	var data struct {
		Hardware []struct {
			Model string `json:"machine_name"`
		} `json:"SPHardwareDataType"`
	}
	if json.Unmarshal(b, &data) == nil && len(data.Hardware) > 0 {
		return modelKind(data.Hardware[0].Model)
	}
	return "mac"
}
func pollShortcut(key string) (bool, error) {
	k := -1
	if key != "" {
		k = []int{0, 11, 8, 2, 14, 3, 5, 4, 34, 38, 40, 37, 46, 45, 31, 35, 12, 15, 1, 17, 32, 9, 13, 7, 16, 6}[key[0]-'A']
	}
	n := C.rncPoll(C.int(k))
	if n < 0 {
		return false, fmt.Errorf("快捷键注册失败，请换一个字母")
	}
	return n == 1, nil
}
func selectedPaths() ([]string, error) {
	return readSelection(func(ctx context.Context) *exec.Cmd {
		return exec.CommandContext(ctx, "/usr/bin/osascript", "-l", "JavaScript", "-e", `
const finder = Application("com.apple.finder");
JSON.stringify(finder.frontmost() ? finder.selection().map(item => {
 const url=item.url();
 if(!url.startsWith("file://"))throw Error("not a file");
 return decodeURIComponent(url.replace(/^file:\/\/(localhost)?/,""));
}) : [])
`)
	})
}
