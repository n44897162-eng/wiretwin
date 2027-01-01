import base64
import hashlib
import json
import os
import socket
import struct
import urllib.error
import urllib.parse
import urllib.request

import pytest

DATA = json.loads(base64.b64decode("eyJiYXNlX3VybCI6Imh0dHA6Ly8xMjcuMC4wLjE6MTgwODAiLCJodHRwIjpbXSwid3MiOlt7InNlcSI6MSwicGF0aCI6Ii93cy9yb29tcy9yb29tLTEiLCJxdWVyeSI6InRva2VuPWhtX2U2OGUyMTY3MTEzYWVhMDJiZTIxZjhiOThlNjM5YjUxXHUwMDI2dXNlcj1hbGljZSIsImMycyI6W3sib3Bjb2RlIjoxLCJwYXlsb2FkX2I2NCI6ImV5SjBlWEJsSWpvaWNHbHVaeUo5In0seyJvcGNvZGUiOjEsInBheWxvYWRfYjY0IjoiZXlKMGVYQmxJam9pY0dsdVp5SjkifSx7Im9wY29kZSI6MSwicGF5bG9hZF9iNjQiOiJleUowZVhCbElqb2ljR2x1WnlKOSJ9LHsib3Bjb2RlIjoxLCJwYXlsb2FkX2I2NCI6ImV5SjBlWEJsSWpvaWFtOXBiaUlzSW5WelpYSWlPaUpoYkdsalpTSjkifSx7Im9wY29kZSI6MSwicGF5bG9hZF9iNjQiOiJleUowWlhoMElqb2lhR1ZzYkc4Z2RIZHBiaUlzSW5SNWNHVWlPaUpqYUdGMEluMD0ifSx7Im9wY29kZSI6MSwicGF5bG9hZF9iNjQiOiJleUowZVhCbElqb2ljMjVoY0hOb2IzUWlmUT09In0seyJvcGNvZGUiOjEsInBheWxvYWRfYjY0IjoiZXlKMGVYQmxJam9pWlhod2JHOWtaU0o5In0seyJvcGNvZGUiOjEsInBheWxvYWRfYjY0IjoiZXlKMFpYaDBJam9pWVdaMFpYSXRaWGh3Ykc5a1pTSXNJblI1Y0dVaU9pSmphR0YwSW4wPSJ9XSwiZXhwZWN0ZWRfczJjIjpbeyJvcGNvZGUiOjEsInNjaGVtYSI6eyJwcm9wZXJ0aWVzIjp7Im5vbmNlIjp7ImZvcm1hdCI6InV1aWQiLCJ0eXBlIjoic3RyaW5nIn0sInJvb20iOnsidHlwZSI6InN0cmluZyJ9LCJzZXEiOnsidHlwZSI6ImludGVnZXIifSwic2VydmVyX3RpbWUiOnsiZm9ybWF0IjoiZGF0ZS10aW1lIiwidHlwZSI6InN0cmluZyJ9LCJ0eXBlIjp7InR5cGUiOiJzdHJpbmcifSwidXNlciI6eyJ0eXBlIjoic3RyaW5nIn19LCJyZXF1aXJlZCI6WyJub25jZSIsInJvb20iLCJzZXEiLCJzZXJ2ZXJfdGltZSIsInR5cGUiLCJ1c2VyIl0sInR5cGUiOiJvYmplY3QiLCJ4LWZpZWxkLXByb2JhYmlsaXR5Ijp7Im5vbmNlIjoxLCJyb29tIjoxLCJzZXEiOjEsInNlcnZlcl90aW1lIjoxLCJ0eXBlIjoxLCJ1c2VyIjoxfX19LHsib3Bjb2RlIjoxLCJzY2hlbWEiOnsicHJvcGVydGllcyI6eyJ0eXBlIjp7InR5cGUiOiJzdHJpbmcifX0sInJlcXVpcmVkIjpbInR5cGUiXSwidHlwZSI6Im9iamVjdCIsIngtZmllbGQtcHJvYmFiaWxpdHkiOnsidHlwZSI6MX19fSx7Im9wY29kZSI6MSwic2NoZW1hIjp7InByb3BlcnRpZXMiOnsidHlwZSI6eyJ0eXBlIjoic3RyaW5nIn19LCJyZXF1aXJlZCI6WyJ0eXBlIl0sInR5cGUiOiJvYmplY3QiLCJ4LWZpZWxkLXByb2JhYmlsaXR5Ijp7InR5cGUiOjF9fX0seyJvcGNvZGUiOjEsInNjaGVtYSI6eyJwcm9wZXJ0aWVzIjp7InR5cGUiOnsidHlwZSI6InN0cmluZyJ9fSwicmVxdWlyZWQiOlsidHlwZSJdLCJ0eXBlIjoib2JqZWN0IiwieC1maWVsZC1wcm9iYWJpbGl0eSI6eyJ0eXBlIjoxfX19LHsib3Bjb2RlIjoxLCJzY2hlbWEiOnsicHJvcGVydGllcyI6eyJub25jZSI6eyJmb3JtYXQiOiJ1dWlkIiwidHlwZSI6InN0cmluZyJ9LCJyb29tIjp7InR5cGUiOiJzdHJpbmcifSwic2VxIjp7InR5cGUiOiJpbnRlZ2VyIn0sInNlcnZlcl90aW1lIjp7ImZvcm1hdCI6ImRhdGUtdGltZSIsInR5cGUiOiJzdHJpbmcifSwidHlwZSI6eyJ0eXBlIjoic3RyaW5nIn0sInVzZXJzIjp7Iml0ZW1zIjp7InR5cGUiOiJzdHJpbmcifSwidHlwZSI6ImFycmF5In19LCJyZXF1aXJlZCI6WyJub25jZSIsInJvb20iLCJzZXEiLCJzZXJ2ZXJfdGltZSIsInR5cGUiLCJ1c2VycyJdLCJ0eXBlIjoib2JqZWN0IiwieC1maWVsZC1wcm9iYWJpbGl0eSI6eyJub25jZSI6MSwicm9vbSI6MSwic2VxIjoxLCJzZXJ2ZXJfdGltZSI6MSwidHlwZSI6MSwidXNlcnMiOjF9fX0seyJvcGNvZGUiOjEsInNjaGVtYSI6eyJwcm9wZXJ0aWVzIjp7ImZyb20iOnsidHlwZSI6InN0cmluZyJ9LCJub25jZSI6eyJmb3JtYXQiOiJ1dWlkIiwidHlwZSI6InN0cmluZyJ9LCJyb29tIjp7InR5cGUiOiJzdHJpbmcifSwic2VxIjp7InR5cGUiOiJpbnRlZ2VyIn0sInNlcnZlcl90aW1lIjp7ImZvcm1hdCI6ImRhdGUtdGltZSIsInR5cGUiOiJzdHJpbmcifSwidGV4dCI6eyJ0eXBlIjoic3RyaW5nIn0sInRzIjp7InR5cGUiOiJpbnRlZ2VyIn0sInR5cGUiOnsidHlwZSI6InN0cmluZyJ9fSwicmVxdWlyZWQiOlsiZnJvbSIsIm5vbmNlIiwicm9vbSIsInNlcSIsInNlcnZlcl90aW1lIiwidGV4dCIsInRzIiwidHlwZSJdLCJ0eXBlIjoib2JqZWN0IiwieC1maWVsZC1wcm9iYWJpbGl0eSI6eyJmcm9tIjoxLCJub25jZSI6MSwicm9vbSI6MSwic2VxIjoxLCJzZXJ2ZXJfdGltZSI6MSwidGV4dCI6MSwidHMiOjEsInR5cGUiOjF9fX0seyJvcGNvZGUiOjIsImZvcm1hdCI6Ind0czEifSx7Im9wY29kZSI6MSwic2NoZW1hIjp7InByb3BlcnRpZXMiOnsiY29kZSI6eyJ0eXBlIjoic3RyaW5nIn0sIm1lc3NhZ2UiOnsidHlwZSI6InN0cmluZyJ9LCJub25jZSI6eyJmb3JtYXQiOiJ1dWlkIiwidHlwZSI6InN0cmluZyJ9LCJzZXJ2ZXJfdGltZSI6eyJmb3JtYXQiOiJkYXRlLXRpbWUiLCJ0eXBlIjoic3RyaW5nIn0sInR5cGUiOnsidHlwZSI6InN0cmluZyJ9fSwicmVxdWlyZWQiOlsiY29kZSIsIm1lc3NhZ2UiLCJub25jZSIsInNlcnZlcl90aW1lIiwidHlwZSJdLCJ0eXBlIjoib2JqZWN0IiwieC1maWVsZC1wcm9iYWJpbGl0eSI6eyJjb2RlIjoxLCJtZXNzYWdlIjoxLCJub25jZSI6MSwic2VydmVyX3RpbWUiOjEsInR5cGUiOjF9fX0seyJvcGNvZGUiOjEsInNjaGVtYSI6eyJwcm9wZXJ0aWVzIjp7ImZyb20iOnsidHlwZSI6InN0cmluZyJ9LCJub25jZSI6eyJmb3JtYXQiOiJ1dWlkIiwidHlwZSI6InN0cmluZyJ9LCJyb29tIjp7InR5cGUiOiJzdHJpbmcifSwic2VxIjp7InR5cGUiOiJpbnRlZ2VyIn0sInNlcnZlcl90aW1lIjp7ImZvcm1hdCI6ImRhdGUtdGltZSIsInR5cGUiOiJzdHJpbmcifSwidGV4dCI6eyJ0eXBlIjoic3RyaW5nIn0sInRzIjp7InR5cGUiOiJpbnRlZ2VyIn0sInR5cGUiOnsidHlwZSI6InN0cmluZyJ9fSwicmVxdWlyZWQiOlsiZnJvbSIsIm5vbmNlIiwicm9vbSIsInNlcSIsInNlcnZlcl90aW1lIiwidGV4dCIsInRzIiwidHlwZSJdLCJ0eXBlIjoib2JqZWN0IiwieC1maWVsZC1wcm9iYWJpbGl0eSI6eyJmcm9tIjoxLCJub25jZSI6MSwicm9vbSI6MSwic2VxIjoxLCJzZXJ2ZXJfdGltZSI6MSwidGV4dCI6MSwidHMiOjEsInR5cGUiOjF9fX1dLCJleHBlY3RlZF9jbG9zZV9jb2RlIjoxMDAwfV19").decode("utf-8"))
BASE_URL = os.environ.get("WIRETWIN_BASE_URL", DATA["base_url"]).rstrip("/")
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))


def validate_schema(value, schema, path="$"):
    if not isinstance(schema, dict) or not schema:
        return
    if "oneOf" in schema:
        errs = []
        for branch in schema["oneOf"]:
            try:
                validate_schema(value, branch, path)
                return
            except AssertionError as exc:
                errs.append(str(exc))
        raise AssertionError(f"{path}: value does not match oneOf: {'; '.join(errs)}")
    if "enum" in schema and value not in schema["enum"]:
        raise AssertionError(f"{path}: {value!r} not in enum {schema['enum']!r}")
    t = schema.get("type")
    if t == "null":
        assert value is None, f"{path}: expected null, got {type(value).__name__}"
        return
    if t == "boolean":
        assert isinstance(value, bool), f"{path}: expected boolean, got {type(value).__name__}"
    elif t == "integer":
        assert isinstance(value, int) and not isinstance(value, bool), f"{path}: expected integer, got {type(value).__name__}"
    elif t == "number":
        assert isinstance(value, (int, float)) and not isinstance(value, bool), f"{path}: expected number, got {type(value).__name__}"
    elif t == "string":
        assert isinstance(value, str), f"{path}: expected string, got {type(value).__name__}"
    elif t == "array":
        assert isinstance(value, list), f"{path}: expected array, got {type(value).__name__}"
        items = schema.get("items")
        if isinstance(items, dict):
            for idx, item in enumerate(value):
                validate_schema(item, items, f"{path}[{idx}]")
    elif t == "object":
        assert isinstance(value, dict), f"{path}: expected object, got {type(value).__name__}"
        for req in schema.get("required", []):
            assert req in value, f"{path}: missing required field {req!r}"
        for key, sub in schema.get("properties", {}).items():
            if key in value:
                validate_schema(value[key], sub, f"{path}.{key}")


def _norm_key(key):
    return key.lower().replace("_", "").replace("-", "")


def _is_id_key(key):
    nk = _norm_key(key)
    if nk == "id":
        return True
    if nk.endswith("id"):
        return nk not in ("requestid", "traceid", "spanid", "correlationid", "sessionid")
    return False


def _scalar(value):
    if isinstance(value, bool):
        return None
    if isinstance(value, (str, int, float)):
        return str(value)
    return None


def _extract_sse_content(obj):
    parts = []
    if isinstance(obj.get("choices"), list):
        for ch in obj["choices"]:
            if not isinstance(ch, dict):
                continue
            for holder_key in ("delta", "message"):
                holder = ch.get(holder_key)
                if isinstance(holder, dict):
                    for key in ("content", "text", "reasoning_content", "reasoning", "thinking", "partial_json"):
                        if isinstance(holder.get(key), str):
                            parts.append(holder[key])
    holder = obj.get("delta")
    if isinstance(holder, dict):
        for key in ("content", "text", "reasoning_content", "reasoning", "thinking", "partial_json"):
            if isinstance(holder.get(key), str):
                parts.append(holder[key])
    for key in ("content", "text", "response", "token", "completion"):
        if isinstance(obj.get(key), str):
            parts.append(obj[key])
    msg = obj.get("message")
    if isinstance(msg, dict):
        content = msg.get("content")
        if isinstance(content, str):
            parts.append(content)
        elif isinstance(content, list):
            for block in content:
                if isinstance(block, dict) and isinstance(block.get("text"), str):
                    parts.append(block["text"])
    block = obj.get("content_block")
    if isinstance(block, dict) and isinstance(block.get("text"), str):
        parts.append(block["text"])
    return "".join(parts)


def sse_logical(text):
    lines = text.replace("\r\n", "\n").replace("\r", "\n").split("\n")
    data_lines = []
    parts = []
    done = False

    def dispatch():
        nonlocal done
        if not data_lines:
            return
        data = "\n".join(data_lines)
        data_lines.clear()
        stripped = data.strip()
        if not stripped:
            return
        if stripped == "[DONE]":
            done = True
            return
        try:
            obj = json.loads(stripped)
        except Exception:
            parts.append(data + "\n")
            return
        if isinstance(obj, dict):
            parts.append(_extract_sse_content(obj))

    for line in lines:
        if line == "":
            dispatch()
            continue
        if line.startswith("data:"):
            value = line[5:]
            if value.startswith(" "):
                value = value[1:]
            data_lines.append(value)
    dispatch()
    return "".join(parts), done


class Flow:
    def __init__(self):
        self.subst = {}

    def apply_text(self, value):
        if not value or not self.subst:
            return value
        for key in sorted(self.subst, key=len, reverse=True):
            if len(key) >= 2:
                value = value.replace(key, self.subst[key])
        return value

    def apply_path(self, path):
        parts = path.split("/")
        for idx, seg in enumerate(parts):
            if seg in self.subst:
                parts[idx] = self.subst[seg]
            else:
                parts[idx] = self.apply_text(seg)
        return "/".join(parts)

    def apply_query(self, query):
        if not query:
            return query
        pairs = urllib.parse.parse_qsl(query, keep_blank_values=True)
        return urllib.parse.urlencode([(k, self.subst.get(v, self.apply_text(v))) for k, v in pairs])

    def apply_obj(self, value):
        if isinstance(value, dict):
            return {k: self.apply_obj(v) for k, v in value.items()}
        if isinstance(value, list):
            return [self.apply_obj(v) for v in value]
        if isinstance(value, str):
            if value in self.subst:
                return self.subst[value]
            return self.apply_text(value)
        if isinstance(value, (int, float)) and not isinstance(value, bool):
            live = self.subst.get(str(value))
            if live is not None:
                try:
                    return int(live)
                except ValueError:
                    try:
                        return float(live)
                    except ValueError:
                        return live
        return value

    def apply_body(self, body_b64, content_type):
        if not body_b64:
            return None
        raw = base64.b64decode(body_b64)
        ct = (content_type or "").lower()
        stripped = raw.strip()
        if "json" in ct or stripped[:1] in (b"{", b"["):
            try:
                obj = json.loads(raw.decode("utf-8"))
                return json.dumps(self.apply_obj(obj), ensure_ascii=False, separators=(",", ":")).encode("utf-8")
            except Exception:
                pass
        return self.apply_text(raw.decode("utf-8", errors="replace")).encode("utf-8")

    def learn(self, expected, live):
        if not isinstance(expected, dict) or not isinstance(live.get("json"), dict):
            return
        if live["status"] < 200 or live["status"] >= 300:
            return
        if not any(_is_id_key(k) for k in expected):
            return
        self._learn_walk(expected, live["json"])

    def _learn_walk(self, rec, live):
        if isinstance(rec, dict) and isinstance(live, dict):
            for key, rv in rec.items():
                if key not in live:
                    continue
                lv = live[key]
                if _is_id_key(key):
                    rs, ls = _scalar(rv), _scalar(lv)
                    if rs and ls and rs != ls:
                        self.subst[rs] = ls
                else:
                    self._learn_walk(rv, lv)
        elif isinstance(rec, list) and isinstance(live, list) and len(rec) == len(live):
            for a, b in zip(rec, live):
                self._learn_walk(a, b)

    def run_http(self, step):
        headers = {k: self.apply_text(", ".join(vv)) for k, vv in step.get("headers", {}).items()}
        body = self.apply_body(step.get("body_b64", ""), step.get("content_type", ""))
        url = BASE_URL + self.apply_path(step["path"])
        query = self.apply_query(step.get("query", ""))
        if query:
            url += "?" + query
        req = urllib.request.Request(url, data=body, headers=headers, method=step["method"])
        status = 0
        resp_headers = {}
        raw = b""
        try:
            with OPENER.open(req, timeout=15) as resp:
                status = resp.status
                resp_headers = {k.lower(): v for k, v in resp.headers.items()}
                chunks = []
                while True:
                    chunk = resp.read(4096)
                    if not chunk:
                        break
                    chunks.append(chunk)
                raw = b"".join(chunks)
        except urllib.error.HTTPError as exc:
            status = exc.code
            resp_headers = {k.lower(): v for k, v in exc.headers.items()}
            raw = exc.read()
        except Exception as exc:
            return {"seq": step["seq"], "error": f"{type(exc).__name__}: {exc}", "status": 0, "json": None, "text": "", "done": False, "headers": {}}
        result = {"seq": step["seq"], "status": status, "headers": resp_headers, "json": None, "text": "", "done": False}
        if step["kind"] == "sse":
            content, done = sse_logical(raw.decode("utf-8", errors="replace"))
            result["text"] = content
            result["done"] = done
        else:
            try:
                result["json"] = json.loads(raw.decode("utf-8"))
            except Exception:
                result["text"] = raw.decode("utf-8", errors="replace")
        self.learn(step.get("expected_json"), result)
        return result


class WSReader:
    def __init__(self, sock):
        self.sock = sock
        self.buf = bytearray()

    def read_exact(self, n):
        while len(self.buf) < n:
            chunk = self.sock.recv(4096)
            if not chunk:
                raise EOFError("connection closed")
            self.buf.extend(chunk)
        out = bytes(self.buf[:n])
        del self.buf[:n]
        return out


def ws_connect(parsed, timeout=5):
    host = parsed.hostname or "127.0.0.1"
    port = parsed.port or (443 if parsed.scheme in ("https", "wss") else 80)
    path = parsed.path or "/"
    if parsed.query:
        path += "?" + parsed.query
    sock = socket.create_connection((host, port), timeout=timeout)
    key = base64.b64encode(os.urandom(16)).decode()
    request = (
        f"GET {path} HTTP/1.1\r\nHost: {host}:{port}\r\nUpgrade: websocket\r\nConnection: Upgrade\r\n"
        f"Sec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n\r\n"
    )
    sock.sendall(request.encode())
    raw = bytearray()
    while b"\r\n\r\n" not in raw:
        chunk = sock.recv(4096)
        if not chunk:
            raise RuntimeError("websocket upgrade connection closed")
        raw.extend(chunk)
        if len(raw) > 65536:
            raise RuntimeError("websocket upgrade response too large")
    head, rest = bytes(raw).split(b"\r\n\r\n", 1)
    status_line = head.split(b"\r\n", 1)[0].decode("latin1").strip()
    if "101" not in status_line:
        raise RuntimeError(f"websocket upgrade failed: {status_line}")
    reader = WSReader(sock)
    reader.buf.extend(rest)
    return sock, reader


def ws_send(sock, opcode, payload):
    mask = os.urandom(4)
    n = len(payload)
    header = bytes([0x80 | (opcode & 0x0F)])
    if n <= 125:
        header += bytes([0x80 | n])
    elif n <= 65535:
        header += bytes([0x80 | 126]) + struct.pack("!H", n)
    else:
        header += bytes([0x80 | 127]) + struct.pack("!Q", n)
    masked = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
    sock.sendall(header + mask + masked)


def ws_recv(sock, reader):
    while True:
        hdr = reader.read_exact(2)
        opcode = hdr[0] & 0x0F
        n = hdr[1] & 0x7F
        if n == 126:
            n = struct.unpack("!H", reader.read_exact(2))[0]
        elif n == 127:
            n = struct.unpack("!Q", reader.read_exact(8))[0]
        mask = reader.read_exact(4) if (hdr[1] & 0x80) else None
        payload = reader.read_exact(n) if n else b""
        if mask:
            payload = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
        if opcode == 9:
            ws_send(sock, 10, payload)
            continue
        if opcode == 10:
            continue
        return opcode, payload


def run_ws(step, flow):
    try:
        parsed = urllib.parse.urlparse(BASE_URL)
        scheme = "wss" if parsed.scheme == "https" else "ws"
        path = flow.apply_path(step["path"])
        query = flow.apply_query(step.get("query", ""))
        ws_url = urllib.parse.urlparse(f"{scheme}://{parsed.netloc}{path}" + (("?" + query) if query else ""))
        sock, reader = ws_connect(ws_url)
        sock.settimeout(3.0)
        for msg in step["c2s"]:
            payload = base64.b64decode(msg["payload_b64"])
            if msg["opcode"] == 1:
                payload = flow.apply_text(payload.decode("utf-8", errors="replace")).encode("utf-8")
            ws_send(sock, msg["opcode"], payload)
        messages = []
        close_code = None
        expected = len(step["expected_s2c"])
        try:
            while len(messages) < expected:
                opcode, payload = ws_recv(sock, reader)
                if opcode == 8:
                    close_code = struct.unpack("!H", payload[:2])[0] if len(payload) >= 2 else 1005
                    break
                if opcode in (1, 2):
                    entry = {"opcode": opcode, "size": len(payload), "sha256": hashlib.sha256(payload).hexdigest(), "json": None}
                    if opcode == 2:
                        entry["payload_b64"] = base64.b64encode(payload).decode()
                    if opcode == 1:
                        text = payload.decode("utf-8", errors="replace")
                        entry["text"] = text
                        try:
                            entry["json"] = json.loads(text)
                        except Exception:
                            entry["json"] = None
                    messages.append(entry)
        except (socket.timeout, EOFError):
            pass
        if close_code is None:
            # A server may already have sent its close frame and be closing TCP
            # right after the last expected data frame. Read it before sending
            # our own close so the buffered frame is not lost to a TCP reset.
            sock.settimeout(0.5)
            try:
                opcode, payload = ws_recv(sock, reader)
                if opcode == 8:
                    close_code = struct.unpack("!H", payload[:2])[0] if len(payload) >= 2 else 1005
            except (socket.timeout, EOFError):
                pass
        if close_code is None:
            try:
                sock.settimeout(3.0)
                ws_send(sock, 8, struct.pack("!H", 1000))
                while True:
                    opcode, payload = ws_recv(sock, reader)
                    if opcode == 8:
                        close_code = struct.unpack("!H", payload[:2])[0] if len(payload) >= 2 else 1005
                        break
            except Exception:
                if close_code is None:
                    close_code = 1006
        try:
            sock.close()
        except Exception:
            pass
        return {"seq": step["seq"], "messages": messages, "close_code": close_code}
    except Exception as exc:
        return {"seq": step["seq"], "error": f"{type(exc).__name__}: {exc}", "messages": [], "close_code": 0}


@pytest.fixture(scope="module")
def flow_results():
    flow = Flow()
    results = {}
    for step in DATA["http"]:
        results[step["seq"]] = flow.run_http(step)
    for step in DATA["ws"]:
        results[step["seq"]] = run_ws(step, flow)
    return results


def test_01_ws_ws_rooms_room_1(flow_results):
    step = DATA["ws"][0]
    r = flow_results[step["seq"]]
    assert "error" not in r, r.get("error")
    assert r["close_code"] == step["expected_close_code"], f"expected close code {step['expected_close_code']}, got {r['close_code']}"
    assert len(r["messages"]) == len(step["expected_s2c"]), f"expected {len(step['expected_s2c'])} server frames, got {len(r['messages'])}"
    for idx, (msg, exp) in enumerate(zip(r["messages"], step["expected_s2c"])):
        assert msg["opcode"] == exp["opcode"], f"frame {idx}: expected opcode {exp['opcode']}, got {msg['opcode']}"
        if exp["opcode"] == 1:
            if exp.get("schema") is not None:
                assert msg["json"] is not None, f"frame {idx}: server text frame is not JSON"
                validate_schema(msg["json"], exp["schema"], f"$.ws[{idx}]")
            else:
                assert msg.get("text", "") == exp.get("text", ""), f"frame {idx}: server text frame mismatch"
        elif exp.get("format") == "wts1":
            raw = base64.b64decode(msg.get("payload_b64", ""))
            assert len(raw) >= 8 and raw[:4] == b"WTS1", f"frame {idx}: expected WTS1 binary envelope"
            declared = struct.unpack("!I", raw[4:8])[0]
            assert len(raw) == 8 + declared, f"frame {idx}: truncated WTS1 payload ({len(raw)} bytes, declared {declared})"
        else:
            assert msg["size"] == exp["size"], f"frame {idx}: binary size {msg['size']} != {exp['size']}"
            assert msg["sha256"] == exp["sha256"], f"frame {idx}: binary payload hash mismatch"



if __name__ == "__main__":
    raise SystemExit(pytest.main([__file__, "-v"]))
