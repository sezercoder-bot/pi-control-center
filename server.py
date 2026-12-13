"""Loopback system dashboard for Raspberry Pi OS and Linux."""
import json
import platform
import shutil
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

import psutil

ROOT = Path(__file__).resolve().parent


def snapshot():
    try:
        celsius = int(Path("/sys/class/thermal/thermal_zone0/temp").read_text()) / 1000
    except (OSError, ValueError):
        celsius = None
    disk = shutil.disk_usage("/")
    return {
        "machine": platform.machine(),
        "uptime": int((time.time() - psutil.boot_time()) / 60),
        "cpu": psutil.cpu_percent(interval=0.2),
        "ram": psutil.virtual_memory().percent,
        "disk": round(disk.used * 100 / disk.total, 1),
        "temp": celsius,
    }


class Panel(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/stats":
            data = json.dumps(snapshot()).encode()
            kind = "application/json"
        elif self.path in ("/", "/app.js"):
            page = self.path == "/"
            data = (ROOT / ("index.html" if page else "app.js")).read_bytes()
            kind = "text/html" if page else "text/javascript"
        else:
            self.send_error(404)
            return
        self.send_response(200)
        self.send_header("Content-Type", kind + "; charset=utf-8")
        self.send_header("Content-Length", str(len(data)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(data)


if __name__ == "__main__":
    with ThreadingHTTPServer(("127.0.0.1", 8765), Panel) as server:
        print("http://127.0.0.1:8765", flush=True)
        server.serve_forever()
