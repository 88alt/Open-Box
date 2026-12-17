package outbound

import (
	"crypto/x509"
	"fmt"
	"io"
	"os"
	"syscall"
)

type OpenBoxPluginCA struct {
	Path    string `proxy:"path,omitempty"`
	PEMBody string `proxy:"pem-body,omitempty"`
}

func (config OpenBoxPluginCA) read() (*x509.CertPool, error) {
	const maxSize = 1 << 20
	var pem []byte
	switch {
	case config.PEMBody != "":
		if len(config.PEMBody) > maxSize {
			return nil, fmt.Errorf("Shadowsocks v2ray-plugin CA exceeds the size limit")
		}
		pem = []byte("-----BEGIN CERTIFICATE-----\n" + config.PEMBody + "\n-----END CERTIFICATE-----")
	case config.Path != "":
		file, err := os.OpenFile(config.Path, os.O_RDONLY|syscall.O_NONBLOCK|syscall.O_NOFOLLOW, 0)
		if err != nil {
			return nil, fmt.Errorf("cannot open Shadowsocks v2ray-plugin CA")
		}
		defer file.Close()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() || info.Size() > maxSize {
			return nil, fmt.Errorf("invalid Shadowsocks v2ray-plugin CA file")
		}
		pem, err = io.ReadAll(io.LimitReader(file, maxSize+1))
		if err != nil || len(pem) > maxSize {
			return nil, fmt.Errorf("cannot read Shadowsocks v2ray-plugin CA")
		}
	default:
		return nil, nil
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("invalid Shadowsocks v2ray-plugin CA")
	}
	return roots, nil
}
