package tun

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"github.com/sagernet/sing-tun/internal/winsys"
	"golang.org/x/sys/windows"
)

// Use the effective policy, including Group Policy, rather than guessing which
// registry hive wins. No rule or network setting is changed by this query.
const openboxNRPTQuery = `[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false)
$ProgressPreference='SilentlyContinue'; $ErrorActionPreference='Stop'
$items=@(Get-DnsClientNrptPolicy -Effective -ErrorAction Stop | ForEach-Object {
 [pscustomobject]@{
  namespaces=@($_.Namespace | ForEach-Object { [string]$_ })
  servers=@($_.NameServers | ForEach-Object { [string]$_ })
  directAccessServers=@(if ($_.DirectAccessEnabled) { $_.DirectAccessDnsServers | ForEach-Object { [string]$_ } })
 }
})
ConvertTo-Json -InputObject $items -Depth 4 -Compress`

func openboxNRPTResolvers() ([]netip.Addr, error) {
	directory, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, filepath.Join(directory, "WindowsPowerShell", "v1.0", "powershell.exe"), "-NoProfile", "-NonInteractive", "-Command", openboxNRPTQuery)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.WaitDelay = 500 * time.Millisecond
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("query effective NRPT: %w", err)
	}
	return openboxNRPTAddresses(data)
}

// DNS only, exact resolver address, same dynamic session as the TUN's filters.
// Weight 11 is above the DNS block (10), below disabled-IPv6 enforcement (12).
// A soft permit still respects other applications' firewall sublayers.
func openboxPermitNRPTDNS(engine uintptr, subLayer windows.GUID, addresses []netip.Addr) error {
	for _, address := range addresses {
		conditions := make([]winsys.FWPM_FILTER_CONDITION0, 3)
		conditions[0].FieldKey = winsys.FWPM_CONDITION_IP_REMOTE_PORT
		conditions[0].MatchType = winsys.FWP_MATCH_EQUAL
		conditions[0].ConditionValue.Type = winsys.FWP_UINT16
		conditions[0].ConditionValue.Value = 53
		conditions[1].FieldKey = winsys.FWPM_CONDITION_IP_PROTOCOL
		conditions[1].MatchType = winsys.FWP_MATCH_EQUAL
		conditions[1].ConditionValue.Type = winsys.FWP_UINT8
		conditions[2].FieldKey = winsys.FWPM_CONDITION_IP_REMOTE_ADDRESS
		conditions[2].MatchType = winsys.FWP_MATCH_EQUAL
		layer := winsys.FWPM_LAYER_ALE_AUTH_CONNECT_V4
		var ipv6 winsys.FWP_BYTE_ARRAY16
		if address.Is4() {
			ip := address.As4()
			conditions[2].ConditionValue.Type = winsys.FWP_UINT32
			conditions[2].ConditionValue.Value = uintptr(binary.BigEndian.Uint32(ip[:]))
		} else {
			layer = winsys.FWPM_LAYER_ALE_AUTH_CONNECT_V6
			ipv6.ByteArray16 = address.As16()
			conditions[2].ConditionValue.Type = winsys.FWP_BYTE_ARRAY16_TYPE
			conditions[2].ConditionValue.Value = uintptr(unsafe.Pointer(&ipv6))
		}
		if zone := address.Zone(); zone != "" {
			index, err := strconv.Atoi(zone)
			if err != nil {
				iface, e := net.InterfaceByName(zone)
				if e != nil {
					return e
				}
				index = iface.Index
			}
			if index <= 0 {
				return fmt.Errorf("invalid NRPT interface scope")
			}
			condition := winsys.FWPM_FILTER_CONDITION0{FieldKey: winsys.FWPM_CONDITION_LOCAL_INTERFACE_INDEX, MatchType: winsys.FWP_MATCH_EQUAL}
			condition.ConditionValue.Type = winsys.FWP_UINT32
			condition.ConditionValue.Value = uintptr(uint32(index))
			conditions = append(conditions, condition)
		}
		for _, protocol := range []uint8{6, 17} {
			conditions[1].ConditionValue.Value = uintptr(protocol)
			filter := winsys.FWPM_FILTER0{}
			filter.FilterCondition = &conditions[0]
			filter.NumFilterConditions = uint32(len(conditions))
			filter.DisplayData = winsys.CreateDisplayData(TunnelType, "allow scoped NRPT dns")
			filter.SubLayerKey = subLayer
			filter.LayerKey = layer
			filter.Action.Type = winsys.FWP_ACTION_PERMIT
			filter.Weight.Type = winsys.FWP_UINT8
			filter.Weight.Value = 11
			var id uint64
			err := winsys.FwpmFilterAdd0(engine, &filter, 0, &id)
			runtime.KeepAlive(&ipv6)
			runtime.KeepAlive(conditions)
			if err != nil {
				return fmt.Errorf("allow scoped NRPT DNS: %w", err)
			}
		}
	}
	return nil
}
