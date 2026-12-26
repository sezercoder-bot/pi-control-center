import json
import unittest
from collections import namedtuple
from http.client import HTTPConnection
from http.server import ThreadingHTTPServer
from threading import Thread
from unittest.mock import patch

from server import Panel, snapshot

DiskUsage = namedtuple("DiskUsage", "total used free")
VirtualMemory = namedtuple("VirtualMemory", "percent")


class PanelTests(unittest.TestCase):
    def setUp(self):
        server = ThreadingHTTPServer(("127.0.0.1", 0), Panel)
        thread = Thread(target=server.serve_forever, args=(0.02,), daemon=True)
        thread.start()
        self.addCleanup(server.server_close)
        self.addCleanup(thread.join)
        self.addCleanup(server.shutdown)
        self.client = HTTPConnection(*server.server_address, timeout=3)
        self.addCleanup(self.client.close)

    @patch("server.snapshot", return_value={"cpu": 42, "temp": None})
    def test_stats(self, sample):
        self.client.request("GET", "/stats")
        response = self.client.getresponse()
        self.assertEqual(response.status, 200)
        self.assertEqual(response.getheader("Cache-Control"), "no-store")
        self.assertEqual(response.getheader("Content-Type"), "application/json; charset=utf-8")
        self.assertEqual(json.load(response), sample.return_value)

    def test_only_dashboard_assets_are_served(self):
        expected_types = {
            "/": "text/html; charset=utf-8",
            "/app.js": "text/javascript; charset=utf-8",
        }
        for path, expected in [
            ("/", 200),
            ("/app.js", 200),
            ("/server.py", 404),
            ("/index.html", 404),
            ("/unknown", 404),
        ]:
            self.client.request("GET", path)
            response = self.client.getresponse()
            self.assertEqual(response.status, expected)
            if expected == 200:
                self.assertEqual(response.getheader("Cache-Control"), "no-store")
                self.assertEqual(response.getheader("Content-Type"), expected_types[path])
            response.read()

    def test_post_method_is_rejected(self):
        self.client.request("POST", "/stats")
        response = self.client.getresponse()
        self.assertEqual(response.status, 501)
        response.read()

    @patch("server.Path.read_text", side_effect=FileNotFoundError)
    def test_missing_sensor(self, _read):
        self.assertIsNone(snapshot()["temp"])

    @patch("server.Path.read_text", side_effect=PermissionError)
    def test_unreadable_sensor(self, _read):
        self.assertIsNone(snapshot()["temp"])

    @patch("server.Path.read_text", return_value="not-an-int\n")
    def test_malformed_sensor(self, _read):
        self.assertIsNone(snapshot()["temp"])

    @patch("server.Path.read_text", return_value="51250\n")
    @patch("server.shutil.disk_usage", return_value=DiskUsage(total=1000, used=250, free=750))
    @patch("server.psutil.virtual_memory", return_value=VirtualMemory(percent=64.5))
    @patch("server.psutil.cpu_percent", return_value=12.3)
    @patch("server.psutil.boot_time", return_value=1000.0)
    @patch("server.time.time", return_value=4600.0)
    @patch("server.platform.machine", return_value="aarch64")
    def test_snapshot_fields_and_temp_conversion(self, *_mocks):
        self.assertEqual(
            snapshot(),
            {
                "machine": "aarch64",
                "uptime": 60,
                "cpu": 12.3,
                "ram": 64.5,
                "disk": 25.0,
                "temp": 51.25,
            },
        )
