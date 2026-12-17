from __future__ import annotations

import argparse
import fnmatch
import hashlib
import http.client
import json
import os
import platform
import re
import shlex
import shutil
import signal
import socket
import struct
import subprocess
import sys
import tempfile
import time
import zipfile
from pathlib import Path

REPO = Path(__file__).resolve().parent.parent
DEMOS = ("go-framework", "go-functions", "go-gin", "go-echo")
IGNORED = {".git", ".github", ".qoder", ".vscode", "build", "dist", ".DS_Store"}
SENSITIVE = {".netrc", ".pypirc", ".npmrc", ".aws", ".ssh", ".aliyun", "credentials", "credentials.json", "id_rsa", "id_ed25519"}
RESERVED = {"app", "build_id.txt", "runtime.json", "esa_mvp_wrapper"}


def event(name, **values):
    print(json.dumps({"event": name, **values}, ensure_ascii=False), flush=True)


def reject_duplicates(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError(f"duplicate configuration key: {key}")
        result[key] = value
    return result


def config_at(example):
    content = (example / "esa.jsonc").read_text(encoding="utf-8")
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
    if "framework" not in config or config["framework"] not in ("go", None):
        raise ValueError("configure framework explicitly as go or null")
    region = config.get("regionFunction")
    if not isinstance(region, dict) or region.get("runtime") != "go":
        raise ValueError("this MVP requires regionFunction.runtime=go")
    unknown = set(region) - {"runtime", "root", "entry", "entrypoint", "outputBinary", "startTimeout", "includeFiles", "excludeFiles"}
    if unknown:
        raise ValueError(f"unsupported MVP regionFunction fields: {sorted(unknown)}")
    if "entrypoint" in region:
        event("warning", message="regionFunction.entrypoint is ignored; use regionFunction.entry instead")
    for key in ("installCommand", "buildCommand"):
        if key in config and not isinstance(config[key], str):
            raise ValueError(f"{key} must be a string")
    for key in ("root", "entry", "outputBinary"):
        if key in region and (not isinstance(region[key], str) or not region[key]):
            raise ValueError(f"regionFunction.{key} must be a nonempty string")
    if "startTimeout" in region:
        value = region["startTimeout"]
        if isinstance(value, bool) or not isinstance(value, int) or not 1 <= value <= 120:
            raise ValueError("MVP startTimeout must be an integer from 1 to 120 seconds")
    for key in ("includeFiles", "excludeFiles"):
        value = region.get(key, [])
        values = [value] if isinstance(value, str) else value
        if not isinstance(values, list) or any(not isinstance(item, str) or not item or item.startswith("/") or ".." in Path(item).parts or any(char in item for char in "{}[]") for item in values):
            raise ValueError(f"{key}: MVP supports relative literal, * and ** patterns, not brace/character expansion")
    root = inside(example, region.get("root", "."))
    if not root.is_dir() or not (root / "go.mod").is_file():
        raise ValueError("regionFunction.root must contain go.mod")
    return config, root


def inside(root, value):
    path = Path(value)
    resolved = (root / path).resolve()
    if path.is_absolute() or not resolved.is_relative_to(root.resolve()):
        raise ValueError(f"path must remain inside the application root: {value}")
    return resolved


def matches(path, value):
    patterns = [value] if isinstance(value, str) else value
    return any(fnmatch.fnmatchcase(path, pattern) or (pattern.startswith("**/") and fnmatch.fnmatchcase(path, pattern[3:])) for pattern in patterns)


def excluded(relative, region):
    return matches(relative, region.get("excludeFiles", [])) and not matches(relative, region.get("includeFiles", []))


def sources(root):
    for directory, directories, files in os.walk(root, followlinks=False):
        parent = Path(directory)
        for name in [*directories, *files]:
            path = parent / name
            if name in SENSITIVE or name.startswith(".env") or path.suffix in {".pem", ".key", ".p12", ".pfx"}:
                raise ValueError(f"credential material is forbidden: {path.relative_to(root)}")
            if path.is_symlink():
                raise ValueError(f"symlinks are unsupported by this MVP: {path.relative_to(root)}")
        directories[:] = sorted(name for name in directories if name not in IGNORED)
        for name in sorted(files):
            if name not in IGNORED:
                yield parent / name


def discover(root, config):
    region = config["regionFunction"]
    if config["framework"] == "go":
        if (root / "api").is_dir():
            event("framework_owns_routes", message="api files are not independent functions")
        value = region.get("entry")
        if value:
            source = inside(root, value)
            if not source.exists():
                raise ValueError(f"entry does not exist: {value}")
            package = source.parent if source.is_file() else source
        elif "buildCommand" in config:
            package = root
        else:
            choices = [root / value for value in ("main.go", "cmd/api/main.go", "cmd/server/main.go") if (root / value).is_file()]
            if not choices:
                raise ValueError("no Go framework entry; configure entry or buildCommand")
            if len(choices) > 1:
                event("warning", message="multiple framework entry candidates; first convention wins", candidates=[str(path.relative_to(root)) for path in choices])
            package = choices[0].parent
        return [{"id": "framework", "source": package.relative_to(root).as_posix(), "route": None, "package_dir": package.relative_to(root).as_posix()}]
    for key in ("entry", "outputBinary", "startTimeout"):
        if key in region:
            event("warning", message=f"functions mode ignores regionFunction.{key}")
    api = root / "api"
    if not api.is_dir():
        raise ValueError("functions mode requires root/api")
    entries, routes, conflicts = [], {}, []
    for source in sorted(api.rglob("*.go")):
        relative = source.relative_to(root)
        if any(part.startswith("_") for part in relative.parts) or source.name.endswith("_test.go") or excluded(relative.as_posix(), region):
            event("skip_entry", source=relative.as_posix(), reason="shared/test/excluded file")
            continue
        parts = list(relative.with_suffix("").parts)
        if any(not re.fullmatch(r"[A-Za-z0-9_-]+", part) for part in parts):
            raise ValueError(f"invalid functions filename: {relative}")
        if parts[-1] == "index":
            parts.pop()
        route = "/" + "/".join(parts)
        if route in routes:
            conflicts.append({"route": route, "files": [routes[route], relative.as_posix()]})
        routes[route] = relative.as_posix()
        entries.append({"id": relative.as_posix(), "source": relative.as_posix(), "route": route, "package_dir": relative.parent.as_posix()})
    if conflicts:
        raise ValueError(f"route conflicts: {json.dumps(conflicts)}")
    if not entries:
        raise ValueError("no Go functions entries")
    if len(entries) > 32:
        raise ValueError("MVP supports at most 32 entries")
    return entries


def run(command, cwd, env, capture=False):
    event("command", argv=command, cwd=str(cwd))
    if capture:
        return subprocess.check_output(command, cwd=cwd, env=env, text=True)
    subprocess.run(command, cwd=cwd, env=env, check=True)


def write_json(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def go_environment(cloud):
    version = subprocess.check_output(["go", "version"], text=True).strip()
    if cloud and not re.search(r"\bgo1\.22\.12\b", version):
        raise ValueError(f"MVP cloud toolchain requires Go 1.22.12, got {version}")
    host_os = subprocess.check_output(["go", "env", "GOHOSTOS"], text=True).strip()
    host_arch = subprocess.check_output(["go", "env", "GOHOSTARCH"], text=True).strip()
    arch = os.environ.get("GOARCH", "amd64") if cloud else host_arch
    if arch not in ("amd64", "arm64"):
        raise ValueError("MVP target architecture must be amd64 or arm64")
    if cloud and (host_os != "linux" or host_arch != arch):
        raise ValueError("cloud unpack validation requires a native Linux runner matching the FC target architecture")
    return {**os.environ, "GOOS": "linux" if cloud else host_os, "GOARCH": arch, "CGO_ENABLED": "0", "GOTOOLCHAIN": "local"}, version, host_os, host_arch


def check_module(root, cloud):
    content = (root / "go.mod").read_text()
    version = re.search(r"(?m)^go\s+(\d+\.\d+(?:\.\d+)?)\s*$", content)
    toolchain = re.search(r"(?m)^toolchain\s+(\S+)\s*$", content)
    if cloud:
        if version and tuple(int(item) for item in version[1].split(".")) > (1, 22, 12):
            raise ValueError("go.mod requires a toolchain newer than this MVP Flow supports")
        if toolchain and toolchain[1] not in ("default", "go1.22", "go1.22.12"):
            raise ValueError("toolchain directive is not supported by the fixed MVP Flow")
    return {"go": version[1] if version else None, "toolchain": toolchain[1] if toolchain else None}


def copy_module(root, stage, selected, config):
    region = config["regionFunction"]
    for source in sources(root):
        relative = source.relative_to(root)
        value = relative.as_posix()
        if value.split("/")[0] in RESERVED:
            raise ValueError(f"source collides with generated file: {relative}")
        if source.name.endswith("_test.go") or source.name == "esa.jsonc" or (relative.parts[0] != "vendor" and excluded(value, region)):
            continue
        if relative.parts[0] == "api" and source.suffix == ".go" and value != selected:
            if not any(part.startswith("_") for part in relative.parts):
                continue
        if source.name.startswith("_") and source.suffix == ".go":
            relative = relative.with_name("esa_shared" + source.name)
        destination = stage / relative
        if destination.exists():
            raise ValueError(f"staging filename collision: {relative}")
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, destination)


def compile_flags(root, env):
    flags = ["-trimpath", "-ldflags=-s -w", *shlex.split(env.get("GO_BUILD_FLAGS", ""))]
    if (root / "vendor/modules.txt").is_file():
        if any((flag.startswith("-mod=") and flag != "-mod=vendor") or (flag == "-mod" and (index + 1 == len(flags) or flags[index + 1] != "vendor")) for index, flag in enumerate(flags)):
            raise ValueError("GO_BUILD_FLAGS cannot disable vendor mode")
        flags.append("-mod=vendor")
    if any(flag == "-o" or flag.startswith("-o=") for flag in flags):
        raise ValueError("GO_BUILD_FLAGS cannot override the managed output path")
    return flags


def build_tags(env):
    flags = shlex.split(env.get("GOFLAGS", "")) + shlex.split(env.get("GO_BUILD_FLAGS", ""))
    tags = ""
    for index, flag in enumerate(flags):
        if flag.startswith("-tags="):
            tags = flag.split("=", 1)[1]
        elif flag == "-tags":
            tags = flags[index + 1]
    return tags


def wrapper_text(import_path, handler, entry):
    return '''package main

import (
    "log"
    "net/http"
    "os"
    business %s
)

var selected http.HandlerFunc = business.%s

func main() {
    port := os.Getenv("PORT")
    if port == "" { log.Fatal("PORT is required by the function wrapper") }
    log.Printf("wrapper_start entry=%%s port=%%s", %s, port)
    server := &http.Server{Addr: ":" + port, Handler: selected, ReadHeaderTimeout: 5000000000}
    log.Fatal(server.ListenAndServe())
}
''' % (json.dumps(import_path), handler, json.dumps(entry))


def copy_resources(root, code, config):
    region = config["regionFunction"]
    for source in sources(root):
        relative = source.relative_to(root)
        value = relative.as_posix()
        if relative.parts[0] in {"bin", "vendor", "esa_mvp_wrapper"} or source.suffix in {".go", ".md", ".zip"} or source.name in {"go.mod", "go.sum", "esa.jsonc"}:
            continue
        if value in RESERVED:
            raise ValueError(f"resource collides with generated runtime file: {value}")
        if excluded(value, region) or os.access(source, os.X_OK):
            continue
        destination = code / relative
        destination.parent.mkdir(parents=True, exist_ok=True)
        shutil.copyfile(source, destination)


def check_binary(binary, env, cloud):
    if not binary.is_file() or not os.access(binary, os.X_OK):
        raise ValueError(f"missing executable output: {binary}")
    if cloud:
        data = binary.read_bytes()[:64]
        if data[:4] != b"\x7fELF" or data[4] != 2 or data[5] != 1:
            raise ValueError("FC artifact must be a 64-bit little-endian Linux ELF")
        machine = struct.unpack("<H", data[18:20])[0]
        if machine != {"amd64": 62, "arm64": 183}[env["GOARCH"]]:
            raise ValueError("ELF CPU architecture does not match FC target")
        program_offset = struct.unpack("<Q", data[32:40])[0]
        program_size, program_count = struct.unpack("<HH", data[54:58])
        with binary.open("rb") as stream:
            for index in range(program_count):
                stream.seek(program_offset + index * program_size)
                if struct.unpack("<I", stream.read(4))[0] == 3:
                    raise ValueError("MVP Go binary must not require a dynamic loader")


def locate_binary(root, output, config):
    explicit = config["regionFunction"].get("outputBinary")
    if explicit:
        return inside(root, explicit)
    if output.exists():
        return output
    candidates = [path for directory in (root, root / "bin") if directory.is_dir() for path in sorted(directory.iterdir()) if path.is_file() and os.access(path, os.X_OK) and path.suffix not in {".sh", ".py"}]
    if len(candidates) != 1:
        raise ValueError("custom build must produce one executable; configure outputBinary or use ESA_OUTPUT_FILE")
    return candidates[0]


def compile_entry(example, root, config, entry, directory, env, inspector):
    code = directory / "code"
    code.mkdir(parents=True)
    if config["framework"] == "go":
        output = directory / "user-server"
        build_env = {**env, "ESA_OUTPUT_FILE": str(output)}
        command = config.get("buildCommand")
        if command is not None:
            if command:
                run(["bash", "-e", "-o", "pipefail", "-c", command], example, build_env)
            binary = locate_binary(root, output, config)
        else:
            target = "./" + entry["package_dir"] if entry["package_dir"] != "." else "."
            binary = inside(root, config["regionFunction"]["outputBinary"]) if config["regionFunction"].get("outputBinary") else output
            run(["go", "build", *compile_flags(root, env), "-o", str(binary), target], root, build_env)
        check_binary(binary, env, env["GOOS"] == "linux")
        shutil.copyfile(binary, code / "app")
    else:
        stage = directory / "module"
        stage.mkdir()
        copy_module(root, stage, entry["source"], config)
        package = "./" + entry["package_dir"]
        exports = directory / "exports.json"
        exports.write_text(run(["go", "list", *compile_flags(stage, env), "-deps", "-export", "-json", package], stage, env, capture=True))
        checked = json.loads(run([str(inspector), "--root", str(stage), "--source", entry["source"], "--exports", str(exports), "--target-os", env["GOOS"], "--target-arch", env["GOARCH"], "--build-tags", build_tags(env)], stage, env, capture=True))
        entry.update(checked)
        wrapper = stage / "esa_mvp_wrapper"
        wrapper.mkdir()
        (wrapper / "main.go").write_text(wrapper_text(checked["import_path"], checked["handler"], entry["id"]))
        run(["go", "build", *compile_flags(stage, env), "-o", str(code / "app"), "./esa_mvp_wrapper"], stage, env)
        check_binary(code / "app", env, env["GOOS"] == "linux")
    (code / "app").chmod(0o755)
    copy_resources(root, code, config)
    return code


def request(port, path, method="GET", body=None, status=200):
    connection = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
    headers = {"Content-Type": "application/json", "X-MVP-Test": "safe-echo", "Authorization": "must-not-be-echoed", "Cookie": "must-not-be-echoed"}
    connection.request(method, path, body=body, headers=headers)
    response = connection.getresponse()
    data = response.read()
    cache = response.getheader("Cache-Control")
    connection.close()
    if response.status != status:
        raise ValueError(f"{method} {path}: expected {status}, got {response.status}: {data!r}")
    if cache != "no-store":
        raise ValueError(f"{path}: Cache-Control must be no-store")
    if b"must-not-be-echoed" in data:
        raise ValueError("response leaked a forbidden request header")
    return json.loads(data) if data else None


def stream_check(port, path):
    connection = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
    started = time.monotonic()
    connection.request("GET", path)
    response = connection.getresponse()
    if response.status != 200 or response.getheader("Cache-Control") != "no-store":
        raise ValueError("stream response status/cache policy is incorrect")
    arrivals = []
    while True:
        line = response.readline()
        if not line:
            break
        if line.startswith(b"data:"):
            arrivals.append(time.monotonic() - started)
    elapsed = time.monotonic() - started
    connection.close()
    if len(arrivals) != 3 or arrivals[-1] - arrivals[0] < 0.25 or arrivals[0] >= elapsed - 0.1:
        raise ValueError(f"stream was buffered or incomplete: arrivals={arrivals}, elapsed={elapsed}")
    connection = http.client.HTTPConnection("127.0.0.1", port, timeout=5)
    connection.request("GET", path)
    response = connection.getresponse()
    response.readline()
    response.close()
    connection.close()
    return {"chunks": arrivals, "elapsed": elapsed, "cancellation": "bounded_client_disconnect"}


def validate_http(code, demo, entry, build_id, port, timeout):
    log_path = code.parent / f"runtime-{port}.log"
    with log_path.open("w") as log:
        process = subprocess.Popen([str(code / "app")], cwd=code, env={"PATH": os.environ.get("PATH", ""), "PORT": str(port), "LANG": "C.UTF-8", "MVP_REVISION": "A"}, stdout=log, stderr=log, start_new_session=True)
        try:
            deadline = time.monotonic() + timeout
            while time.monotonic() < deadline:
                if process.poll() is not None:
                    raise ValueError(f"process exited before readiness (exit={process.returncode}): {log_path.read_text()}")
                try:
                    with socket.create_connection(("127.0.0.1", port), timeout=0.1):
                        break
                except OSError:
                    time.sleep(0.05)
            else:
                raise ValueError(f"PORT startup timeout: {log_path.read_text()}")
            hello_path = entry["route"] or "/hello"
            hello = request(port, hello_path)
            if hello.get("demo") != demo or hello.get("build_id") != build_id:
                raise ValueError(f"runtime identity mismatch: {hello}")
            if demo == "go-echo":
                request(port, "/healthz")
                request(port, "/echo", "POST", '{"ping":"pong"}')
                return {"entry": entry["id"], "port": port, "legacy_http": "passed"}
            if hello.get("entry") != entry["id"] or not hello.get("instance_id") or not hello.get("shared_instance_id") or hello.get("mvp_revision") != "A":
                raise ValueError("missing entry/instance/shared initialization identity")
            again = request(port, hello_path)
            if again["instance_id"] != hello["instance_id"] or again["count"] <= hello["count"]:
                raise ValueError("instance identity/counter did not persist")
            echo_path = entry["route"] or "/echo"
            echo = request(port, echo_path + "?tag=A&tag=B&encoded=%2F", "POST", '{"ping":"pong"}')
            if echo.get("received") != {"ping": "pong"}:
                raise ValueError("request JSON was not preserved")
            details = echo.get("request", {})
            if details.get("method") != "POST" or details.get("path") != echo_path or details.get("query") != "tag=A&tag=B&encoded=%2F" or details.get("headers", {}).get("X-MVP-Test") != ["safe-echo"]:
                raise ValueError(f"method/path/query/header mismatch: {details}")
            request(port, echo_path, "POST", "{", 400)
            request(port, echo_path, "POST", '{} {}', 400)
            request(port, echo_path, "POST", '"' + 'x' * (1 << 20) + '"', 413)
            request(port, echo_path, "DELETE", status=405)
            for path in (echo_path.upper(), echo_path + "/", echo_path + "//"):
                request(port, path, "POST", '{}', 404)
            encoded_path = "/%" + format(ord(echo_path[1]), "02X") + echo_path[2:] + "?probe=%2F&tag=A&tag=B"
            raw = request(port, encoded_path, "POST", '{"probe":true}')
            if raw["request"]["uri"] != encoded_path or raw["request"]["raw_path"] != encoded_path.split("?", 1)[0] or raw["request"]["path"] != echo_path:
                raise ValueError("encoded path or raw RequestURI was changed")
            if entry["route"] is None:
                request(port, "/healthz")
            result = {"entry": entry["id"], "port": port, "instance_id": hello["instance_id"], "shared_instance_id": hello["shared_instance_id"], "http": "passed", "invalid_json": "passed", "unsupported_method": "passed", "path_matrix": "passed", "body_limit": "passed", "mvp_revision": hello.get("mvp_revision")}
            if entry["route"] is None or entry["route"] == "/api":
                path = "/stream" if entry["route"] is None else "/api?stream=1"
                result["stream"] = stream_check(port, path)
                request(port, hello_path)
            return result
        finally:
            if process.poll() is None:
                os.killpg(process.pid, signal.SIGTERM)
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    os.killpg(process.pid, signal.SIGKILL)
                    process.wait()
            event("runtime_log", entry=entry["id"], port=port, log=log_path.read_text())


def zip_code(code, target):
    with zipfile.ZipFile(target, "x", compression=zipfile.ZIP_DEFLATED) as archive:
        for path in sorted(code.rglob("*")):
            if path.is_file():
                info = zipfile.ZipInfo(path.relative_to(code).as_posix())
                info.compress_type = zipfile.ZIP_DEFLATED
                info.external_attr = (0o100755 if path.name == "app" else 0o100644) << 16
                archive.writestr(info, path.read_bytes())


def execute(example, demo, workspace, cloud, identity=None):
    config, root = config_at(example)
    list(sources(root))
    env, version, host_os, host_arch = go_environment(cloud)
    declared = check_module(root, cloud)
    install = config.get("installCommand")
    if install:
        run(["bash", "-e", "-o", "pipefail", "-c", install], example, env)
    elif install is None and not (root / "vendor/modules.txt").is_file():
        run(["go", "mod", "download"], root, env)
    if config["framework"] is None and config.get("buildCommand"):
        run(["bash", "-e", "-o", "pipefail", "-c", config["buildCommand"]], example, env)
    entries = discover(root, config)
    event("configuration", demo=demo, framework=config["framework"], mode="framework" if config["framework"] else "functions", root=config["regionFunction"].get("root", "."), entries=entries, commands={key: {"value": config.get(key), "source": "esa.jsonc" if key in config else "default"} for key in ("installCommand", "buildCommand")})
    inspector = workspace / "go-inspect"
    host_env = {**env, "GOOS": host_os, "GOARCH": host_arch}
    if config["framework"] is None:
        run(["go", "build", "-o", str(inspector), str(REPO / "ci/go-inspect.go")], REPO, host_env)
    build_id = "-".join(identity.values()) if cloud else "local-validation-only"
    validation, artifacts = [], []
    for index, entry in enumerate(entries):
        directory = workspace / f"entry-{index}"
        directory.mkdir()
        code = compile_entry(example, root, config, entry, directory, env, inspector)
        (code / "build_id.txt").write_text(build_id)
        write_json(code / "runtime.json", {"version": 1, "runtime": "go", "framework": config["framework"], "entry": entry})
        timeout = config["regionFunction"].get("startTimeout", 30) if config["framework"] else 30
        if cloud:
            filename = "code.zip" if config["framework"] else "entry-" + hashlib.sha256(entry["id"].encode()).hexdigest()[:16] + ".zip"
            package = workspace / filename
            zip_code(code, package)
            with tempfile.TemporaryDirectory(prefix="go-mvp-unpack-") as temporary:
                unpacked = Path(temporary) / "code"
                with zipfile.ZipFile(package) as archive:
                    archive.extractall(unpacked)
                (unpacked / "app").chmod(0o755)
                for port in (3000, 3001):
                    validation.append(validate_http(unpacked, demo, entry, build_id, port, timeout))
            artifacts.append({"file": filename, "entry": entry["id"], "bytes": package.stat().st_size, "sha256": hashlib.sha256(package.read_bytes()).hexdigest()})
        else:
            with socket.socket() as sock:
                sock.bind(("127.0.0.1", 0))
                port = sock.getsockname()[1]
            validation.append(validate_http(code, demo, entry, build_id, port, timeout))
    instances = [item for item in validation if item["port"] == (3000 if cloud else item["port"])]
    if config["framework"] is None and (len({item["instance_id"] for item in instances}) != len(entries) or len({item["shared_instance_id"] for item in instances}) != len(entries)):
        raise ValueError("functions share an initialization identity")
    return {"version": 1, "demo": demo, "build_id": build_id, "source": identity, "runtime": "go", "framework": config["framework"], "mode": "framework" if config["framework"] else "functions", "build_environment": {"go": version, "declared": declared, "os": env["GOOS"], "arch": env["GOARCH"], "cgo": "0"}, "artifacts": artifacts, "entries": entries, "fc_candidate": {"runtime": "custom.debian12", "target_environment_verified": False, "working_directory": "/code", "customRuntimeConfig": {"command": ["/code/app"], "port": 3000}, "environmentVariables": {"PORT": "3000"}, "tags": {"project": "python-go-mvp"}}, "flow_unpack_validation": validation if cloud else [], "local_validation": validation if not cloud else [], "oss_readback_verified": False, "fc_verified": False}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("demo", choices=DEMOS)
    modes = parser.add_mutually_exclusive_group()
    modes.add_argument("--inspect", action="store_true")
    modes.add_argument("--verify-local", action="store_true", help="temporary native compilation/HTTP validation; never generates deployment ZIPs")
    args = parser.parse_args()
    example = REPO / "examples" / args.demo
    if args.inspect:
        config, root = config_at(example)
        list(sources(root))
        print(json.dumps({"demo": args.demo, "config": config, "entries": discover(root, config), "type_validation": "not_run"}, indent=2))
        return
    if args.verify_local:
        with tempfile.TemporaryDirectory(prefix="go-mvp-local-") as temporary:
            workspace = Path(temporary)
            copied = workspace / "example"
            shutil.copytree(example, copied)
            print(json.dumps(execute(copied, args.demo, workspace, False), indent=2))
        return
    if platform.system() != "Linux":
        raise ValueError("deployment artifacts require a real Flow Linux build; use --verify-local for supplementary checks")
    identity = {key: os.environ[key] for key in ("CI_COMMIT_SHA", "PIPELINE_ID", "BUILD_NUMBER")}
    if not re.fullmatch(r"[0-9a-f]{40,64}", identity["CI_COMMIT_SHA"]) or any(not identity[key].isdigit() for key in ("PIPELINE_ID", "BUILD_NUMBER")):
        raise ValueError("invalid Flow build identity")
    if subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=REPO, text=True).strip() != identity["CI_COMMIT_SHA"]:
        raise ValueError("Flow checkout SHA differs from CI_COMMIT_SHA")
    dist = REPO / "dist"
    if dist.exists() and any(dist.iterdir()):
        raise ValueError("refusing to overwrite historical artifacts: dist is not empty")
    workspace = REPO / "build" / args.demo / "-".join(identity.values())
    workspace.mkdir(parents=True, exist_ok=False)
    manifest = execute(example, args.demo, workspace, True, identity)
    dist.mkdir(exist_ok=True)
    for artifact in manifest["artifacts"]:
        shutil.copyfile(workspace / artifact["file"], dist / artifact["file"])
    write_json(dist / "deployment.json", manifest)
    (dist / "build-info.txt").write_text("\n".join([f"demo={args.demo}", f"build_id={manifest['build_id']}", f"entries={len(manifest['entries'])}", "fc_verified=false"]) + "\n")
    event("cloud_build_validated", demo=args.demo, entries=len(manifest["entries"]), artifacts=manifest["artifacts"])


if __name__ == "__main__":
    main()
