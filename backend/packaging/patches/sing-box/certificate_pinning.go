package tls

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"

	E "github.com/sagernet/sing/common/exceptions"
)

// Backport sing-box 1.15's whole-certificate pinning to the pinned 1.14 kernel.
// A certificate hash and an SPKI hash describe different bytes; never substitute
// one for the other. When pins exist they authenticate even with insecure=true.
func VerifyPinnedCertificate(certificateHashes, publicKeyHashes, rawCerts [][]byte) error {
	if len(rawCerts) == 0 {
		return E.New("missing peer certificate")
	}
	hash := sha256.Sum256(rawCerts[0])
	for _, value := range certificateHashes {
		if bytes.Equal(value, hash[:]) {
			return nil
		}
	}
	if len(publicKeyHashes) > 0 {
		return VerifyPublicKeySHA256(publicKeyHashes, rawCerts)
	}
	return E.New("unrecognized remote certificate: ", base64.StdEncoding.EncodeToString(hash[:]))
}
