#!/usr/bin/env python3
"""txt-report — the NON-Go reference format plugin (openspec:
add-plugin-platform). A complete provider:results.format plugin in pure
Python stdlib: it converts directories of trivial ".txt" test reports
(one result per line: `pass|fail|skip <name>`) into the native
allure-results layout.

This file IS the language-independence proof: the wire contract is
stdin/stdout JSON-RPC, nothing more (docs/reference/plugin-protocol.md
is generated from the Go source and any language can speak it). It is
also the compat gate's non-Go participant: it answers BOTH the 1.0.0
law (exact echo, no apiRange awareness) and the 1.1.0 law (apiRange
negotiation, format.* methods).

Wire loop: one JSON message per line on stdin; responses and the
progress/log notifications on stdout; diagnostics on stderr.
"""

import hashlib
import json
import os
import sys

PLUGIN_ID = "example.txt-report"
PLUGIN_API_MAX = "1.1.0"

CAPABILITIES = ["provider:results.format"]
FORMAT_ID = "txt-report"


def emit(frame):
    sys.stdout.write(json.dumps(frame) + "\n")
    sys.stdout.flush()


def respond(req_id, result):
    emit({"jsonrpc": "2.0", "id": req_id, "result": result})


def rpc_error(req_id, message):
    emit({"jsonrpc": "2.0", "id": req_id, "error": {"code": -32001, "message": message}})


def progress(req_id, done, total):
    pct = done * 100 // total if total else 0
    emit({"jsonrpc": "2.0", "method": "progress",
          "params": {"id": req_id, "message": f"{done}/{total}", "percent": pct}})


def negotiate(host_api):
    """The version law: answer the highest implemented version clamped
    to the host's proposal (a 1.0.0 host gets the 1.0.0 exact echo)."""
    if host_api and host_api >= "1.1.0":
        return PLUGIN_API_MAX
    return "1.0.0"


def detect(params):
    path = params.get("path", "")
    try:
        ok = False
        if os.path.isdir(path):
            for name in sorted(os.listdir(path)):
                if name.endswith(".txt"):
                    ok = looks_like_report(os.path.join(path, name))
                    if ok:
                        break
        elif os.path.isfile(path):
            ok = looks_like_report(path)
    except OSError as exc:
        # Reader tolerance: unreadable paths are a NO, never an error
        # (detection must not abort the pipeline on a bad path).
        return {"detected": False, "confidence": 0, "detail": str(exc)}
    if ok:
        return {"detected": True, "confidence": 0.8}
    return {"detected": False, "confidence": 0}


def looks_like_report(path):
    try:
        with open(path, errors="replace") as fh:
            for line in fh:
                head = line.split(" ", 1)[0].strip()
                return head in ("pass", "fail", "skip")  # first line decides
    except OSError:
        return False
    return False


def convert(params, req_id):
    """Convert with a local failure boundary: I/O problems raise a
    RuntimeError naming the failure (the dispatch layer turns any
    remaining exception into the JSON-RPC error response)."""
    try:
        scratch = params["scratchDir"]
        path = params["path"]
        files = [path] if os.path.isfile(path) else sorted(
            os.path.join(path, n) for n in os.listdir(path) if n.endswith(".txt")
        )
        results = 0
        checksums = {}
        total = len(files)
        for i, src in enumerate(files):
            progress(req_id, i, total)
            rel = os.path.basename(src)
            with open(src, errors="replace") as fh:
                for j, line in enumerate(fh):
                    line = line.strip()
                    if not line:
                        continue
                    verb, _, name = line.partition(" ")
                    status = {"pass": "passed", "fail": "failed", "skip": "skipped"}.get(verb, "unknown")
                    uuid = hashlib.sha256(f"txt:{rel}:{j}".encode()).hexdigest()
                    doc = {
                        "uuid": uuid,
                        "historyId": hashlib.sha256(f"history:{name}".encode()).hexdigest(),
                        "name": name or f"line {j}",
                        "fullName": f"{rel}:{name}",
                        "status": status,
                        "stage": "finished",
                        "labels": [{"name": "suite", "value": rel}],
                    }
                    fname = f"{uuid}-result.json"
                    data = (json.dumps(doc) + "\n").encode()
                    with open(os.path.join(scratch, fname), "wb") as out:
                        out.write(data)
                    checksums[fname] = hashlib.sha256(data).hexdigest()
                    results += 1
        progress(req_id, total, total)
        return {"results": results, "files": len(checksums), "checksums": checksums}
    except OSError as exc:
        raise RuntimeError(f"txt-report convert failed: {exc}") from exc


def main():
    for line in sys.stdin:
        line = line.strip()
        if not line:
            continue
        try:
            req = json.loads(line)
        except json.JSONDecodeError:
            print("txt-report: unreadable line", file=sys.stderr)
            continue
        method = req.get("method", "")
        req_id = req.get("id")
        if req_id is None:  # notification
            # shutdown: exit 0 promptly. cancel: ignored (converts here
            # are short; a long-running plugin should thread it).
            if method == "shutdown":
                return
            continue
        params = req.get("params") or {}
        if method == "initialize":
            respond(req_id, {
                "plugin": {"id": PLUGIN_ID, "name": "txt-report example", "version": "1.0.0"},
                "api": negotiate(params.get("api", "")),
                "capabilities": CAPABILITIES,
            })
        elif method == "health.check":
            respond(req_id, {"status": "ok"})
        elif method == "format.describe":
            respond(req_id, {"formats": [{
                "id": FORMAT_ID, "name": "Plain-text report", "priority": 5,
                "hints": ["*.txt lines: pass|fail|skip <name>"],
            }]})
        elif method == "format.detect":
            respond(req_id, detect(params))
        elif method == "format.convert":
            try:
                respond(req_id, convert(params, req_id))
            except Exception as exc:  # noqa: BLE001 - plugin-level failure
                rpc_error(req_id, f"convert failed: {exc}")
        else:
            rpc_error(req_id, f"method not found: {method}")


if __name__ == "__main__":
    main()
