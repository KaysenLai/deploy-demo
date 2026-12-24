import logging

from flask import Flask, render_template, request

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


def create_app(test_config=None):
    app = Flask(__name__)

    if test_config is not None:
        app.config.from_mapping(test_config)

    from items import bp

    app.register_blueprint(bp)

    @app.get("/")
    def read_root():
        log_probe = request.args.get("log_probe")
        if log_probe is not None:
            print(f"[log-probe] INFO flask probe={log_probe}", flush=True)
            probe_logger.warning("[log-probe] WARNING flask probe=%s", log_probe)
            print(
                f"[log-probe] MULTILINE flask line1 probe={log_probe}\n"
                f"[log-probe] MULTILINE flask line2 probe={log_probe}",
                flush=True,
            )
            if log_probe == "error":
                try:
                    raise RuntimeError(f"[log-probe] ERROR flask probe={log_probe}")
                except RuntimeError:
                    probe_logger.exception("[log-probe] EXC flask probe=%s", log_probe)
        return render_template("index.html")

    return app


app = create_app()

if __name__ == "__main__":
    app.run(debug=True, host="0.0.0.0", port=5001)
