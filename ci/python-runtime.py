from __future__ import annotations

import argparse
import importlib
import inspect
import json
import os
import platform
import sys
import sysconfig
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path


def load_entry(entry: dict):
    module = importlib.import_module(entry["module"])
    names = [entry["variable"]] if entry.get("variable") else ["app", "application", "handler"]
    name = next((name for name in names if hasattr(module, name)), None)
    if name is None:
        raise ValueError(f"{entry['source']}: missing entry object ({', '.join(names)})")
    target = getattr(module, name)
    if name == "handler" and entry["route"] is not None:
        if not inspect.isclass(target) or not issubclass(target, BaseHTTPRequestHandler):
            raise TypeError(f"{entry['source']}: handler must subclass BaseHTTPRequestHandler")
        protocol = "http"
    else:
        if inspect.isclass(target) or not callable(target):
            raise TypeError(f"{entry['source']}:{name}: expected an ASGI/WSGI callable")
        async_callable = inspect.iscoroutinefunction(target) or inspect.iscoroutinefunction(target.__call__)
        protocol = "asgi" if async_callable else "wsgi"
        args = ({}, None, None) if async_callable else ({}, None)
        try:
            inspect.signature(target).bind(*args)
        except (TypeError, ValueError) as error:
            raise TypeError(f"{entry['source']}:{name}: invalid {protocol.upper()} signature") from error
    if entry.get("protocol") and entry["protocol"] != protocol:
        raise TypeError(f"{entry['source']}: protocol changed after build")
    if protocol == "asgi":
        import uvicorn

        if uvicorn.__version__ != "0.39.0":
            raise RuntimeError("expected packaged uvicorn 0.39.0")
    elif protocol == "wsgi":
        import gunicorn

        if gunicorn.__version__ != "23.0.0":
            raise RuntimeError("expected packaged gunicorn 23.0.0")
    return target, name, protocol


def serve(target, protocol: str, port: int):
    if protocol == "asgi":
        import uvicorn

        uvicorn.run(target, host="0.0.0.0", port=port, access_log=False)
    elif protocol == "wsgi":
        from gunicorn.app.base import BaseApplication

        class Application(BaseApplication):
            def load_config(self):
                for key, value in {
                    "bind": f"0.0.0.0:{port}",
                    "workers": 1,
                    "worker_class": "gthread",
                    "threads": 4,
                    "errorlog": "-",
                    "accesslog": None,
                    "timeout": 30,
                }.items():
                    self.cfg.set(key, value)

            def load(self):
                return target

        Application().run()
    else:
        class Server(ThreadingHTTPServer):
            def get_request(self):
                connection, address = super().get_request()
                connection.settimeout(30)
                return connection, address

        with Server(("0.0.0.0", port), target) as server:
            server.serve_forever()


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("action", choices=("validate", "serve"))
    parser.add_argument("--entry", required=True)
    parser.add_argument("--manifest", default="runtime.json")
    parser.add_argument("--result")
    args = parser.parse_args()
    base = Path(__file__).resolve().parent
    os.chdir(base)
    manifest = json.loads((base / args.manifest).read_text(encoding="utf-8"))
    expected = manifest["runtime"]
    actual = f"python{sys.version_info.major}.{sys.version_info.minor}"
    print(json.dumps({
        "event": "runtime_environment", "entry": args.entry,
        "expected_runtime": expected, "python": platform.python_version(),
        "python_executable": sys.executable, "machine": platform.machine(),
        "libc": platform.libc_ver(), "python_abi": sysconfig.get_config_var("SOABI"),
    }), flush=True)
    if actual != expected:
        raise RuntimeError(f"expected {expected}, got {actual}; do not silently change Python ABI")
    sys.path[:0] = [str(base), str(base / "vendor")]
    entry = next((entry for entry in manifest["entries"] if entry["id"] == args.entry), None)
    if entry is None:
        raise ValueError(f"unknown entry: {args.entry}")
    target, variable, protocol = load_entry(entry)
    if args.action == "validate":
        result = {"id": entry["id"], "variable": variable, "protocol": protocol}
        if not args.result:
            raise ValueError("validate requires --result")
        Path(args.result).write_text(json.dumps(result, sort_keys=True), encoding="utf-8")
        print(json.dumps({"event": "entry_validated", **result}), flush=True)
    else:
        port = int(os.environ["PORT"])
        if not 1 <= port <= 65535:
            raise ValueError("PORT must be between 1 and 65535")
        print(json.dumps({"event": "entry_start", "entry": entry["id"], "protocol": protocol}), flush=True)
        serve(target, protocol, port)


if __name__ == "__main__":
    main()
