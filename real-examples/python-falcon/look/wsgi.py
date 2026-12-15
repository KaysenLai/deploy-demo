"""Local WSGI entrypoint for Falcon's examples/look.

The upstream example reads ``LOOK_STORAGE_PATH`` itself, but raises a bare
``OSError`` for a missing or malformed image name, which Falcon turns into a
500 response. This wrapper keeps the example code untouched and translates that
storage miss into HTTP 404 for local verification.
"""

import os
import pathlib

import falcon

from look.app import create_app
from look.images import ImageStore

BASE_DIR = pathlib.Path(__file__).resolve().parent


class LocalImageStore(ImageStore):
    def open(self, name):
        try:
            return super().open(name)
        except OSError as exc:
            raise falcon.HTTPNotFound from exc


def get_app():
    storage_path = os.environ.get(
        'LOOK_STORAGE_PATH', str(BASE_DIR / 'runtime' / 'look')
    )
    os.makedirs(storage_path, exist_ok=True)
    return create_app(LocalImageStore(storage_path))
