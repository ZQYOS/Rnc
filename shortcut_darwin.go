package main

/*
#cgo LDFLAGS: -framework Carbon
int rncPoll(int,int);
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
	c, e := parseCombination(key, "darwin")
	if e != nil {
		return false, e
	}
	switch {
	case c.key >= 112:
		k = []int{122, 120, 99, 118, 96, 97, 98, 100, 101, 109, 103, 111}[c.key-112]
	case c.key >= 65:
		k = []int{0, 11, 8, 2, 14, 3, 5, 4, 34, 38, 40, 37, 46, 45, 31, 35, 12, 15, 1, 17, 32, 9, 13, 7, 16, 6}[c.key-65]
	case c.key >= 48:
		k = []int{29, 18, 19, 20, 21, 23, 22, 26, 28, 25}[c.key-48]
	}
	n := C.rncPoll(C.int(k), C.int(c.mods))
	if n < 0 {
		return false, fmt.Errorf("快捷键已被占用或无法注册，请更换组合")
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
