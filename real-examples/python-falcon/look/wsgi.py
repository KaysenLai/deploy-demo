"""Local WSGI entrypoint for Falcon's examples/look.

The upstream example reads ``LOOK_STORAGE_PATH`` itself, but raises a bare
``OSError`` for a missing or malformed image name, which Falcon turns into a
500 response. This wrapper keeps the example code untouched and translates that
storage miss into HTTP 404 for local verification.
"""

import os
import tempfile

import falcon

from look.app import create_app
from look.images import ImageStore


class LocalImageStore(ImageStore):
    def open(self, name):
        try:
            return super().open(name)
        except OSError as exc:
            raise falcon.HTTPNotFound from exc


def get_app():
    # 默认放在临时目录：ESA 云函数的代码目录只读，只有 /tmp 可写。
    storage_path = os.environ.get(
        'LOOK_STORAGE_PATH', os.path.join(tempfile.gettempdir(), 'look')
    )
    os.makedirs(storage_path, exist_ok=True)
    return create_app(LocalImageStore(storage_path))


# ESA 入口（regionFunction.entry 指向 app），与 Vercel 一样只接受应用对象，不调用工厂函数。
app = get_app()
