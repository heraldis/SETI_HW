package main

import (
	"flag"
	"fmt"
	"net"
	"net/netip"
	"time"
)

type protocolType string

const (
	TCP  protocolType = "tcp"
	UDP  protocolType = "udp"
	ICMP protocolType = "icmp"
)

func parseProtocolType(s string) (protocolType, error) {
	p := protocolType(s)
	switch p {
	case TCP, UDP, ICMP:
		return p, nil
	default:
		return "", fmt.Errorf("unknown protocol type: %v", s)
	}
}

type probeResult struct {
	ResponderIP netip.Addr
	RTT         time.Duration
	Reached     bool
	Timeout     bool
}

type options struct {
	Timeout     time.Duration
	Port        int
	NumRequests int
	ShowAS      bool
	TargetIP    net.IP
	Protocol    protocolType
}

func (o *options) bindFlags(fs *flag.FlagSet, timeoutStr *string) {
	fs.StringVar(timeoutStr, "t", "2", "timeout")
	fs.IntVar(&o.Port, "p", 4, "port")
	fs.IntVar(&o.NumRequests, "n", 30, "number of requests")
	fs.BoolVar(&o.ShowAS, "v", false, "autonomus system number")
}
