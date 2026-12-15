"""Local ASGI entrypoint for Falcon's examples/asgilook.

Upstream RedisCache connects to a real Redis server at startup. For local
verification this wrapper injects an in-process fakeredis client (the same
approach used by the upstream test suite) and keeps the application code
untouched. Storage still honors ``ASGI_LOOK_STORAGE_PATH``.
"""

import os
import pathlib

import fakeredis.aioredis

from asgilook.app import create_app
from asgilook.config import Config

BASE_DIR = pathlib.Path(__file__).resolve().parent
os.environ.setdefault(
    'ASGI_LOOK_STORAGE_PATH', str(BASE_DIR / 'runtime' / 'asgilook')
)


def _fake_redis_from_url(*args, **kwargs):
    # A fresh FakeServer per app keeps cached responses isolated per process.
    server = fakeredis.FakeServer()
    return fakeredis.aioredis.FakeRedis(server=server)


def create_local_app():
    config = Config()
    config.redis_host = 'redis://localhost'
    config.redis_from_url = _fake_redis_from_url
    return create_app(config)


app = create_local_app()
