#!/usr/bin/env python3
"""Minimal local TCP/TLS mock listener for Habbo Origins Keystone."""

import argparse
import selectors
import signal
import socket
import ssl
import sys
import time
from datetime import datetime


def ts() -> str:
    return datetime.now().strftime("%H:%M:%S.%f")[:-3]


def format_hex_ascii(data: bytes) -> str:
    hex_part = " ".join(f"{b:02X}" for b in data)
    ascii_part = "".join(chr(b) if 32 <= b < 127 else "." for b in data)
    return f"hex=[{hex_part}] ascii=[{ascii_part}]"


def handle_client(
    conn: socket.socket,
    addr,
    listen_port: int,
    read_timeout: float,
    ssl_ctx: ssl.SSLContext | None,
) -> None:
    src_ip, src_port = addr
    mode = "TLS" if ssl_ctx is not None else "TCP"
    print(f"[{ts()}] CONNECT({mode}) 127.0.0.1:{listen_port} <- {src_ip}:{src_port}", flush=True)
    active_sock: socket.socket = conn
    try:
        conn.settimeout(read_timeout)
        if ssl_ctx is not None:
            try:
                tls_sock = ssl_ctx.wrap_socket(conn, server_side=True)
                active_sock = tls_sock
                cipher = tls_sock.cipher()
                version = tls_sock.version()
                print(
                    f"[{ts()}] TLS_OK  127.0.0.1:{listen_port} <- {src_ip}:{src_port} version={version} cipher={cipher}",
                    flush=True,
                )
            except ssl.SSLEOFError as exc:
                print(
                    f"[{ts()}] TLS_EOF 127.0.0.1:{listen_port} <- {src_ip}:{src_port} (EOF during handshake: {exc})",
                    flush=True,
                )
                return
            except ssl.SSLError as exc:
                print(
                    f"[{ts()}] TLS_ERR 127.0.0.1:{listen_port} <- {src_ip}:{src_port} ({exc})",
                    flush=True,
                )
                return
            except socket.timeout:
                print(
                    f"[{ts()}] TLS_TMO 127.0.0.1:{listen_port} <- {src_ip}:{src_port} (handshake timeout after {read_timeout:.1f}s)",
                    flush=True,
                )
                return

        try:
            data = active_sock.recv(128)
        except socket.timeout:
            print(
                f"[{ts()}] DATA    127.0.0.1:{listen_port} <- {src_ip}:{src_port} (0 bytes, read timeout after {read_timeout:.1f}s)",
                flush=True,
            )
        except ssl.SSLError as exc:
            print(
                f"[{ts()}] SSL_RD  127.0.0.1:{listen_port} <- {src_ip}:{src_port} ({exc})",
                flush=True,
            )
        else:
            if data:
                label = "TLS_DATA" if ssl_ctx is not None else "DATA"
                print(
                    f"[{ts()}] {label:<7} 127.0.0.1:{listen_port} <- {src_ip}:{src_port} ({len(data)} bytes) {format_hex_ascii(data)}",
                    flush=True,
                )
            else:
                print(
                    f"[{ts()}] CLOSE   127.0.0.1:{listen_port} <- {src_ip}:{src_port} (EOF, 0 bytes sent)",
                    flush=True,
                )
    except OSError as exc:
        print(f"[{ts()}] ERROR   127.0.0.1:{listen_port} <- {src_ip}:{src_port} ({exc})", flush=True)
    finally:
        try:
            active_sock.close()
        except OSError:
            pass


def main() -> int:
    parser = argparse.ArgumentParser(description="Mock TCP/TLS listener for Habbo Origins Keystone")
    parser.add_argument("--host", default="127.0.0.1", help="Bind host (default: 127.0.0.1)")
    parser.add_argument("--ports", nargs="+", type=int, default=[40002, 40003, 40004], help="TCP ports to listen on")
    parser.add_argument("--tls-ports", nargs="*", type=int, default=[], help="Subset of ports to wrap with TLS")
    parser.add_argument("--tls-cert", default="", help="Path to TLS server certificate (PEM)")
    parser.add_argument("--tls-key", default="", help="Path to TLS server private key (PEM)")
    parser.add_argument("--read-timeout", type=float, default=3.0, help="Seconds to wait for handshake/initial bytes")
    parser.add_argument("--duration", type=float, default=0.0, help="Auto-stop after N seconds (0 = until Ctrl+C)")
    args = parser.parse_args()

    tls_ports = set(args.tls_ports)
    ssl_ctx: ssl.SSLContext | None = None
    if tls_ports:
        if not args.tls_cert or not args.tls_key:
            print("ERROR: --tls-cert and --tls-key are required when --tls-ports is specified", file=sys.stderr)
            return 2
        ssl_ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
        ssl_ctx.check_hostname = False
        ssl_ctx.verify_mode = ssl.CERT_NONE
        ssl_ctx.load_cert_chain(certfile=args.tls_cert, keyfile=args.tls_key)

    running = True

    def stop_handler(signum, _frame):
        nonlocal running
        running = False

    signal.signal(signal.SIGINT, stop_handler)
    signal.signal(signal.SIGTERM, stop_handler)

    sel = selectors.DefaultSelector()
    sockets = []
    counts = {p: 0 for p in args.ports}

    try:
        for port in args.ports:
            srv = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            srv.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
            srv.bind((args.host, port))
            srv.listen(16)
            srv.setblocking(False)
            sel.register(srv, selectors.EVENT_READ, data=port)
            sockets.append(srv)
            mode = "TLS" if port in tls_ports else "TCP"
            print(f"[{ts()}] LISTENING({mode}) on {args.host}:{port}", flush=True)

        start_time = time.monotonic()
        while running:
            if args.duration > 0 and (time.monotonic() - start_time) >= args.duration:
                break
            events = sel.select(timeout=0.2)
            for key, _mask in events:
                port = key.data
                srv = key.fileobj
                try:
                    conn, addr = srv.accept()
                except OSError:
                    continue
                counts[port] += 1
                handle_client(conn, addr, port, args.read_timeout, ssl_ctx if port in tls_ports else None)
    finally:
        for srv in sockets:
            try:
                sel.unregister(srv)
            except Exception:
                pass
            try:
                srv.close()
            except OSError:
                pass
        sel.close()
        summary = ", ".join(f"{args.host}:{p}={c}" for p, c in counts.items())
        print(f"[{ts()}] STOPPED (connections: {summary})", flush=True)

    return 0


if __name__ == "__main__":
    sys.exit(main())
