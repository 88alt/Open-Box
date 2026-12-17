package ca

import (
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"fmt"
)

// OpenBoxCertificatePins authenticates the peer's leaf certificate or public
// key. The pins are immutable after being parsed from the proxy configuration.
type OpenBoxCertificatePins struct {
	certificates [][sha256.Size]byte
	publicKeys   [][sha256.Size]byte
}

func NewOpenBoxCertificatePins(certificates, publicKeys [][]byte) (*OpenBoxCertificatePins, error) {
	if len(certificates) == 0 && len(publicKeys) == 0 {
		return nil, nil
	}
	pins := &OpenBoxCertificatePins{}
	var err error
	if pins.certificates, err = openBoxCertificateHashes(certificates); err != nil {
		return nil, err
	}
	if pins.publicKeys, err = openBoxCertificateHashes(publicKeys); err != nil {
		return nil, err
	}
	return pins, nil
}

func openBoxCertificateHashes(values [][]byte) ([][sha256.Size]byte, error) {
	hashes := make([][sha256.Size]byte, 0, len(values))
	for _, value := range values {
		if len(value) != sha256.Size {
			return nil, errors.New("Open-Box certificate pins must be base64-encoded 32-byte SHA-256 hashes")
		}
		hashes = append(hashes, [sha256.Size]byte(value))
	}
	return hashes, nil
}

func (p *OpenBoxCertificatePins) verify(peer []*x509.Certificate) error {
	if len(peer) == 0 {
		return errors.New("missing peer certificate")
	}
	leaf := peer[0]
	certificate := sha256.Sum256(leaf.Raw)
	for _, pin := range p.certificates {
		if pin == certificate {
			return nil
		}
	}
	if len(p.publicKeys) > 0 {
		// Match sing-box, which hashes the PKIX encoding of the parsed key.
		publicKey, err := x509.MarshalPKIXPublicKey(leaf.PublicKey)
		if err != nil {
			return fmt.Errorf("encode leaf public key: %w", err)
		}
		hash := sha256.Sum256(publicKey)
		for _, pin := range p.publicKeys {
			if pin == hash {
				return nil
			}
		}
	}
	return errors.New("Open-Box leaf certificate or public key pin did not match")
}
