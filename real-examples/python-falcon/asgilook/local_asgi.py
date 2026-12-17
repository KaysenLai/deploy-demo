"""Local ASGI entrypoint for Falcon's examples/asgilook.

The upstream Redis cache has been replaced in-process by
``asgilook.cache.MemoryCache``, so no external Redis/DB service is required.
Storage still honors ``ASGI_LOOK_STORAGE_PATH``; it defaults to ``/tmp/asgilook``
which stays writable when the application code directory is read-only.
"""

import os

from asgilook.app import create_app
from asgilook.config import Config

os.environ.setdefault('ASGI_LOOK_STORAGE_PATH', '/tmp/asgilook')


def create_local_app():
    return create_app(Config())


app = create_local_app()
