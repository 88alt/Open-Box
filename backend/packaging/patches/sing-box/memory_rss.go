package clashapi

import (
	"os"
	"runtime"
	"strconv"
	"strings"
)

// Go's retained heap accounting is not resident RAM (nor the process RSS).
// /proc/self/status covers OpenWrt, Linux and containers without PID lookup or
// changing memory limits. Other platforms and unavailable procfs keep inuse.
func residentMemory() uint64 {
	if runtime.GOOS != "linux" {
		return 0
	}
	status, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return 0
	}
	return parseResidentMemory(string(status))
}

func parseResidentMemory(status string) uint64 {
	for _, line := range strings.Split(status, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 3 || fields[0] != "VmRSS:" || fields[2] != "kB" {
			continue
		}
		kb, err := strconv.ParseUint(fields[1], 10, 54)
		if err != nil {
			return 0
		}
		return kb * 1024
	}
	return 0
}
