# api/hello.py → /api/hello
import logging

from flask import Flask, request

app = Flask(__name__)
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


@app.route("/api/hello", methods=["GET", "POST"])
def hello():
    log_probe = request.args.get("log_probe")
    if log_probe is not None:
        print(f"[log-probe] INFO functions probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING functions probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE functions line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE functions line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR functions probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC functions probe=%s", log_probe)
    if request.method == "POST":
        payload = request.get_json(silent=True)
        if payload is None:
            return {"error": "request body must be JSON"}, 400
        return {"method": "POST", "body": payload}
    return {"message": f"hello, {request.args.get('name', 'world')}"}
