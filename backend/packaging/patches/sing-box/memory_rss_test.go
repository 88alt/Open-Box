package clashapi

import (
	"runtime"
	"testing"
)

func TestOpenBoxResidentMemory(t *testing.T) {
	// Virtual reservations and swap must not be counted as resident RAM.
	status := "Name:\tsing-box\nVmSize:\t4194304 kB\nVmRSS:\t372224 kB\nVmSwap:\t114688 kB\n"
	if got := parseResidentMemory(status); got != 372224*1024 {
		t.Fatalf("RSS = %d, want %d", got, 372224*1024)
	}
	for _, status := range []string{"", "VmRSS: nope kB", "VmRSS: -1 kB", "VmRSS: 12 MB", "VmRSS: 18446744073709551615 kB", "VmSize: 2000000 kB"} {
		if got := parseResidentMemory(status); got != 0 {
			t.Fatalf("invalid status %q: %d", status, got)
		}
	}
	if runtime.GOOS == "linux" && residentMemory() == 0 {
		t.Fatal("Linux process RSS is unavailable")
	}
	if runtime.GOOS != "linux" && residentMemory() != 0 {
		t.Fatal("non-Linux builds must retain the existing memory metric")
	}
}
