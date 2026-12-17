package box_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/sagernet/sing-box/include"
)

func TestOpenBoxLogRouteChain(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	echo := startEchoServer(t)
	probe := startNoContentServer(t)
	inPort, apiPort := freeTCPPort(t), freeTCPPort(t)
	startBox(t, include.Context(ctx), fmt.Sprintf(`{
		"log": {"level": "warn"},
		"inbounds": [{"type": "mixed", "tag": "in", "listen": "127.0.0.1", "listen_port": %d}],
		"outbounds": [
			{"type": "direct", "tag": "node"},
			{"type": "selector", "tag": "group", "outbounds": ["node"]},
			{"type": "selector", "tag": "site-policy", "outbounds": ["group"]}
		],
		"route": {"rules": [{"inbound": ["in"], "outbound": "site-policy"}]},
		"experimental": {"clash_api": {"external_controller": "127.0.0.1:%d", "secret": "s"}}
	}`, inPort, apiPort))
	api := fmt.Sprintf("http://127.0.0.1:%d", apiPort)
	waitAPI(t, api)
	conn, _, err := websocket.Dial(ctx, fmt.Sprintf("ws://127.0.0.1:%d/logs?level=info&token=s", apiPort), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	if err := dialThroughMixed(inPort, echo); err != nil {
		t.Fatal(err)
	}
	delay(t, api, "node", probe)
	type logEvent struct {
		Type     string
		Payload  string
		Chains   []string
		Probe    bool
		SourceIP string
	}
	var sawConnection, sawProbe bool
	for !sawConnection || !sawProbe {
		_, payload, err := conn.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var event logEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(event.Payload, "inbound connection from") && len(event.Chains) > 0 {
			t.Fatalf("route was attached before routing: %+v", event)
		}
		if strings.Contains(event.Payload, "outbound/direct[node]: outbound connection to "+echo) {
			if want := []string{"node", "group", "site-policy"}; event.Probe || event.SourceIP != "127.0.0.1" || !slices.Equal(event.Chains, want) {
				t.Fatalf("routed event = %+v, want chain %v and loopback source", event, want)
			}
			sawConnection = true
		}
		if strings.Contains(event.Payload, "outbound/direct[node]: outbound connection to "+probe) {
			if !event.Probe || event.SourceIP != "" || len(event.Chains) > 0 {
				t.Fatalf("probe event = %+v, want a probe marker without route metadata", event)
			}
			sawProbe = true
		}
	}

	// An ERROR-only subscriber never receives the inbound source line.
	errors, _, err := websocket.Dial(ctx, fmt.Sprintf("ws://127.0.0.1:%d/logs?level=error&token=s", apiPort), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer errors.CloseNow()
	refused := fmt.Sprintf("127.0.0.1:%d", freeTCPPort(t))
	if err := dialThroughMixed(inPort, refused); err == nil {
		t.Fatalf("dial to closed port %s unexpectedly succeeded", refused)
	}
	for {
		_, payload, err := errors.Read(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var event logEvent
		if err := json.Unmarshal(payload, &event); err != nil {
			t.Fatal(err)
		}
		if event.Type != "error" {
			t.Fatalf("ERROR-only stream received %+v", event)
		}
		if strings.Contains(event.Payload, "open connection to "+refused) {
			if event.SourceIP != "127.0.0.1" || event.Probe {
				t.Fatalf("dial failure is missing its routed source: %+v", event)
			}
			break
		}
	}
}
