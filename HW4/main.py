import argparse
from ipaddress import ip_address
from os import getpid
from whois import lookup_asn

from scapy.layers.inet import ICMP, IP, TCP, UDP
from scapy.layers.inet6 import IPv6, ICMPv6DestUnreach, ICMPv6EchoReply, ICMPv6EchoRequest
from scapy.sendrecv import sr


def reached(reply, target, protocol) -> bool:
    if ip_address(reply.src) != target:
        return False

    body = reply.payload
    if protocol == "icmp":
        return isinstance(body, ICMPv6EchoReply) or (
            isinstance(body, ICMP) and body.type == 0
        )
    if protocol == "udp":
        return (
            isinstance(body, ICMPv6DestUnreach) and body.code == 4
        ) or (
            isinstance(body, ICMP) and body.type == 3 and body.code == 3
        )
    return isinstance(body, TCP) and (
        bool(body.flags.R) or (body.flags.S and body.flags.A)
    )


parser = argparse.ArgumentParser(prog="traceroute")
parser.add_argument("-t", type=float, default=2, help="set timeout")
parser.add_argument("-p", type=int, help="port")
parser.add_argument("-n", type=int, default=30, help="number of requests")
parser.add_argument("-v", action="store_true", help="show the ASN of each hop")
parser.add_argument("target", type=ip_address, metavar="IP_ADDRESS")
parser.add_argument("protocol", choices=("tcp", "udp", "icmp"))
args = parser.parse_args()

if not 1 <= args.n <= 255:
    parser.error("number of requests must be 1..255")
if not 0 < args.t < float("inf"):
    parser.error("timeout value must be positive and finite")
if args.p is not None and not 1 <= args.p <= 65535:
    parser.error("port value must be 1..65535")

if args.p is not None :
    port = args.p
elif args.protocol == "tcp":
    port = 80
else:
   port = 33434
target = str(args.target)
is_ipv6 = args.target.version == 6

for hop in range(1, args.n + 1):
    if is_ipv6:
        ip = IPv6(dst=target, hlim=hop)
    else:
        ip = IP(dst=target, ttl=hop)

    if args.protocol == "icmp":
        echo = ICMPv6EchoRequest if is_ipv6 else ICMP
        probe = ip / echo(id=getpid() & 0xFFFF, seq=hop)
    elif args.protocol == "udp":
        probe = ip / UDP(sport=49152 + hop, dport=port)
    else:
        probe = ip / TCP(sport=49152 + hop, dport=port, flags="S", seq=hop)

    answered, _ = sr(probe, timeout=args.t, verbose=0)
    if not answered:
        print(f"{hop} *")
        continue

    sent, reply = answered[0]
    rtt = float(reply.time - sent.sent_time) * 1000
    line = f"{hop} {reply.src} {rtt:.2f}"
    if args.v:
        line += f" {lookup_asn(reply.src)}"
    print(line)

    if reached(reply, args.target, args.protocol):
        break
