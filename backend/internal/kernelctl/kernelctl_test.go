package kernelctl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const connJSON = `{"uploadTotal":10,"downloadTotal":20,"connections":[{"id":"a","upload":1,"download":2,"chains":["DIRECT","国内直连"],"rule":"DomainSuffix","rulePayload":"baidu.com","metadata":{"sourceIP":"192.168.2.8","sourcePort":"5555","host":"www.baidu.com","destinationIP":"1.2.3.4","type":"HTTP"}}]}`

func serve(t *testing.T, secret string) (addr string, posted *[]string) {
	t.Helper()
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if secret != "" && r.Header.Get("Authorization") != "Bearer "+secret {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		paths = append(paths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/connections":
			_, _ = w.Write([]byte(connJSON))
		case "/proxies":
			_, _ = w.Write([]byte(`{"proxies":{}}`))
		case "/cache/dns/flush":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return strings.TrimPrefix(srv.URL, "http://"), &paths
}

func dir(t *testing.T, name, content string) string {
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestMihomoReadsMihomoYAML(t *testing.T) {
	addr, paths := serve(t, "s3")
	// config.json 故意写成指向别处的过期配置:mihomo 下绝不能读它
	d := dir(t, "mihomo.yaml", "external-controller: \""+addr+"\"\nsecret: \"s3\"\n")
	_ = os.WriteFile(filepath.Join(d, "config.json"), []byte(`{"experimental":{"clash_api":{"external_controller":"127.0.0.1:1"}}}`), 0o600)
	c := Ctl{ConfigDir: d, Kernel: func() (string, error) { return "mihomo", nil }}
	snap, err := c.Connections(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Conns) != 1 || snap.Conns[0].Source != "192.168.2.8" || snap.Conns[0].Chains[0] != "DIRECT" {
		t.Fatalf("%+v", snap.Conns)
	}
	if len(snap.DirectTags) != 1 || snap.DirectTags[0] != "DIRECT" || snap.UploadTotal != 10 {
		t.Fatalf("%+v", snap)
	}
	if _, err := c.Proxies(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := c.FlushDNS(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(*paths) != 3 {
		t.Fatalf("请求: %v", *paths)
	}
}

func TestMihomoWildcardListenUsesLoopback(t *testing.T) {
	d := dir(t, "mihomo.yaml", "external-controller: \"0.0.0.0:1\"\n")
	c := Ctl{ConfigDir: d, Kernel: func() (string, error) { return "mihomo", nil }}
	_, err := c.Connections(context.Background())
	if err == nil || !strings.Contains(err.Error(), "连不上") { // 说明拨的是 127.0.0.1:1,而不是读文件失败
		t.Fatalf("err = %v", err)
	}
}

func TestSingBoxStillReadsConfigJSON(t *testing.T) {
	addr, _ := serve(t, "")
	d := dir(t, "config.json", `{"experimental":{"clash_api":{"external_controller":"`+addr+`"}},"outbounds":[{"type":"direct","tag":"direct"}]}`)
	for _, kernel := range []func() (string, error){nil, func() (string, error) { return "sing-box", nil }, func() (string, error) { return "", os.ErrInvalid }} {
		c := Ctl{ConfigDir: d, Kernel: kernel}
		snap, err := c.Connections(context.Background())
		if err != nil || len(snap.DirectTags) != 1 || snap.DirectTags[0] != "direct" {
			t.Fatalf("snap=%+v err=%v", snap, err)
		}
	}
}

func TestMihomoWithoutYAMLReportsError(t *testing.T) {
	c := Ctl{ConfigDir: t.TempDir(), Kernel: func() (string, error) { return "mihomo", nil }}
	if _, err := c.Connections(context.Background()); err == nil {
		t.Fatal("没有 mihomo.yaml 应当报错")
	}
}
