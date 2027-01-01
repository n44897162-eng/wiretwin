package exporter

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/n44897162-eng/wiretwin/internal/codec"
	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/model"
)

type pyHTTP struct {
	Seq            int                 `json:"seq"`
	Method         string              `json:"method"`
	Path           string              `json:"path"`
	Query          string              `json:"query"`
	Headers        map[string][]string `json:"headers"`
	BodyB64        string              `json:"body_b64"`
	ContentType    string              `json:"content_type"`
	ExpectedStatus int                 `json:"expected_status"`
	Kind           string              `json:"kind"`
	Schema         any                 `json:"schema,omitempty"`
	ExpectedJSON   any                 `json:"expected_json,omitempty"`
	ExpectedText   string              `json:"expected_text,omitempty"`
	ExpectedDone   bool                `json:"expected_done,omitempty"`
}

type pyWSMsg struct {
	Opcode     int    `json:"opcode"`
	PayloadB64 string `json:"payload_b64"`
}

type pyWSExpected struct {
	Opcode int    `json:"opcode"`
	Schema any    `json:"schema,omitempty"`
	Text   string `json:"text,omitempty"`
	Size   int    `json:"size,omitempty"`
	Sha256 string `json:"sha256,omitempty"`
	Format string `json:"format,omitempty"`
}

type pyWS struct {
	Seq              int            `json:"seq"`
	Path             string         `json:"path"`
	Query            string         `json:"query"`
	C2S              []pyWSMsg      `json:"c2s"`
	ExpectedS2C      []pyWSExpected `json:"expected_s2c"`
	ExpectedClose    int            `json:"expected_close_code"`
}

type pyData struct {
	BaseURL string   `json:"base_url"`
	HTTP    []pyHTTP `json:"http"`
	WS      []pyWS   `json:"ws"`
}

func filterPyHeaders(h model.Headers) map[string][]string {
	out := map[string][]string{}
	skip := map[string]bool{
		"host": true, "content-length": true, "accept-encoding": true, "content-encoding": true, "connection": true,
		"proxy-connection": true, "keep-alive": true, "te": true, "trailer": true, "transfer-encoding": true, "upgrade": true,
	}
	for k, vv := range h {
		lk := strings.ToLower(k)
		if skip[lk] || strings.HasPrefix(lk, "x-forwarded-") || strings.HasPrefix(lk, "sec-websocket") {
			continue
		}
		out[k] = append([]string(nil), vv...)
	}
	return out
}

func loadFramesWithPayloads(ctx *ExportContext, ex *model.Exchange) []model.Frame {
	frames, err := ctx.Store.GetFrames(ex.ID)
	if err != nil {
		return nil
	}
	for i := range frames {
		if frames[i].DataHash != "" {
			if b, err := ctx.Store.GetBlob(frames[i].DataHash); err == nil {
				frames[i].Text = string(b)
			}
		}
	}
	return frames
}

func wsOpcode(f model.Frame) int {
	if v, ok := f.Meta["opcode"].(float64); ok {
		return int(v)
	}
	switch f.Kind {
	case model.FrameText:
		return 1
	case model.FrameBinary:
		return 2
	case model.FrameClose:
		return 8
	case model.FramePing:
		return 9
	case model.FramePong:
		return 10
	case model.FrameContinuation:
		return 0
	}
	return 1
}

func wsCloseCode(f model.Frame) int {
	if v, ok := f.Meta["close_code"].(float64); ok && int(v) > 0 {
		return int(v)
	}
	b := []byte(f.Text)
	if len(b) >= 2 {
		return int(b[0])<<8 | int(b[1])
	}
	return 1000
}

func GeneratePytest(ctx *ExportContext) (map[string]string, error) {
	data := pyData{BaseURL: "http://127.0.0.1:18080", HTTP: []pyHTTP{}, WS: []pyWS{}}
	// Build per-endpoint response schemas and exchange->endpoint mapping.
	schemasByEndpoint := map[string]map[int]map[string]any{}
	esByEx := map[int64]*EndpointSamples{}
	for _, es := range ctx.Endpoints {
		schemasByEndpoint[es.Info.Key] = ctx.ResponseSchemas(es)
		for _, ex := range es.Exchanges {
			esByEx[ex.ID] = es
		}
	}
	allEx := make([]*model.Exchange, 0, len(ctx.ExByID))
	for _, ex := range ctx.ExByID {
		allEx = append(allEx, ex)
	}
	sort.Slice(allEx, func(i, j int) bool { return allEx[i].Seq < allEx[j].Seq })

	for _, ex := range allEx {
		es := esByEx[ex.ID]
		if es == nil {
			continue
		}
		if ex.Protocol == model.ProtoWS {
			step := pyWS{Seq: ex.Seq, Path: ex.Path, Query: ex.Query, ExpectedClose: 1000}
			frames := loadFramesWithPayloads(ctx, ex)
			var curType int
			var curBuf []byte
			inMsg := false
			for _, f := range frames {
				op := wsOpcode(f)
				payload := []byte(f.Text)
				if f.Direction == model.DirC2S {
					if op == 1 || op == 2 {
						if inMsg {
							step.C2S = append(step.C2S, pyWSMsg{Opcode: curType, PayloadB64: base64.StdEncoding.EncodeToString(curBuf)})
						}
						curType, curBuf, inMsg = op, append([]byte(nil), payload...), true
					} else if op == 0 && inMsg {
						curBuf = append(curBuf, payload...)
					}
					fin := true
					if v, ok := f.Meta["fin"].(bool); ok {
						fin = v
					}
					if inMsg && fin {
						step.C2S = append(step.C2S, pyWSMsg{Opcode: curType, PayloadB64: base64.StdEncoding.EncodeToString(curBuf)})
						inMsg = false
						curBuf = nil
					}
				} else {
					switch op {
					case 1:
						exp := pyWSExpected{Opcode: 1}
						if v, ok := decodeJSONValue(payload); ok {
							exp.Schema = InferSchema([]any{v}, nil)
						} else {
							exp.Text = string(payload)
						}
						step.ExpectedS2C = append(step.ExpectedS2C, exp)
					case 2:
						if len(payload) >= 8 && string(payload[:4]) == "WTS1" {
							step.ExpectedS2C = append(step.ExpectedS2C, pyWSExpected{Opcode: 2, Format: "wts1"})
						} else {
							sum := sha256.Sum256(payload)
							step.ExpectedS2C = append(step.ExpectedS2C, pyWSExpected{Opcode: 2, Size: len(payload), Sha256: hex.EncodeToString(sum[:])})
						}
					case 8:
						step.ExpectedClose = wsCloseCode(f)
					}
				}
			}
			if inMsg {
				step.C2S = append(step.C2S, pyWSMsg{Opcode: curType, PayloadB64: base64.StdEncoding.EncodeToString(curBuf)})
			}
			data.WS = append(data.WS, step)
			continue
		}

		step := pyHTTP{
			Seq: ex.Seq, Method: ex.Method, Path: ex.Path, Query: ex.Query,
			Headers: filterPyHeaders(ex.RequestHeaders), ContentType: ex.RequestContentType,
			ExpectedStatus: ex.Status, Kind: "empty",
		}
		if b := es.ReqBodies[ex.ID]; len(b) > 0 {
			step.BodyB64 = base64.StdEncoding.EncodeToString(b)
		}
		respBody := es.RespBodies[ex.ID]
		if ex.Protocol == model.ProtoSSE {
			if len(respBody) == 0 {
				if frames, err := ctx.Store.GetFrames(ex.ID); err == nil {
					var parts [][]byte
					for _, f := range frames {
						if f.DataHash != "" {
							if b, err := ctx.Store.GetBlob(f.DataHash); err == nil {
								parts = append(parts, b)
							}
						}
					}
					respBody = []byte(strings.Join(func() []string {
						out := make([]string, len(parts))
						for i := range parts {
							out[i] = string(parts[i])
						}
						return out
					}(), ""))
				}
			}
			text, done, _ := diff.SSELogical(respBody)
			step.Kind = "sse"
			step.ExpectedText = text
			step.ExpectedDone = done
		} else if len(respBody) > 0 {
			if v, ok := decodeJSONValue(respBody); ok {
				step.Kind = "json"
				step.ExpectedJSON = v
				step.Schema = schemasByEndpoint[es.Info.Key][ex.Status]
			} else if codec.IsTextual(ex.ResponseContentType) {
				step.Kind = "text"
				step.Schema = schemasByEndpoint[es.Info.Key][ex.Status]
			} else {
				step.Kind = "binary"
				step.Schema = schemasByEndpoint[es.Info.Key][ex.Status]
			}
		}
		data.HTTP = append(data.HTTP, step)
	}

	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	dataB64 := base64.StdEncoding.EncodeToString(raw)

	var tests strings.Builder
	for i, step := range data.HTTP {
		name := fmt.Sprintf("test_%02d_%s_%s", i+1, strings.ToLower(step.Method), sanitizeOpID(step.Path))
		if len(name) > 80 {
			name = name[:80]
		}
		fmt.Fprintf(&tests, "def %s(flow_results):\n", name)
		fmt.Fprintf(&tests, "    step = DATA[\"http\"][%d]\n", i)
		tests.WriteString("    r = flow_results[step[\"seq\"]]\n")
		tests.WriteString("    assert \"error\" not in r, r.get(\"error\")\n")
		tests.WriteString("    assert r[\"status\"] == step[\"expected_status\"], f\"expected HTTP {step['expected_status']}, got {r['status']}\"\n")
		tests.WriteString("    if step[\"kind\"] == \"sse\":\n")
		tests.WriteString("        assert r[\"text\"] == step[\"expected_text\"], \"recombined SSE logical text differs\"\n")
		tests.WriteString("        assert r[\"done\"] == step[\"expected_done\"], \"SSE [DONE] terminator mismatch\"\n")
		tests.WriteString("    elif step[\"kind\"] == \"json\":\n")
		tests.WriteString("        assert r[\"json\"] is not None, \"response body is not valid JSON\"\n")
		tests.WriteString("        validate_schema(r[\"json\"], step[\"schema\"])\n")
		tests.WriteString("    elif step[\"kind\"] == \"text\":\n")
		tests.WriteString("        validate_schema(r[\"text\"], step[\"schema\"])\n\n")
	}
	for i, step := range data.WS {
		name := fmt.Sprintf("test_%02d_ws_%s", len(data.HTTP)+i+1, sanitizeOpID(step.Path))
		if len(name) > 80 {
			name = name[:80]
		}
		fmt.Fprintf(&tests, "def %s(flow_results):\n", name)
		fmt.Fprintf(&tests, "    step = DATA[\"ws\"][%d]\n", i)
		tests.WriteString("    r = flow_results[step[\"seq\"]]\n")
		tests.WriteString("    assert \"error\" not in r, r.get(\"error\")\n")
		tests.WriteString("    assert r[\"close_code\"] == step[\"expected_close_code\"], f\"expected close code {step['expected_close_code']}, got {r['close_code']}\"\n")
		tests.WriteString("    assert len(r[\"messages\"]) == len(step[\"expected_s2c\"]), f\"expected {len(step['expected_s2c'])} server frames, got {len(r['messages'])}\"\n")
		tests.WriteString("    for idx, (msg, exp) in enumerate(zip(r[\"messages\"], step[\"expected_s2c\"])):\n")
		tests.WriteString("        assert msg[\"opcode\"] == exp[\"opcode\"], f\"frame {idx}: expected opcode {exp['opcode']}, got {msg['opcode']}\"\n")
		tests.WriteString("        if exp[\"opcode\"] == 1:\n")
		tests.WriteString("            if exp.get(\"schema\") is not None:\n")
		tests.WriteString("                assert msg[\"json\"] is not None, f\"frame {idx}: server text frame is not JSON\"\n")
		tests.WriteString("                validate_schema(msg[\"json\"], exp[\"schema\"], f\"$.ws[{idx}]\")\n")
		tests.WriteString("            else:\n")
		tests.WriteString("                assert msg.get(\"text\", \"\") == exp.get(\"text\", \"\"), f\"frame {idx}: server text frame mismatch\"\n")
		tests.WriteString("        elif exp.get(\"format\") == \"wts1\":\n")
		tests.WriteString("            raw = base64.b64decode(msg.get(\"payload_b64\", \"\"))\n")
		tests.WriteString("            assert len(raw) >= 8 and raw[:4] == b\"WTS1\", f\"frame {idx}: expected WTS1 binary envelope\"\n")
		tests.WriteString("            declared = struct.unpack(\"!I\", raw[4:8])[0]\n")
		tests.WriteString("            assert len(raw) == 8 + declared, f\"frame {idx}: truncated WTS1 payload ({len(raw)} bytes, declared {declared})\"\n")
		tests.WriteString("        else:\n")
		tests.WriteString("            assert msg[\"size\"] == exp[\"size\"], f\"frame {idx}: binary size {msg['size']} != {exp['size']}\"\n")
		tests.WriteString("            assert msg[\"sha256\"] == exp[\"sha256\"], f\"frame {idx}: binary payload hash mismatch\"\n\n")
	}
	if len(data.HTTP) == 0 && len(data.WS) == 0 {
		tests.WriteString("def test_empty_session(flow_results):\n    assert flow_results == {}\n")
	}

	code := strings.Replace(pyTemplate, "__DATA_B64__", dataB64, 1)
	code = strings.Replace(code, "__TESTS__", tests.String(), 1)
	return map[string]string{"test_wiretwin_contract.py": code}, nil
}

const pyTemplate = `import base64
import hashlib
import json
import os
import socket
import struct
import urllib.error
import urllib.parse
import urllib.request

import pytest

DATA = json.loads(base64.b64decode("__DATA_B64__").decode("utf-8"))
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


__TESTS__

if __name__ == "__main__":
    raise SystemExit(pytest.main([__file__, "-v"]))
`
