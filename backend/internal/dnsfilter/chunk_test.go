package dnsfilter

import (
	"fmt"
	"testing"
)

func TestCompileChunksLargeSingleFieldGroup(t *testing.T) {
	entries := make([]Entry, ChunkEntries+1)
	for i := range entries {
		entries[i] = Entry{Type: TypeDomain, Value: fmt.Sprintf("d%d.example.com", i), Action: ActionBlock}
	}
	s := Settings{Enabled: true, Lists: []List{{ID: "big", Name: "big", URL: "https://x.example/list", Enabled: true}}}
	art := Compile(s, map[string]*Parsed{"big": {Entries: entries}})
	if len(art.Groups) != 2 {
		t.Fatalf("应切成 2 份,得到 %d", len(art.Groups))
	}
	if art.Groups[0].N != ChunkEntries || art.Groups[1].N != 1 {
		t.Fatalf("分块大小 %d/%d", art.Groups[0].N, art.Groups[1].N)
	}
	if len(art.Blocks) != 2 {
		t.Fatalf("blocks 应跟着分块: %+v", art.Blocks)
	}
}

func TestChunkSplitsAcrossFields(t *testing.T) {
	g := Group{Tag: "t", N: ChunkEntries + 1, Rule: map[string]any{
		TypeDomain:       []string{"a.com"},
		TypeDomainSuffix: make([]string, ChunkEntries),
	}}
	for i := range g.Rule[TypeDomainSuffix].([]string) {
		g.Rule[TypeDomainSuffix].([]string)[i] = "x.example.com"
	}
	parts := splitGroup(g)
	if len(parts) != 2 || parts[0].N != ChunkEntries || parts[1].N != 1 {
		t.Fatalf("parts=%+v", parts)
	}
}
