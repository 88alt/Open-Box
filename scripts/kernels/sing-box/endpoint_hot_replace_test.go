package endpoint

import (
	"context"
	"errors"
	"testing"

	"github.com/sagernet/sing-box/adapter"
	"github.com/sagernet/sing-box/log"
)

type openBoxEndpoint struct {
	adapter.Endpoint
	tag                string
	closeErr, startErr error
	closed             int
}

func (e *openBoxEndpoint) Tag() string  { return e.tag }
func (e *openBoxEndpoint) Type() string { return "test" }
func (e *openBoxEndpoint) Start(stage adapter.StartStage, scope *adapter.Scope) error {
	if stage == adapter.StartStateInitialize {
		scope.Add(e.Close)
	}
	return e.startErr
}
func (e *openBoxEndpoint) Close() error { e.closed++; return e.closeErr }

type openBoxEndpointRegistry struct {
	adapter.EndpointRegistry
	next adapter.Endpoint
}

func (r openBoxEndpointRegistry) Create(context.Context, adapter.Router, log.ContextLogger, string, string, any) (adapter.Endpoint, error) {
	return r.next, nil
}

func TestOpenBoxEndpointSnapshotSurvivesRemove(t *testing.T) {
	one, two := &openBoxEndpoint{tag: "one"}, &openBoxEndpoint{tag: "two"}
	m := NewManager(nil)
	m.endpoints = []adapter.Endpoint{one, two}
	m.endpointByTag = map[string]adapter.Endpoint{"one": one, "two": two}
	snapshot := m.Endpoints()
	if err := m.Remove("one"); err != nil {
		t.Fatal(err)
	}
	if snapshot[0] != one || snapshot[1] != two {
		t.Fatal("remove mutated a published endpoint slice")
	}
}

func TestOpenBoxEndpointReplacementSurvivesOldCloseError(t *testing.T) {
	old, next := &openBoxEndpoint{tag: "one", closeErr: errors.New("old close failure")}, &openBoxEndpoint{tag: "one"}
	logger := log.NewNOPFactory().NewLogger("test")
	m := NewManager(openBoxEndpointRegistry{next: next})
	m.scope = adapter.NewScope(context.Background(), logger)
	m.stage = adapter.StartStateStarted
	m.endpoints = []adapter.Endpoint{old}
	m.endpointByTag["one"] = old
	if err := m.scope.Start("old", old, adapter.StartStateInitialize); err != nil {
		t.Fatal(err)
	}
	if err := m.Create(context.Background(), nil, logger, "one", "test", nil); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.Get("one"); got != next {
		t.Fatal("started replacement was leaked instead of registered")
	}
	if old.closed != 1 {
		t.Fatalf("old close calls=%d", old.closed)
	}
}

func TestOpenBoxEndpointFailedStartIsClosed(t *testing.T) {
	next := &openBoxEndpoint{tag: "one", startErr: errors.New("start failure")}
	logger := log.NewNOPFactory().NewLogger("test")
	m := NewManager(openBoxEndpointRegistry{next: next})
	m.scope = adapter.NewScope(context.Background(), logger)
	m.stage = adapter.StartStateStarted
	if err := m.Create(context.Background(), nil, logger, "one", "test", nil); err == nil {
		t.Fatal("expected start error")
	}
	if next.closed != 1 {
		t.Fatalf("failed endpoint close calls=%d", next.closed)
	}
}
