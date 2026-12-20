package main

import (
	"fmt"
	"strconv"
	"strings"
)

// The modifier bits match RegisterHotKey. Carbon uses its own masks.
type combination struct{ mods, key int }

func parseCombination(input, platform string) (combination, error) {
	var out combination
	bad := fmt.Errorf("请按修饰键和一个字母、数字或 F1–F12")
	if input == "" {
		return out, nil
	}
	parts := strings.Split(input, "+")
	if len(parts) == 1 && len(input) == 1 {
		parts = []string{"Ctrl", input}
	} // v0.4 settings
	for _, m := range parts[:len(parts)-1] {
		bit := map[string]int{"Alt": 1, "Ctrl": 2, "Shift": 4, "Cmd": 8}[m]
		if bit == 0 || bit == 8 && platform != "darwin" || out.mods&bit != 0 {
			return out, bad
		}
		out.mods |= bit
	}
	k := parts[len(parts)-1]
	if out.mods&11 == 0 {
		return out, bad
	}
	switch {
	case len(k) == 1 && ((k[0] >= 'A' && k[0] <= 'Z') || (k[0] >= '0' && k[0] <= '9')):
		out.key = int(k[0])
	case strings.HasPrefix(k, "F"):
		n, e := strconv.Atoi(k[1:])
		if e != nil || n < 1 || n > 12 || k != "F"+strconv.Itoa(n) {
			return out, bad
		}
		out.key = 111 + n
	default:
		return out, bad
	}
	if platform == "windows" && (out.key == 123 || out.mods == 1 && k == "F4") || platform == "darwin" && out.mods == 8 && strings.Contains("QWH", k) {
		return out, fmt.Errorf("系统保留的快捷键，请换一个组合")
	}
	return out, nil
}
