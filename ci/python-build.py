from __future__ import annotations

import argparse
import ast
import hashlib
import http.client
import json
import os
import platform
import re
import shutil
import signal
import socket
import subprocess
import sys
import sysconfig
import tempfile
import time
import zipfile
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
DEMOS = ("python-fastapi", "python-flask", "python-django", "python-functions")
SERVERS = ("uvicorn==0.39.0", "gunicorn==23.0.0")
FC_PYTHON = "/opt/python3.12/bin/python3"
IGNORED = {".git", ".github", ".qoder", ".vscode", ".venv", "venv", "vendor", "__pycache__", ".DS_Store", "build", "dist", "esa.jsonc", "requirements.txt", ".python-version"}
SENSITIVE_NAMES = {".netrc", ".pypirc", ".npmrc", ".aws", ".ssh", ".aliyun", "credentials", "credentials.json", "id_rsa", "id_ed25519"}


def reject_duplicates(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate configuration key: {key}")
        result[key] = value
    return result


def read_config(path: Path) -> dict:
    content = path.read_text(encoding="utf-8")
    try:
        config = json.loads(content, object_pairs_hook=reject_duplicates)
    except json.JSONDecodeError:
        import json5

        config = json5.loads(content, allow_duplicate_keys=False)
    if not isinstance(config, dict):
        raise ValueError("esa.jsonc must contain an object")
    unknown = set(config) - {"framework", "regionFunction", "installCommand", "buildCommand"}
    if unknown:
        raise ValueError(f"unsupported MVP configuration fields: {sorted(unknown)}")
    if "framework" not in config or config["framework"] not in ("fastapi", "flask", "django", None):
        raise ValueError("configure framework as fastapi, flask, django or null explicitly")
    region = config.get("regionFunction")
    if not isinstance(region, dict):
        raise ValueError("regionFunction must contain an object")
    unknown = set(region) - {"runtime", "root", "entry", "entrypoint"}
    if unknown:
        raise ValueError(f"unsupported MVP regionFunction fields: {sorted(unknown)}")
    if region.get("runtime") != "python3.12":
        raise ValueError("this MVP requires explicit regionFunction.runtime=python3.12")
    for key in ("installCommand", "buildCommand"):
        if key in config and not isinstance(config[key], str):
            raise ValueError(f"{key} must be a string; an empty string skips the user step")
    for key in ("root", "entry", "entrypoint"):
        if key in region and (not isinstance(region[key], str) or not region[key]):
            raise ValueError(f"regionFunction.{key} must be a nonempty string")
    return config


def check_source(source: Path):
    tree = ast.parse(source.read_text(encoding="utf-8"), filename=str(source))

    def visit(node):
        if isinstance(node, (ast.FunctionDef, ast.AsyncFunctionDef, ast.ClassDef)):
            return
        if isinstance(node, ast.If) and ast.unparse(node.test) == "__name__ == '__main__'":
            return
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute) and node.func.attr in {"run", "serve", "serve_forever", "listen"}:
            raise ValueError(f"{source}: top-level server startup must be guarded by __main__")
        for child in ast.iter_child_nodes(node):
            visit(child)

    visit(tree)


def module_source(root: Path, module: str) -> Path:
    path = root.joinpath(*module.split("."))
    for candidate in (path.with_suffix(".py"), path / "__init__.py"):
        if candidate.is_file():
            return candidate
    raise ValueError(f"entry module does not exist under root: {module}")


def discover(demo_dir: Path, config: dict):
    region = config["regionFunction"]
    root_value = Path(region.get("root", "."))
    root = (demo_dir / root_value).resolve()
    if root_value.is_absolute() or not root.is_relative_to(demo_dir) or not root.is_dir():
        raise ValueError("regionFunction.root must be an existing directory within the example")
    framework = config["framework"]
    if framework is not None:
        if region.get("entrypoint"):
            if region.get("entry"):
                print("warning: entrypoint takes precedence over entry", flush=True)
            value = region["entrypoint"]
            if not re.fullmatch(r"[A-Za-z_]\w*(?:\.[A-Za-z_]\w*)*:[A-Za-z_]\w*", value, flags=re.ASCII):
                raise ValueError("entrypoint must be module.path:variable")
            module, variable = value.split(":")
            source = module_source(root, module)
        else:
            entry_value = region.get("entry")
            if not entry_value:
                raise ValueError("this MVP requires an explicit entrypoint or entry for framework examples")
            source = (root / entry_value).resolve()
            if not source.is_relative_to(root) or source.suffix != ".py" or not source.is_file():
                raise ValueError("entry must be an existing Python file within root")
            module = source.relative_to(root).with_suffix("").as_posix().replace("/", ".")
            variable = None
        entries = [{"id": "framework", "source": source.relative_to(root).as_posix(), "module": module, "variable": variable, "route": None}]
        if (root / "api").is_dir():
            print("info: framework mode does not register api/ files as independent functions", flush=True)
    else:
        for key in ("entry", "entrypoint"):
            if key in region:
                print(f"warning: functions mode ignores regionFunction.{key}", flush=True)
        api = root / "api"
        if not api.is_dir():
            raise ValueError("functions mode requires root/api")
        entries = []
        routes = {}
        for source in sorted(api.rglob("*.py")):
            relative = source.relative_to(root)
            if any(part.startswith("_") for part in relative.parts):
                print(f"skip route (shared module): {relative.as_posix()}", flush=True)
                continue
            parts = list(relative.with_suffix("").parts)
            if any(not re.fullmatch(r"[A-Za-z0-9_-]+", part) for part in parts):
                raise ValueError(f"invalid functions filename: {relative.as_posix()}")
            if parts[-1] == "index":
                parts.pop()
            route = "/" + "/".join(parts)
            if route in routes:
                raise ValueError(f"route conflict {route}: {routes[route]}, {relative.as_posix()}")
            routes[route] = relative.as_posix()
            entries.append({"id": relative.as_posix(), "source": relative.as_posix(), "module": relative.with_suffix("").as_posix().replace("/", "."), "variable": None, "route": route})
        if not entries:
            raise ValueError("functions mode has no valid Python entries")
    for entry in entries:
        check_source(root / entry["source"])
    return root, entries


def source_files(root: Path):
    for directory, directories, files in os.walk(root, followlinks=False):
        parent = Path(directory)
        for name in [*directories, *files]:
            if name in SENSITIVE_NAMES or Path(name).suffix in {".pem", ".key", ".p12", ".pfx"}:
                raise ValueError(f"credential material must not enter the artifact: {(parent / name).relative_to(root)}")
            if (parent / name).is_symlink():
                raise ValueError(f"symlinks are not supported in this MVP: {(parent / name).relative_to(root)}")
        directories[:] = sorted(name for name in directories if name not in IGNORED and not name.startswith(".env"))
        for name in sorted(files):
            if name in IGNORED or name.startswith(".env") or Path(name).suffix in {".pyc", ".md"}:
                continue
            yield parent / name


def write_json(path: Path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def runtime_command(directory: Path, action: str, entry: dict, result: Path | None = None):
    command = [sys.executable, "-I", "-S", "-B", str(directory / "esa_runtime.py"), action, "--entry", entry["id"]]
    if result:
        command += ["--result", str(result)]
    return command


def runtime_env():
    env = {"PATH": os.environ.get("PATH", "/usr/bin:/bin"), "LANG": "C.UTF-8", "PORT": "3000"}
    if "LD_LIBRARY_PATH" in os.environ:
        env["LD_LIBRARY_PATH"] = os.environ["LD_LIBRARY_PATH"]
    return env


def stop_process(process):
    try:
        os.killpg(process.pid, signal.SIGTERM)
    except ProcessLookupError:
        pass
    try:
        process.wait(timeout=5)
    except subprocess.TimeoutExpired:
        os.killpg(process.pid, signal.SIGKILL)
        process.wait(timeout=5)


def validate_entry(directory: Path, entry: dict, result: Path):
    process = subprocess.Popen(
        runtime_command(directory, "validate", entry, result),
        cwd=directory, env=runtime_env(), start_new_session=True,
    )
    try:
        returncode = process.wait(timeout=30)
        if returncode:
            raise subprocess.CalledProcessError(returncode, process.args)
    finally:
        stop_process(process)


def request_json(path: str, method: str = "GET", payload=None, raw_body=None, expected_status: int = 200):
    connection = http.client.HTTPConnection("127.0.0.1", 3000, timeout=5)
    try:
        body = raw_body if raw_body is not None else json.dumps(payload) if payload is not None else None
        connection.request(method, path, body=body, headers={"Content-Type": "application/json", "X-Demo-Header": "mvp"})
        response = connection.getresponse()
        content = response.read()
        if response.status != expected_status or response.getheader("Cache-Control") != "no-store":
            raise RuntimeError(f"{method} {path}: status/header mismatch ({response.status})")
        return json.loads(content)
    finally:
        connection.close()


def validate_method(path: str, expected_status: int):
    connection = http.client.HTTPConnection("127.0.0.1", 3000, timeout=5)
    try:
        connection.request("PUT", path)
        response = connection.getresponse()
        response.read()
        if response.status != expected_status:
            raise RuntimeError(f"PUT {path}: expected {expected_status}, got {response.status}")
    finally:
        connection.close()


def validate_stream(path: str):
    connection = http.client.HTTPConnection("127.0.0.1", 3000, timeout=5)
    started = time.monotonic()
    first = None
    events = 0
    try:
        connection.request("GET", path)
        response = connection.getresponse()
        if response.status != 200 or not (response.getheader("Content-Type") or "").startswith("text/event-stream"):
            raise RuntimeError(f"{path}: expected SSE response")
        while line := response.readline():
            if time.monotonic() - started > 5:
                raise RuntimeError("stream exceeded validation deadline")
            if line.startswith(b"data:"):
                first = first or time.monotonic() - started
                events += 1
        elapsed = time.monotonic() - started
        if events != 3 or first is None or elapsed - first < 0.1:
            raise RuntimeError("expected three incremental events; stream may have been buffered")
        return {"events": events, "first_chunk_seconds": first, "completion_seconds": elapsed}
    finally:
        connection.close()


def validate_http(directory: Path, demo: str, entry: dict, build_id: str):
    process = subprocess.Popen(runtime_command(directory, "serve", entry), cwd=directory, env=runtime_env(), start_new_session=True)

    def timeout(signum, frame):
        raise TimeoutError(f"{entry['id']}: HTTP validation exceeded 60 seconds")

    previous_handler = signal.signal(signal.SIGALRM, timeout)
    signal.alarm(60)
    try:
        deadline = time.monotonic() + 30
        while True:
            if process.poll() is not None:
                raise RuntimeError(f"{entry['id']}: server exited before readiness")
            try:
                with socket.create_connection(("127.0.0.1", 3000), timeout=0.2):
                    break
            except OSError:
                if time.monotonic() >= deadline:
                    raise RuntimeError(f"{entry['id']}: server startup timed out")
                time.sleep(0.1)
        query = "x=1&x=2&empty=&encoded=%2F"
        hello_path = entry["route"] or "/hello"
        hello = request_json(hello_path + "?" + query)
        if hello.get("demo") != demo or hello.get("build_id") != build_id or not hello.get("instance_id"):
            raise RuntimeError(f"{entry['id']}: build identity mismatch")
        if entry["route"]:
            request = hello.get("request", {})
            if hello.get("entry") != entry["id"] or request.get("path") != hello_path or request.get("query") != query:
                raise RuntimeError(f"{entry['id']}: entry/path/query delivery mismatch")
        else:
            if request_json("/healthz").get("status") != "ok":
                raise RuntimeError("business /healthz response mismatch")
        echo_path = entry["route"] or "/echo"
        encoded_path = echo_path.replace("/api", "/%61pi", 1) if entry["route"] else "/%65cho"
        echo = request_json(encoded_path + "?" + query, "POST", {"ping": "pong"})
        if echo.get("received") != {"ping": "pong"}:
            raise RuntimeError(f"{entry['id']}: request body mismatch")
        request = echo.get("request", {})
        if request.get("method") != "POST" or request.get("path") != echo_path or request.get("query") != query:
            raise RuntimeError(f"{entry['id']}: request method/path/query mismatch")
        if request.get("raw_uri") != encoded_path + "?" + query or request.get("headers", {}).get("x-demo-header") != "mvp":
            raise RuntimeError(f"{entry['id']}: raw URI/header delivery mismatch")
        request_json(echo_path, "POST", raw_body="{", expected_status=400)
        validate_method(echo_path, 501 if entry["protocol"] == "http" else 405)
        record = {"entry": entry["id"], "instance_id": hello["instance_id"], "http": "passed", "invalid_json": "passed", "unsupported_method": "passed"}
        if (entry["protocol"] == "asgi" and entry["route"]) or demo in {"python-fastapi", "python-flask"}:
            stream_path = entry["route"] + "?stream=1" if entry["route"] else "/stream"
            record["stream"] = validate_stream(stream_path)
        return record
    finally:
        signal.alarm(0)
        signal.signal(signal.SIGALRM, previous_handler)
        stop_process(process)


def build(demo: str):
    if platform.system() != "Linux" or sys.version_info[:2] != (3, 12):
        raise RuntimeError("build requires Flow Linux and Python 3.12; local packages must not replace cloud artifacts")
    identity = {key: os.environ[key] for key in ("CI_COMMIT_SHA", "PIPELINE_ID", "BUILD_NUMBER")}
    if not re.fullmatch(r"[0-9a-f]{40,64}", identity["CI_COMMIT_SHA"]) or any(not identity[key].isdigit() for key in ("PIPELINE_ID", "BUILD_NUMBER")):
        raise ValueError("invalid Flow build identity")
    commit = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=REPO, text=True).strip()
    if commit != identity["CI_COMMIT_SHA"]:
        raise RuntimeError("checked-out commit does not match CI_COMMIT_SHA")
    build_id = "-".join(identity.values())
    demo_dir = REPO / "examples" / demo
    config = read_config(demo_dir / "esa.jsonc")
    root, entries = discover(demo_dir, config)
    for name in ("uv.lock", "pyproject.toml", "Pipfile.lock"):
        if (root / name).exists() and "installCommand" not in config:
            raise ValueError(f"{name}: default installation is not implemented by this MVP; set installCommand explicitly")
    dist = REPO / "dist"
    if dist.exists() and any(dist.iterdir()):
        raise RuntimeError("dist is not empty; refusing to overwrite or upload historical artifacts")
    build_root = REPO / "build" / demo / build_id
    build_root.mkdir(parents=True, exist_ok=False)
    code = build_root / "code"
    code.mkdir()
    files = list(source_files(root))
    reserved = {"esa_runtime.py", "runtime.json", "build_id.txt"}
    for source in files:
        relative = source.relative_to(root)
        if relative.as_posix() in reserved:
            raise ValueError(f"source collides with generated runtime file: {relative}")
    vendor = code / "vendor"
    install_command = config.get("installCommand")
    env = {**os.environ, "ESA_VENDOR_DIR": str(vendor)}
    if install_command is not None and install_command:
        print("running custom installCommand (cwd: example)", flush=True)
        subprocess.run(["bash", "-e", "-o", "pipefail", "-c", install_command], cwd=demo_dir, env=env, check=True)
    install = [sys.executable, "-m", "pip", "install", "--upgrade", "--no-cache-dir", "--disable-pip-version-check", "--target", str(vendor)]
    if install_command is None and (root / "requirements.txt").is_file():
        install += ["-r", str(root / "requirements.txt")]
    install += list(SERVERS)
    subprocess.run(install, cwd=root, check=True)
    if config.get("buildCommand"):
        print("running custom buildCommand (cwd: example)", flush=True)
        subprocess.run(["bash", "-e", "-o", "pipefail", "-c", config["buildCommand"]], cwd=demo_dir, env=env, check=True)
    final_root, final_entries = discover(demo_dir, config)
    if final_root != root or final_entries != entries:
        raise RuntimeError("user build changed the entry list; rebuild with a stable explicit entry configuration")
    for source in source_files(root):
        relative = source.relative_to(root)
        if relative.as_posix() in reserved:
            raise ValueError(f"user build produced a reserved runtime file: {relative}")
        destination = code / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, destination)
    shutil.copyfile(REPO / "ci" / "python-runtime.py", code / "esa_runtime.py")
    (code / "build_id.txt").write_text(build_id, encoding="utf-8")
    manifest = {"version": 1, "runtime": "python3.12", "framework": config["framework"], "entries": entries}
    write_json(code / "runtime.json", manifest)
    for entry in entries:
        result = build_root / (hashlib.sha256(entry["id"].encode()).hexdigest() + ".json")
        validate_entry(code, entry, result)
        entry.update(json.loads(result.read_text(encoding="utf-8")))
    write_json(code / "runtime.json", manifest)
    package = build_root / "code.zip"
    with zipfile.ZipFile(package, "x", compression=zipfile.ZIP_DEFLATED) as archive:
        for source in sorted(code.rglob("*")):
            if source.is_file() and "__pycache__" not in source.parts and source.suffix != ".pyc":
                info = zipfile.ZipInfo(source.relative_to(code).as_posix())
                info.compress_type = zipfile.ZIP_DEFLATED
                info.external_attr = 0o100644 << 16
                archive.writestr(info, source.read_bytes())
    validation = []
    with tempfile.TemporaryDirectory(prefix="python-mvp-unpack-") as temporary:
        run_dir = Path(temporary) / "run"
        with zipfile.ZipFile(package) as archive:
            archive.extractall(run_dir)
        for entry in entries:
            result = Path(temporary) / "validated.json"
            validate_entry(run_dir, entry, result)
            if json.loads(result.read_text()) != {key: entry[key] for key in ("id", "variable", "protocol")}:
                raise RuntimeError("unpacked entry changed after packaging")
            validation.append(validate_http(run_dir, demo, entry, build_id))
    if config["framework"] is None and len({item["instance_id"] for item in validation}) != len(entries):
        raise RuntimeError("independent Functions unexpectedly share an initialization identity")
    digest = hashlib.sha256(package.read_bytes()).hexdigest()
    deployment = {
        "version": 1,
        "demo": demo,
        "build_id": build_id,
        "source": identity,
        "build_environment": {"platform": platform.platform(), "machine": platform.machine(), "libc": platform.libc_ver(), "python": platform.python_version(), "python_abi": sysconfig.get_config_var("SOABI")},
        "artifact": {"file": "code.zip", "bytes": package.stat().st_size, "sha256": digest},
        "fc_candidate": {
            "runtime": "custom.debian12",
            "architecture": "x86_64",
            "target_environment_verified": False,
            "working_directory": "/code",
            "python_executable": FC_PYTHON,
            "required_public_layer": {"name": "Python312", "version": 1, "availability_verified": False},
            "customRuntimeConfig": {"port": 3000},
            "environmentVariables": {"PORT": "3000"},
            "requires": "Verify regional Python312 public layer availability, Python 3.12 executable, CPU, ABI and system libraries before deployment; Debian 12 default python3 is Python 3.11",
        },
        "entries": [{**entry, "command": [FC_PYTHON, "-I", "-S", "-B", "/code/esa_runtime.py", "serve", "--entry", entry["id"]]} for entry in entries],
        "flow_unpack_validation": validation,
        "oss_readback_verified": False,
        "fc_verified": False,
    }
    dist.mkdir(exist_ok=True)
    shutil.copyfile(package, dist / "code.zip")
    write_json(dist / "deployment.json", deployment)
    (dist / "build-info.txt").write_text("\n".join([f"demo={demo}", f"commit_sha={identity['CI_COMMIT_SHA']}", f"pipeline_id={identity['PIPELINE_ID']}", f"build_number={identity['BUILD_NUMBER']}", f"build_id={build_id}", "zip=code.zip", f"sha256={digest}", f"entries={len(entries)}", "fc_verified=false"]) + "\n", encoding="utf-8")
    print(json.dumps({"event": "cloud_build_validated", "demo": demo, "entries": len(entries), "sha256": digest}), flush=True)


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("demo", choices=DEMOS)
    parser.add_argument("--inspect", action="store_true", help="read-only configuration and static entry inspection; no install/build")
    args = parser.parse_args()
    if args.inspect:
        demo_dir = REPO / "examples" / args.demo
        config = read_config(demo_dir / "esa.jsonc")
        root, entries = discover(demo_dir, config)
        list(source_files(root))
        print(json.dumps({"demo": args.demo, "root": str(root), "config": config, "entries": entries}, ensure_ascii=False, indent=2))
    else:
        build(args.demo)


if __name__ == "__main__":
    main()
