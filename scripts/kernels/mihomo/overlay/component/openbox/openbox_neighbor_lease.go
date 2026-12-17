// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2022 by nekohasekai <contact-sagernet@sekai.icu>
// From sing-box v1.14.4 route/neighbor_resolver_lease.go; package adjusted for Mihomo.

package openbox

import (
	"bufio"
	"encoding/hex"
	"maps"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type leaseFileStat struct {
	path    string
	exists  bool
	modTime time.Time
	size    int64
}

type leaseFileCache struct {
	mu         sync.Mutex
	stats      []leaseFileStat
	nextExpiry int64
	ipToMAC    map[netip.Addr]net.HardwareAddr
	normalized map[netip.Addr]string
}

var defaultLeaseCache leaseFileCache

func snapshotLeaseStats(leaseFiles []string) []leaseFileStat {
	stats := make([]leaseFileStat, len(leaseFiles))
	for i, path := range leaseFiles {
		info, err := os.Stat(path)
		if err == nil {
			stats[i] = leaseFileStat{
				path:    path,
				exists:  true,
				modTime: info.ModTime(),
				size:    info.Size(),
			}
		} else {
			stats[i] = leaseFileStat{path: path}
		}
	}
	return stats
}

func sameLeaseStats(a, b []leaseFileStat) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].path != b[i].path || a[i].exists != b[i].exists || a[i].size != b[i].size || !a[i].modTime.Equal(b[i].modTime) {
			return false
		}
	}
	return true
}

func recordLeaseExpiry(nextExpiry *int64, expiry int64) {
	if nextExpiry == nil || expiry <= 0 {
		return
	}
	if *nextExpiry == 0 || expiry < *nextExpiry {
		*nextExpiry = expiry
	}
}

func (c *leaseFileCache) load(leaseFiles []string) (map[netip.Addr]net.HardwareAddr, map[netip.Addr]string, bool) {
	nowUnix := time.Now().Unix()
	stats := snapshotLeaseStats(leaseFiles)
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.ipToMAC != nil && sameLeaseStats(c.stats, stats) && (c.nextExpiry == 0 || nowUnix <= c.nextExpiry) {
		return c.ipToMAC, c.normalized, false
	}
	leaseIPToMAC := make(map[netip.Addr]net.HardwareAddr)
	var nextExpiry int64
	for i := range stats {
		if !stats[i].exists {
			continue
		}
		if info := parseLeaseFileWithExpiry(stats[i].path, leaseIPToMAC, nil, nil, &nextExpiry); info != nil {
			stats[i].modTime = info.ModTime()
			stats[i].size = info.Size()
		}
	}
	normalized := make(map[netip.Addr]string, len(leaseIPToMAC))
	for ip, mac := range leaseIPToMAC {
		normalized[ip] = ParseTerminalMAC(mac.String())
	}
	c.stats = stats
	c.nextExpiry = nextExpiry
	c.ipToMAC = leaseIPToMAC
	c.normalized = normalized
	return leaseIPToMAC, normalized, true
}

func parseLeaseFile(path string, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string) {
	parseLeaseFileWithExpiry(path, ipToMAC, ipToHostname, macToHostname, nil)
}

func parseLeaseFileWithExpiry(path string, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string, nextExpiry *int64) os.FileInfo {
	file, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer file.Close()
	info, _ := file.Stat()
	if strings.HasSuffix(path, "dhcpd_leases") {
		parseBootpdLeases(file, ipToMAC, ipToHostname, macToHostname, nextExpiry)
		return info
	}
	if strings.HasSuffix(path, "kea-leases4.csv") {
		parseKeaCSV4(file, ipToMAC, ipToHostname, macToHostname)
		return info
	}
	if strings.HasSuffix(path, "kea-leases6.csv") {
		parseKeaCSV6(file, ipToMAC, ipToHostname, macToHostname)
		return info
	}
	if strings.HasSuffix(path, "dhcpd.leases") {
		parseISCDhcpd(file, ipToMAC, ipToHostname, macToHostname)
		return info
	}
	parseDnsmasqOdhcpd(file, ipToMAC, ipToHostname, macToHostname, nextExpiry)
	return info
}

// ReloadLeaseFiles parses DHCP lease files into an IP->MAC map, skipping disk
// reads when file (mtime, size) metadata has not changed and avoiding unused
// hostname map allocations.
func ReloadLeaseFiles(leaseFiles []string) (leaseIPToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string) {
	cached, _, _ := defaultLeaseCache.load(leaseFiles)
	return maps.Clone(cached), nil, nil
}

func parseDnsmasqOdhcpd(file *os.File, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string, nextExpiry *int64) {
	now := time.Now().Unix()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "duid ") {
			continue
		}
		if strings.HasPrefix(line, "# ") {
			parseOdhcpdLine(line[2:], now, ipToMAC, ipToHostname, macToHostname, nextExpiry)
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		expiry, err := strconv.ParseInt(fields[0], 10, 64)
		if err != nil {
			continue
		}
		if expiry != 0 && expiry < now {
			continue
		}
		recordLeaseExpiry(nextExpiry, expiry)
		if strings.Contains(fields[1], ":") {
			mac, macErr := net.ParseMAC(fields[1])
			if macErr != nil {
				continue
			}
			address, addrOK := netip.AddrFromSlice(net.ParseIP(fields[2]))
			if !addrOK {
				continue
			}
			address = address.Unmap()
			ipToMAC[address] = mac
			hostname := fields[3]
			if hostname != "*" {
				if ipToHostname != nil {
					ipToHostname[address] = hostname
				}
				if macToHostname != nil {
					macToHostname[mac.String()] = hostname
				}
			}
		} else {
			var mac net.HardwareAddr
			if len(fields) >= 5 {
				duid, duidErr := parseDUID(fields[4])
				if duidErr == nil {
					mac, _ = extractMACFromDUID(duid)
				}
			}
			address, addrOK := netip.AddrFromSlice(net.ParseIP(fields[2]))
			if !addrOK {
				continue
			}
			address = address.Unmap()
			if mac != nil {
				ipToMAC[address] = mac
			}
			hostname := fields[3]
			if hostname != "*" {
				if ipToHostname != nil {
					ipToHostname[address] = hostname
				}
				if mac != nil && macToHostname != nil {
					macToHostname[mac.String()] = hostname
				}
			}
		}
	}
}

func parseOdhcpdLine(line string, now int64, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string, nextExpiry *int64) {
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return
	}
	validTime, err := strconv.ParseInt(fields[4], 10, 64)
	if err != nil {
		return
	}
	if validTime == 0 {
		return
	}
	if validTime > 0 && validTime < now {
		return
	}
	recordLeaseExpiry(nextExpiry, validTime)
	hostname := fields[3]
	if hostname == "-" || strings.HasPrefix(hostname, `broken\x20`) {
		hostname = ""
	}
	if len(fields) >= 8 && fields[2] == "ipv4" {
		mac, macErr := net.ParseMAC(fields[1])
		if macErr != nil {
			return
		}
		addressField := fields[7]
		slashIndex := strings.IndexByte(addressField, '/')
		if slashIndex >= 0 {
			addressField = addressField[:slashIndex]
		}
		address, addrOK := netip.AddrFromSlice(net.ParseIP(addressField))
		if !addrOK {
			return
		}
		address = address.Unmap()
		ipToMAC[address] = mac
		if hostname != "" {
			if ipToHostname != nil {
				ipToHostname[address] = hostname
			}
			if macToHostname != nil {
				macToHostname[mac.String()] = hostname
			}
		}
		return
	}
	var mac net.HardwareAddr
	duidHex := fields[1]
	duidBytes, hexErr := hex.DecodeString(duidHex)
	if hexErr == nil {
		mac, _ = extractMACFromDUID(duidBytes)
	}
	for i := 7; i < len(fields); i++ {
		addressField := fields[i]
		slashIndex := strings.IndexByte(addressField, '/')
		if slashIndex >= 0 {
			addressField = addressField[:slashIndex]
		}
		address, addrOK := netip.AddrFromSlice(net.ParseIP(addressField))
		if !addrOK {
			continue
		}
		address = address.Unmap()
		if mac != nil {
			ipToMAC[address] = mac
		}
		if hostname != "" {
			if ipToHostname != nil {
				ipToHostname[address] = hostname
			}
			if mac != nil && macToHostname != nil {
				macToHostname[mac.String()] = hostname
			}
		}
	}
}

func parseISCDhcpd(file *os.File, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string) {
	scanner := bufio.NewScanner(file)
	var currentIP netip.Addr
	var currentMAC net.HardwareAddr
	var currentHostname string
	var currentActive bool
	var inLease bool
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "lease ") && strings.HasSuffix(line, "{") {
			ipString := strings.TrimSuffix(strings.TrimPrefix(line, "lease "), " {")
			parsed, addrOK := netip.AddrFromSlice(net.ParseIP(ipString))
			if addrOK {
				currentIP = parsed.Unmap()
				inLease = true
				currentMAC = nil
				currentHostname = ""
				currentActive = false
			}
			continue
		}
		if line == "}" && inLease {
			if currentActive && currentMAC != nil {
				ipToMAC[currentIP] = currentMAC
				if currentHostname != "" {
					if ipToHostname != nil {
						ipToHostname[currentIP] = currentHostname
					}
					if macToHostname != nil {
						macToHostname[currentMAC.String()] = currentHostname
					}
				}
			} else {
				delete(ipToMAC, currentIP)
				if ipToHostname != nil {
					delete(ipToHostname, currentIP)
				}
			}
			inLease = false
			continue
		}
		if !inLease {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "hardware ethernet "); ok {
			macString := strings.TrimSuffix(rest, ";")
			parsed, macErr := net.ParseMAC(macString)
			if macErr == nil {
				currentMAC = parsed
			}
		} else if rest, ok := strings.CutPrefix(line, "client-hostname "); ok {
			hostname := strings.TrimSuffix(rest, ";")
			hostname = strings.Trim(hostname, "\"")
			if hostname != "" {
				currentHostname = hostname
			}
		} else if rest, ok := strings.CutPrefix(line, "binding state "); ok {
			state := strings.TrimSuffix(rest, ";")
			currentActive = state == "active"
		}
	}
}

func parseKeaCSV4(file *os.File, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string) {
	scanner := bufio.NewScanner(file)
	firstLine := true
	for scanner.Scan() {
		if firstLine {
			firstLine = false
			continue
		}
		fields := strings.Split(scanner.Text(), ",")
		if len(fields) < 10 {
			continue
		}
		if fields[9] != "0" {
			continue
		}
		address, addrOK := netip.AddrFromSlice(net.ParseIP(fields[0]))
		if !addrOK {
			continue
		}
		address = address.Unmap()
		mac, macErr := net.ParseMAC(fields[1])
		if macErr != nil {
			continue
		}
		ipToMAC[address] = mac
		hostname := ""
		if len(fields) > 8 {
			hostname = fields[8]
		}
		if hostname != "" {
			if ipToHostname != nil {
				ipToHostname[address] = hostname
			}
			if macToHostname != nil {
				macToHostname[mac.String()] = hostname
			}
		}
	}
}

func parseKeaCSV6(file *os.File, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string) {
	scanner := bufio.NewScanner(file)
	firstLine := true
	for scanner.Scan() {
		if firstLine {
			firstLine = false
			continue
		}
		fields := strings.Split(scanner.Text(), ",")
		if len(fields) < 14 {
			continue
		}
		if fields[13] != "0" {
			continue
		}
		address, addrOK := netip.AddrFromSlice(net.ParseIP(fields[0]))
		if !addrOK {
			continue
		}
		address = address.Unmap()
		var mac net.HardwareAddr
		if fields[12] != "" {
			mac, _ = net.ParseMAC(fields[12])
		}
		if mac == nil {
			duid, duidErr := hex.DecodeString(strings.ReplaceAll(fields[1], ":", ""))
			if duidErr == nil {
				mac, _ = extractMACFromDUID(duid)
			}
		}
		hostname := ""
		if len(fields) > 11 {
			hostname = fields[11]
		}
		if mac != nil {
			ipToMAC[address] = mac
		}
		if hostname != "" {
			if ipToHostname != nil {
				ipToHostname[address] = hostname
			}
			if mac != nil && macToHostname != nil {
				macToHostname[mac.String()] = hostname
			}
		}
	}
}

func parseBootpdLeases(file *os.File, ipToMAC map[netip.Addr]net.HardwareAddr, ipToHostname map[netip.Addr]string, macToHostname map[string]string, nextExpiry *int64) {
	now := time.Now().Unix()
	scanner := bufio.NewScanner(file)
	var currentName string
	var currentIP netip.Addr
	var currentMAC net.HardwareAddr
	var currentLease int64
	var inBlock bool
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "{" {
			inBlock = true
			currentName = ""
			currentIP = netip.Addr{}
			currentMAC = nil
			currentLease = 0
			continue
		}
		if line == "}" && inBlock {
			if currentMAC != nil && currentIP.IsValid() {
				if currentLease == 0 || currentLease >= now {
					recordLeaseExpiry(nextExpiry, currentLease)
					ipToMAC[currentIP] = currentMAC
					if currentName != "" {
						if ipToHostname != nil {
							ipToHostname[currentIP] = currentName
						}
						if macToHostname != nil {
							macToHostname[currentMAC.String()] = currentName
						}
					}
				}
			}
			inBlock = false
			continue
		}
		if !inBlock {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		switch key {
		case "name":
			currentName = value
		case "ip_address":
			parsed, addrOK := netip.AddrFromSlice(net.ParseIP(value))
			if addrOK {
				currentIP = parsed.Unmap()
			}
		case "hw_address":
			typeAndMAC, hasSep := strings.CutPrefix(value, "1,")
			if hasSep {
				mac, macErr := net.ParseMAC(typeAndMAC)
				if macErr == nil {
					currentMAC = mac
				}
			}
		case "lease":
			leaseHex := strings.TrimPrefix(value, "0x")
			parsed, parseErr := strconv.ParseInt(leaseHex, 16, 64)
			if parseErr == nil {
				currentLease = parsed
			}
		}
	}
}
