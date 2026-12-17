"""The Redis client the cache feature owns."""

from redis.asyncio import Redis

from ..config.enums import CacheBackend
from ..config.settings import settings
from ..redis import make_redis_client

cache_redis_client: Redis | None = (
    make_redis_client(
        settings.CACHE_REDIS_HOST,
        settings.CACHE_REDIS_PORT,
        settings.CACHE_REDIS_DB,
        settings.CACHE_REDIS_PASSWORD,
        settings.CACHE_REDIS_POOL_SIZE,
        settings.CACHE_REDIS_CONNECT_TIMEOUT,
    )
    if settings.CACHE_ENABLED and settings.CACHE_BACKEND == CacheBackend.REDIS.value
    else None
)
