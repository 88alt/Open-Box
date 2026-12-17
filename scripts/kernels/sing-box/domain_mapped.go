//go:build darwin && with_low_memory

package domain

import (
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

// MapReadOnly keeps the existing succinct matcher, moving only its numeric
// arrays and labels to clean file-backed pages (the same memory strategy as
// wfvpn's mapped geosite tables). The original .srs remains the source of
// truth. The temporary file is unlinked after mapping: no new cache format,
// no persistent file to recover, and no file ever rewritten under a reader.
func (m *Matcher) MapReadOnly(dir string) error {
	s := m.set
	size := 8*(len(s.leaves)+len(s.labelBitmap)) + 4*(len(s.ranks)+len(s.selects)) + len(s.labels)
	if size < 128<<10 || m.mapped != nil {
		return nil
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "domain-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	bytes64 := func(v []uint64) []byte {
		if len(v) == 0 {
			return nil
		}
		return unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), len(v)*8)
	}
	bytes32 := func(v []int32) []byte {
		if len(v) == 0 {
			return nil
		}
		return unsafe.Slice((*byte)(unsafe.Pointer(&v[0])), len(v)*4)
	}
	for _, b := range [][]byte{bytes64(s.leaves), bytes64(s.labelBitmap), bytes32(s.ranks), bytes32(s.selects), s.labels} {
		if _, err = f.Write(b); err != nil {
			return err
		}
	}
	if err = f.Sync(); err != nil {
		return err
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		return err
	}
	offset := 0
	view64 := func(n int) []uint64 {
		if n == 0 {
			return nil
		}
		v := unsafe.Slice((*uint64)(unsafe.Pointer(&data[offset])), n)
		offset += n * 8
		return v
	}
	view32 := func(n int) []int32 {
		if n == 0 {
			return nil
		}
		v := unsafe.Slice((*int32)(unsafe.Pointer(&data[offset])), n)
		offset += n * 4
		return v
	}
	mapped := &succinctSet{leaves: view64(len(s.leaves)), labelBitmap: view64(len(s.labelBitmap)), ranks: view32(len(s.ranks)), selects: view32(len(s.selects))}
	mapped.labels = data[offset:]
	m.set, m.mapped = mapped, data
	runtime.SetFinalizer(m, func(m *Matcher) { _ = syscall.Munmap(m.mapped) })
	runtime.KeepAlive(s)
	return nil
}
