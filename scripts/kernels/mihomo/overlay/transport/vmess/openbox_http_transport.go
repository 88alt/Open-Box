package vmess

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"

	"github.com/metacubex/http"
	"github.com/metacubex/randv2"
	N "github.com/metacubex/sing/common/network"
)

type OpenBoxHTTPOptions struct {
	Method  string      `proxy:"method,omitempty"`
	Path    string      `proxy:"path,omitempty"`
	Hosts   []string    `proxy:"hosts,omitempty"`
	Headers http.Header `proxy:"headers,omitempty"`
}

func StreamOpenBoxHTTP(ctx context.Context, conn net.Conn, server string, options *OpenBoxHTTPOptions, useTLS bool) (net.Conn, error) {
	if err := validateOpenBoxHTTP(options); err != nil {
		return nil, err
	}
	if useTLS {
		hosts := options.Hosts
		if len(hosts) == 0 {
			hosts = []string{"www.example.com"}
		}
		return StreamH2Conn(ctx, conn, &H2Config{Hosts: hosts, Path: options.Path, OpenBox: options})
	}
	host, _, err := net.SplitHostPort(server)
	if err != nil {
		return nil, err
	}
	if len(options.Hosts) > 0 {
		host = options.Hosts[randv2.IntN(len(options.Hosts))]
	}
	headers := options.Headers.Clone()
	if headers == nil {
		headers = make(http.Header)
	}
	headers.Set("Host", host)
	request := &http.Request{Method: options.Method, URL: openBoxRequestURL("http", host, options.Path), Host: host, Header: headers}
	return &openBoxHTTPConn{Conn: conn, request: request}, nil
}

func openBoxRequestURL(scheme, host, path string) *url.URL {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	u, _ := url.ParseRequestURI(path)
	u.Scheme = scheme
	u.Host = host
	return u
}

func validateOpenBoxHTTP(options *OpenBoxHTTPOptions) error {
	path := options.Path
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if _, err := url.ParseRequestURI(path); err != nil {
		return err
	}
	if options.Method == "" || strings.ContainsAny(options.Method, " \t\r\n") {
		return fmt.Errorf("invalid V2Ray HTTP method")
	}
	for key, values := range options.Headers {
		if key == "" || strings.ContainsAny(key, ": \t\r\n") {
			return fmt.Errorf("invalid V2Ray HTTP header name")
		}
		for _, value := range values {
			if strings.ContainsAny(value, "\r\n") {
				return fmt.Errorf("invalid V2Ray HTTP header value")
			}
		}
	}
	for _, host := range options.Hosts {
		if strings.ContainsAny(host, " \t\r\n") {
			return fmt.Errorf("invalid V2Ray HTTP host")
		}
	}
	return nil
}

type openBoxHTTPConn struct {
	net.Conn
	request *http.Request
	reader  *bufio.Reader
}

func (c *openBoxHTTPConn) NeedHandshake() bool { return c.request != nil }

func (c *openBoxHTTPConn) Read(p []byte) (int, error) {
	if c.reader == nil {
		reader := bufio.NewReader(c.Conn)
		response, err := http.ReadResponse(reader, nil)
		if err != nil {
			return 0, err
		}
		if response.StatusCode != http.StatusOK {
			return 0, fmt.Errorf("unexpected V2Ray HTTP status %s", response.Status)
		}
		c.reader = reader
	}
	return c.reader.Read(p)
}

func (c *openBoxHTTPConn) Write(p []byte) (int, error) {
	if c.request == nil {
		return c.Conn.Write(p)
	}
	w := bufio.NewWriter(c.Conn)
	if _, err := fmt.Fprintf(w, "%s %s HTTP/1.1\r\n", c.request.Method, c.request.URL.RequestURI()); err != nil {
		return 0, err
	}
	for key, values := range c.request.Header {
		if _, err := fmt.Fprintf(w, "%s: %s\r\n", key, strings.Join(values, ", ")); err != nil {
			return 0, err
		}
	}
	if _, err := io.WriteString(w, "\r\n"); err != nil {
		return 0, err
	}
	if _, err := w.Write(p); err != nil {
		return 0, err
	}
	if err := w.Flush(); err != nil {
		return 0, err
	}
	c.request = nil
	return len(p), nil
}

var _ N.EarlyConn = (*openBoxHTTPConn)(nil)
