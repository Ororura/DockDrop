package platform

import (
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
)

func ListenAddress(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}

func DiscoverAccessURLs(host string, port int) ([]string, string, error) {
	var urls []string
	addURL := func(url string) {
		if !slices.Contains(urls, url) {
			urls = append(urls, url)
		}
	}

	switch host {
	case "", "0.0.0.0", "::":
		addURL(fmt.Sprintf("http://localhost:%d", port))
		ips, err := localPrivateIPv4s()
		if err != nil {
			return nil, "", err
		}
		for _, ip := range ips {
			addURL(fmt.Sprintf("http://%s:%d", ip, port))
		}
	default:
		addURL(fmt.Sprintf("http://%s:%d", host, port))
		if host == "127.0.0.1" || host == "localhost" {
			addURL(fmt.Sprintf("http://localhost:%d", port))
		}
	}

	if len(urls) == 0 {
		urls = append(urls, fmt.Sprintf("http://localhost:%d", port))
	}

	primary := urls[0]
	for _, url := range urls {
		if url != fmt.Sprintf("http://localhost:%d", port) {
			primary = url
			break
		}
	}

	return urls, primary, nil
}

func localPrivateIPv4s() ([]string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("list network interfaces: %w", err)
	}

	var ips []string
	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			prefix, err := netip.ParsePrefix(addr.String())
			if err != nil {
				continue
			}
			ip := prefix.Addr()
			if !ip.Is4() || !ip.IsPrivate() {
				continue
			}
			ips = append(ips, ip.String())
		}
	}

	slices.Sort(ips)
	ips = slices.Compact(ips)
	return ips, nil
}
