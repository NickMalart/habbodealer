# Dynamic multiplexer: fans any number of Habbo Keystone clients out to patched G-Earth
# instances opened on demand from the control panel. Paths relative to this file's folder.
# Client (TLS) -> FRONT -> [first free & listening G-Earth] -> BACK (mTLS) -> real server
import socket, ssl, threading, datetime, os
HERE =os.path.dirname(os.path.abspath(__file__))
CERTS=os.path.join(HERE,"certs")
LOG  =os.path.join(HERE,"packets_multi.log")
FRONTS=[("127.0.0.2",40003),("127.0.0.10",40003)]  # accept either redirect address
REAL =("35.71.185.64",40003)     # real game-ous server (mTLS)
MAX=8                            # max simultaneous G-Earth instances

def gearth_addr(i): return (f"127.0.0.{22+4*(i-1)}",40001)   # G-Earth game-ous listener
def back_addr(i):   return (f"127.0.2.{i}",40001)            # our back-leg / its upstream

lock=threading.Lock()
busy=set()

def log(m):
    line=f"[{datetime.datetime.now().strftime('%H:%M:%S')}] {m}"
    try: open(LOG,"a",encoding="utf-8").write(line+"\n")
    except: pass
    print(line,flush=True)

srv=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
srv.load_cert_chain(os.path.join(CERTS,"game_cert.pem"),os.path.join(CERTS,"game_key.pem"))
srv.verify_mode=ssl.CERT_NONE
up=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
up.check_hostname=False; up.verify_mode=ssl.CERT_NONE
up.load_cert_chain(os.path.join(CERTS,"client_cert.pem"),os.path.join(CERTS,"client_key.pem"))

def pipe(a,b,tag):
    try:
        while True:
            d=a.recv(65536)
            if not d: break
            log(f"{tag} {len(d)}B {d[:24].hex(' ')}")
            b.sendall(d)
    except Exception as e: log(f"{tag} end {e!r}")
    finally:
        try: b.shutdown(socket.SHUT_RDWR)
        except: pass

def claim():
    with lock:
        for i in range(1,MAX+1):
            if i in busy: continue
            try:
                g=socket.create_connection(gearth_addr(i),2); g.settimeout(None)
            except Exception:
                continue
            busy.add(i)
            return i,g
    return None,None

def front(conn,addr):
    # finish the client TLS handshake FIRST so throwaway probe connections
    # (which EOF before sending anything) never consume a G-Earth instance.
    try:
        c=srv.wrap_socket(conn,server_side=True); c.settimeout(None)
    except Exception as e:
        log(f"-- client {addr} TLS aborted (probe?), ignoring: {e!r}")
        try: conn.close()
        except: pass
        return
    i,g=claim()
    if i is None:
        log(f"!! no free/open G-Earth for client {addr}; open one in the control panel. dropping")
        try: c.close()
        except: pass
        return
    log(f"== client {addr} -> inst{i} (G-Earth {gearth_addr(i)}) linked ==")
    t=threading.Thread(target=pipe,args=(c,g,f">>C2G[inst{i}]"),daemon=True); t.start()
    pipe(g,c,f"<<G2C[inst{i}]")
    with lock: busy.discard(i)
    log(f"== [inst{i}] freed ==")

def back(conn,addr,i):
    log(f"== BACK[inst{i}] from G-Earth {addr} ==")
    conn.settimeout(None)
    try:
        raw=socket.create_connection(REAL,10)
        us=up.wrap_socket(raw,server_hostname=None); us.settimeout(None)
    except Exception as e:
        log(f"!! BACK[inst{i}] mTLS fail {e!r}"); conn.close(); return
    log(f"   BACK[inst{i}] mTLS ok")
    t=threading.Thread(target=pipe,args=(conn,us,f">>G2S[inst{i}]"),daemon=True); t.start()
    pipe(us,conn,f"<<S2G[inst{i}]")

def serve_back(i):
    s=socket.socket(socket.AF_INET,socket.SOCK_STREAM)
    s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
    try:
        s.bind(back_addr(i)); s.listen(50)
    except Exception as e:
        log(f"!! back-leg inst{i} bind {back_addr(i)} fail {e!r}"); return
    log(f"BACK[inst{i}] listening {back_addr(i)}")
    while True:
        conn,addr=s.accept()
        threading.Thread(target=back,args=(conn,addr,i),daemon=True).start()

def serve_front(bind):
    s=socket.socket(socket.AF_INET,socket.SOCK_STREAM)
    s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,1)
    try:
        s.bind(bind); s.listen(50)
    except Exception as e:
        log(f"!! front bind {bind} fail {e!r}"); return
    log(f"FRONT listening {bind}")
    while True:
        conn,addr=s.accept()
        threading.Thread(target=front,args=(conn,addr),daemon=True).start()

if __name__=="__main__":
    log(f"==== DYNAMIC MUX start, up to {MAX} instances ====")
    for i in range(1,MAX+1):
        threading.Thread(target=serve_back,args=(i,),daemon=True).start()
    for fb in FRONTS[1:]:
        threading.Thread(target=serve_front,args=(fb,),daemon=True).start()
    serve_front(FRONTS[0])
