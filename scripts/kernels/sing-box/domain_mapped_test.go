//go:build darwin && with_low_memory

package domain

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOpenBoxMappedDomainMatcher(t *testing.T) {
	var domains, suffixes []string
	for i := 0; i < 20000; i++ {
		domains = append(domains, fmt.Sprintf("exact-%d.test", i))
		suffixes = append(suffixes, fmt.Sprintf("suffix-%d.example", i))
	}
	m := NewMatcher(domains, suffixes, false)
	var before, after bytes.Buffer
	if err := m.Write(&before); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := m.MapReadOnly(dir); err != nil {
		t.Fatal(err)
	}
	if m.mapped == nil {
		t.Fatal("large table stayed on heap")
	}
	if names, _ := os.ReadDir(dir); len(names) != 0 {
		t.Fatal("temporary file remained after mapping")
	}
	runtime.GC()
	for i := 0; i < 20000; i++ {
		if !m.Match(domains[i]) || !m.Match(suffixes[i]) || !m.Match("child."+suffixes[i]) || m.Match("wrong."+domains[i]) {
			t.Fatalf("mapped lookup changed for %d", i)
		}
	}
	if m.Match("unrelated.invalid") {
		t.Fatal("false positive")
	}
	if err := m.Write(&after); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before.Bytes(), after.Bytes()) {
		t.Fatal("binary matcher encoding changed")
	}
	d, s := m.Dump()
	if len(d) != len(domains) || len(s) != len(suffixes) {
		t.Fatal("mapped table dump changed")
	}
	runtime.KeepAlive(m)
}

func TestOpenBoxMappedDomainFailurePreservesHeap(t *testing.T) {
	var domains []string
	for i := 0; i < 20000; i++ {
		domains = append(domains, fmt.Sprintf("domain-%d.test", i))
	}
	m := NewMatcher(domains, nil, false)
	path := filepath.Join(t.TempDir(), "blocked")
	if err := os.WriteFile(path, []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := m.MapReadOnly(path); err == nil {
		t.Fatal("bad mapping directory accepted")
	}
	if m.mapped != nil || !m.Match(domains[19999]) {
		t.Fatal("fallback lost the original matcher")
	}
}
