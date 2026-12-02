package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"golang.org/x/net/ipv4"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
)

func parseArgs(optns []string) (options, error) {
	var config options
	var timeoutStr string

	fs := flag.NewFlagSet("traceroute", flag.ContinueOnError)
	config.bindFlags(fs, &timeoutStr)
	if err := fs.Parse(optns); err != nil {
		return config, err
	}

	args := fs.Args()
	if len(args) != 2 {
		return config, fmt.Errorf("usage: traceroute [OPTIONS] IP_ADDRESS {tcp|udp|icmp}")
	}
	if config.NumRequests < 1 || config.NumRequests > 255 {
		return config, fmt.Errorf("-n must be between 1 and 255")
	}

	ip := net.ParseIP(args[0])
	if ip == nil {
		return config, fmt.Errorf("invalid IP address: %v", args[0])
	}
	config.TargetIP = ip
	proto, err := parseProtocolType(args[1])
	if err != nil {
		return config, err
	}
	config.Protocol = proto

	if sec, err := strconv.ParseFloat(timeoutStr, 64); err == nil && sec > 0 {
		config.Timeout = time.Duration(sec * float64(time.Second))
	} else {
		return config, fmt.Errorf("invalid timeout: %v", timeoutStr)
	}

	return config, nil
}

func buildICMP(id, seq uint16) []byte {
	icmpLayer := &layers.ICMPv4{
		TypeCode: layers.CreateICMPv4TypeCode(layers.ICMPv4TypeEchoRequest, 0),
		Id:       id,
		Seq:      seq,
	}

	buf := gopacket.NewSerializeBuffer()
	opts := gopacket.SerializeOptions{
		FixLengths:       true,
		ComputeChecksums: true,
	}

	gopacket.SerializeLayers(buf, opts, icmpLayer, gopacket.Payload([]byte("ping")))
	return buf.Bytes()

}

func probeICMP(conn net.PacketConn, opts options, id uint16, ttl int) (net.Addr, time.Duration, bool) {
	pconn := ipv4.NewPacketConn(conn)
	pconn.SetTTL(ttl)
	conn.SetReadDeadline(time.Now().Add(opts.Timeout))

	packet := buildICMP(id, uint16(ttl))
	start := time.Now()
	conn.WriteTo(packet, &net.IPAddr{IP: opts.TargetIP})

	buf := make([]byte, 65536)
	for {
		n, peer, err := conn.ReadFrom(buf)
		if err != nil {
			return nil, 0, false
		}

		pckt := gopacket.NewPacket(buf[:n], layers.LayerTypeICMPv4, gopacket.Default)
		icmpLayer, ok := pckt.Layer(layers.LayerTypeICMPv4).(*layers.ICMPv4)
		if !ok {
			continue
		}

		if icmpLayer.TypeCode.Type() == layers.ICMPv4TypeEchoReply && icmpLayer.Id == id && icmpLayer.Seq == uint16(ttl) {
			return peer, time.Since(start), true
		}
		if icmpLayer.TypeCode.Type() == layers.ICMPv4TypeTimeExceeded {
			inner := gopacket.NewPacket(icmpLayer.Payload, layers.LayerTypeIPv4, gopacket.Default)
			if innerICMPLayer := inner.Layer(layers.LayerTypeICMPv4); innerICMPLayer != nil {
				innerICMP, ok := innerICMPLayer.(*layers.ICMPv4)
				if ok && innerICMP.Id == id && innerICMP.Seq == uint16(ttl) {
					return peer, time.Since(start), false
				}
			}
		}
	}
}

func main() {
	optns, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "error parsing args: %v\n", err)
		return
	}

	conn, err := net.ListenPacket("ip4:icmp", "0.0.0.0")
	if err != nil {
		fmt.Fprintln(os.Stderr, "open ICMP socket:", err)
		return
	}
	defer conn.Close()

	id := uint16(os.Getpid() & 0xffff)

	for ttl := 1; ttl <= optns.NumRequests; ttl++ {
		peer, rtt, reached := probeICMP(conn, optns, id, ttl)
		if peer == nil {
			fmt.Printf("%d *\n", ttl)
			continue
		}
		fmt.Printf("%d %s %d\n", ttl, peer.String(), rtt.Milliseconds())

		if reached {
			break
		}
	}
}
