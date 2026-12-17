"""In-process memory cache middleware (no Redis / external service).

Replaces the upstream Redis-backed cache with a process-local dictionary. The
middleware contract is unchanged: GET responses are cached per path, mutated
endpoints (DELETE/POST/PUT) invalidate the entry, and responses carry the
``X-ASGILook-Cache`` header with ``Hit`` / ``Miss``.
"""

import time

import msgpack


class MemoryCache:
    PREFIX = 'asgilook:'
    INVALIDATE_ON = frozenset({'DELETE', 'POST', 'PUT'})
    CACHE_HEADER = 'X-ASGILook-Cache'
    TTL = 3600

    def __init__(self, config):
        self._config = config
        self._store = {}

    async def _serialize_response(self, resp):
        data = await resp.render_body()
        return msgpack.packb([resp.content_type, data], use_bin_type=True)

    def _deserialize_response(self, resp, data):
        resp.content_type, resp.data = msgpack.unpackb(data, raw=False)
        resp.complete = True
        resp.context.cached = True

    async def process_startup(self, scope, event):
        # No external cache connection to establish.
        return None

    async def process_shutdown(self, scope, event):
        # In-process cache dies with the process; keep entries like an external
        # cache would across app lifespan recycling in tests.
        return None

    async def process_request(self, req, resp):
        resp.context.cached = False

        if req.method in self.INVALIDATE_ON:
            return

        key = f'{self.PREFIX}/{req.path}'
        entry = self._store.get(key)
        if entry is not None:
            expires_at, data = entry
            if expires_at > time.monotonic():
                self._deserialize_response(resp, data)
                resp.set_header(self.CACHE_HEADER, 'Hit')
                return
            self._store.pop(key, None)

        resp.set_header(self.CACHE_HEADER, 'Miss')

    async def process_response(self, req, resp, resource, req_succeeded):
        if not req_succeeded:
            return

        key = f'{self.PREFIX}/{req.path}'

        if req.method in self.INVALIDATE_ON:
            self._store.pop(key, None)
        elif not resp.context.cached:
            data = await self._serialize_response(resp)
            self._store[key] = (time.monotonic() + self.TTL, data)
