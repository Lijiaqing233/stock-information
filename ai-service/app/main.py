from http.server import BaseHTTPRequestHandler, HTTPServer
import json
from datetime import datetime, timezone


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/health":
            self.write_json({"status": "ok", "service": "ai-service"})
            return
        self.write_json({"error": "not found"}, status=404)

    def do_POST(self):
        if self.path == "/analyze-stock":
            body = self.read_json()
            symbol = str(body.get("symbol", "")).upper()
            self.write_json(
                {
                    "symbol": symbol,
                    "summary": f"Mock Python AI service analysis for {symbol}. Replace this with an LLM workflow when provider keys are configured.",
                    "risks": [
                        "This is a local placeholder response.",
                        "Do not treat generated text as investment advice.",
                    ],
                    "timestamp": datetime.now(timezone.utc).isoformat(),
                }
            )
            return
        self.write_json({"error": "not found"}, status=404)

    def read_json(self):
        length = int(self.headers.get("Content-Length", "0"))
        if length == 0:
            return {}
        return json.loads(self.rfile.read(length).decode("utf-8"))

    def write_json(self, payload, status=200):
        data = json.dumps(payload).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)


def main():
    server = HTTPServer(("localhost", 8000), Handler)
    print("ai-service listening on http://localhost:8000")
    server.serve_forever()


if __name__ == "__main__":
    main()

