package common

import (
	"github.com/metacubex/mihomo/component/openbox"
	C "github.com/metacubex/mihomo/constant"
)

type OpenBoxSourceMAC struct {
	Base
	mac     string
	adapter string
}

func (r *OpenBoxSourceMAC) RuleType() C.RuleType { return C.OpenBoxSourceMAC }
func (r *OpenBoxSourceMAC) Adapter() string      { return r.adapter }
func (r *OpenBoxSourceMAC) Payload() string      { return r.mac }

func (r *OpenBoxSourceMAC) Match(metadata *C.Metadata, _ C.RuleMatchHelper) (bool, string) {
	return openbox.TerminalMAC(metadata.SrcIP) == r.mac, r.adapter
}

func NewOpenBoxSourceMAC(payload, adapter string) (*OpenBoxSourceMAC, error) {
	mac := openbox.ParseTerminalMAC(payload)
	if mac == "" {
		return nil, errPayload
	}
	return &OpenBoxSourceMAC{mac: mac, adapter: adapter}, nil
}
