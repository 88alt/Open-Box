package quickjs

import "testing"

func TestOpenBoxJSONStringifyReleasesResult(t *testing.T) {
	rt := NewRuntime()
	defer rt.Close()
	ctx := rt.NewBareContext()
	defer ctx.Close()
	value := ctx.Eval(`({message:'a'.repeat(2048)})`)
	defer value.Free()
	before := rt.MemoryUsage().MallocSize
	for i := 0; i < 200; i++ {
		_ = value.JSONStringify()
	}
	if growth := rt.MemoryUsage().MallocSize - before; growth > 8192 {
		t.Fatalf("JSON serialization retained %d bytes", growth)
	}
}
