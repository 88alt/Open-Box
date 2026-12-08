package adapter

import (
	"context"
	"testing"

	"github.com/sagernet/sing-box/log"
)

type openboxScopedComponent struct{ closes int }

func (c *openboxScopedComponent) Start(stage StartStage, scope *Scope) error {
	if stage == StartStateInitialize {
		scope.Add(func() error { c.closes++; return nil })
	}
	return nil
}

func TestOpenBoxScopeRuntimeReplacementReleasesChildren(t *testing.T) {
	scope := NewScope(context.Background(), log.NewNOPFactory().NewLogger("test"))
	kept := &openboxScopedComponent{}
	if err := scope.Start("kept", kept, StartStateInitialize); err != nil {
		t.Fatal(err)
	}
	for range 100 {
		replaced := &openboxScopedComponent{}
		if err := scope.Start("runtime", replaced, StartStateInitialize); err != nil {
			t.Fatal(err)
		}
		if err := scope.CloseComponent(replaced); err != nil {
			t.Fatal(err)
		}
		if err := scope.CloseComponent(replaced); err != nil {
			t.Fatal(err)
		}
		if replaced.closes != 1 {
			t.Fatalf("cleanup calls=%d", replaced.closes)
		}
		if len(scope.children) != 1 || len(scope.cleanups) != 1 {
			t.Fatal("runtime replacement retained a closed component")
		}
	}
	if err := scope.Close(); err != nil {
		t.Fatal(err)
	}
	if kept.closes != 1 {
		t.Fatal("normal shutdown lost the remaining cleanup")
	}
}
