"""Exercise the compiled CLI against loopback only. No accounts or lights needed."""
import fcntl
import json
import os
import pty
import select
import socketserver
import struct
import subprocess
import tempfile
import termios
import threading
import time
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path

lamp = dict(state=False, dimming=30, temp=3000)
calls = []


class Bulb(socketserver.DatagramRequestHandler):
    def handle(self):
        msg = json.load(self.rfile)
        method = msg["method"]
        calls.append(method)
        result = {"success": True}
        if method == "getPilot":
            result = lamp
        elif method == "getSystemConfig":
            result = {"friendlyName": "Desk"}
        elif method == "setPilot":
            self.wfile.write(b'{"error":{"code":-32602}}')
            return
        elif method == "setState":
            lamp.update(msg["params"])
        elif method == "registration":
            assert msg["params"]["phoneIp"] == "127.0.0.1"
        self.wfile.write(json.dumps({"result": result}).encode())


class Jev(BaseHTTPRequestHandler):
    def do_POST(self):
        assert self.headers["Authorization"] == "Bearer demo"
        body = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        assert body["state"]["request"] == 'read "now"'
        assert set(body["questions"]) == {"power", "activity", "brightness", "warmth"}
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b'{"answers":{"power":{"choice":"on"},"brightness":{"score":2},"warmth":{"score":1}}}')


def dashboard(cmd, env):
    master, slave = pty.openpty()
    fcntl.ioctl(slave, termios.TIOCSWINSZ, struct.pack("HHHH", 24, 80, 0, 0))
    old = termios.tcgetattr(slave)
    proc = subprocess.Popen(cmd, env=env, stdin=slave, stdout=slave, stderr=slave)
    try:
        screen = b""
        deadline = time.monotonic() + 5
        while b"Focus" not in screen and time.monotonic() < deadline:
            if select.select([master], [], [], 0.2)[0]:
                screen += os.read(master, 65536)
        assert b"Focus" in screen, screen[-500:]
        for keys, expected in [(b"\x1b[B\x1b[C", 3750), (b"3", 2700)]:
            os.write(master, keys)
            deadline = time.monotonic() + 4
            while lamp["temp"] != expected and time.monotonic() < deadline:
                if select.select([master], [], [], 0.1)[0]:
                    os.read(master, 65536)
            assert lamp["temp"] == expected
        os.write(master, b"q")
        assert proc.wait(timeout=4) == 0
        # Darwin sets PENDIN (pending input retype) on return to canonical mode.
        restored = termios.tcgetattr(slave)
        for attrs in (old, restored):
            attrs[3] &= ~termios.PENDIN
        assert restored == old
        assert lamp["temp"] == 2700 and lamp["dimming"] == 25
    finally:
        if proc.poll() is None:
            proc.kill()
            proc.wait()
        os.close(master)
        os.close(slave)


with tempfile.TemporaryDirectory() as home, socketserver.UDPServer(("127.0.0.1", 38899), Bulb) as bulb, HTTPServer(("127.0.0.1", 0), Jev) as jev:
    for server in (bulb, jev):
        threading.Thread(target=server.serve_forever, daemon=True).start()
    cmd = [os.getenv("GLOWTIME_BIN", "./glowtime"), "--host", "127.0.0.1"]
    env = dict(HOME=home, PATH="/usr/bin:/bin", TERM="xterm-256color",
               JEV_BASE_URL=f"http://127.0.0.1:{jev.server_port}/")
    credentials = Path(home, ".config/glowtime/jev.env")
    credentials.parent.mkdir(parents=True)
    credentials.write_text("# test\nexport JEV_API_KEY='demo'\n")
    assert subprocess.check_output(cmd + ["--brightness", "150", "--temp", "3500"], env=env) == b"Desk: 3500 K, 100% brightness\n"
    assert calls[2:5] == ["registration", "setPilot", "setState"]
    assert subprocess.check_output(cmd + ["--comment"], input=b'read "now"\n', env=env) == b"Desk: 51% brightness, 3650 K\n"
    config = Path(home, "Library/Application Support/glowtime/config.json")
    assert json.loads(config.read_text())["last_light"]["address"] == "127.0.0.1"
    assert config.stat().st_mode & 0o077 == 0
    assert config.parent.stat().st_mode & 0o077 == 0
    output = subprocess.check_output(cmd + ["--name", "Study", "--brightness", "51"], env=env)
    assert output.startswith(b"Study:")
    assert json.loads(config.read_text())["names"]["wiz/127.0.0.1"] == "Study"
    dashboard(cmd, env)
    print("Loopback CLI, Jev, WiZ and dashboard passed")
    if os.getenv("MAC_TEST_BIN"):
        subprocess.run([os.environ["MAC_TEST_BIN"]], check=True, env={**env, "GLOWTIME_TEST": "1"})
