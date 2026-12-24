import logging
import os

from fasthtml.common import *

# EFC 代码目录只读，FastHTML 默认会写入 .sesskey，需显式提供 secret_key
app, rt = fast_app(
    hdrs=(picolink),
    secret_key=os.environ.get("FASTHTML_SECRET_KEY", "dev-only-change-in-production"),
)
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


@rt("/")
def get(log_probe: str = None):
    if log_probe is not None:
        print(f"[log-probe] INFO fasthtml probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING fasthtml probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE fasthtml line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE fasthtml line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR fasthtml probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC fasthtml probe=%s", log_probe)
    return (
        Socials(
            title="Vercel + FastHTML",
            site_name="Vercel",
            description="A demo of Vercel and FastHTML integration",
            image="https://vercel.fyi/fasthtml-og",
            url="https://fasthtml-template.vercel.app",
            twitter_site="@vercel",
        ),
        Container(
            Card(
                Group(
                    P(
                        "FastHTML is a new next-generation web framework for fast, scalable web applications with minimal, compact code. It builds on top of popular foundations like ASGI and HTMX. You can now deploy FastHTML with Vercel CLI or by pushing new changes to your git repository.",
                    ),
                ),
                header=(Titled("FastHTML + Vercel")),
                footer=(
                    P(
                        A(
                            "Deploy your own",
                            href="https://vercel.com/templates/python/fasthtml-python-boilerplate",
                        ),
                        " or ",
                        A("learn more", href="https://www.fastht.ml/"),
                        "about FastHTML.",
                    )
                ),
            ),
        ),
    )


if __name__ == "__main__":
    serve()
