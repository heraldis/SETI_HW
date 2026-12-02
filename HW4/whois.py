import socket
from ipaddress import ip_address


def lookup_asn(ip):
    target = ip_address(ip)
    if not target.is_global or target.is_multicast:
        return "-"

    try:
        with socket.create_connection(("whois.cymru.com", 43), timeout=8) as conn:
            conn.sendall(f" -v {target}\r\n".encode("ascii"))

            with conn.makefile("r", encoding="utf-8", errors="replace") as response:
                for line in response:
                    fields = line.split("|")
                    if len(fields) < 2:
                        continue

                    asn, reported_ip = fields[0].strip(), fields[1].strip()
                    try:
                        if ip_address(reported_ip) != target:
                            continue
                    except ValueError:
                        continue

                    return f"AS{asn}" if asn.isdecimal() else "-"
    except OSError:
        pass

    return "-"
