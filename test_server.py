import json
import unittest
from http.client import HTTPConnection
from http.server import ThreadingHTTPServer
from threading import Thread
from unittest.mock import patch

from server import Panel, snapshot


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
        self.assertEqual(json.load(response), sample.return_value)

    def test_only_dashboard_assets_are_served(self):
        for path, expected in [("/", 200), ("/app.js", 200), ("/server.py", 404)]:
            self.client.request("GET", path)
            response = self.client.getresponse()
            self.assertEqual(response.status, expected)
            response.read()

    @patch("server.Path.read_text", side_effect=FileNotFoundError)
    def test_missing_sensor(self, read):
        self.assertIsNone(snapshot()["temp"])
