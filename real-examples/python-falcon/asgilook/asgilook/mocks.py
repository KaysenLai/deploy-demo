"""Mock GET endpoints for local verification (no external dependencies).

Falcon's ASGI App requires coroutine responders (``async def``) for every
route; synchronous responders are rejected at route registration time. To keep
the synchronous-semantics endpoints (``/mock/sync`` and ``/mock/items/{id}``)
implemented as plain synchronous functions, they are wrapped with Falcon's
native ``falcon.util.sync.wrap_sync_to_async`` helper, which executes the sync
callable in the event loop's default thread pool. ``/mock/async`` is a native
``async def`` responder.
"""

import asyncio
import logging

import falcon
from falcon.util.sync import wrap_sync_to_async

probe_logger = logging.getLogger('esa_log_probe')
probe_logger.setLevel(logging.DEBUG)

MOCK_FRAMEWORK = 'falcon-asgi'
MOCK_ITEMS = [
    {'id': 1, 'name': 'mock-item-1'},
    {'id': 2, 'name': 'mock-item-2'},
    {'id': 3, 'name': 'mock-item-3'},
]


def _sync_payload():
    return {
        'mock': 'ok',
        'mode': 'sync',
        'framework': MOCK_FRAMEWORK,
        'items': MOCK_ITEMS,
    }


def _find_item(item_id):
    for item in MOCK_ITEMS:
        if item['id'] == item_id:
            return item
    raise falcon.HTTPNotFound(title='Mock item not found')


_sync_payload_async = wrap_sync_to_async(_sync_payload)
_find_item_async = wrap_sync_to_async(_find_item)


async def _run_async_task():
    await asyncio.sleep(0)
    return {'id': 1, 'status': 'done'}


class MockSync:
    """Sync-semantics endpoint; sync logic runs via wrap_sync_to_async."""

    async def on_get(self, req, resp):
        log_probe = req.get_param('log_probe')
        if log_probe is not None:
            print(f'[log-probe] INFO falcon-asgi probe={log_probe}', flush=True)
            probe_logger.warning('[log-probe] WARNING falcon-asgi probe=%s', log_probe)
            print(
                f'[log-probe] MULTILINE falcon-asgi line1 probe={log_probe}\n'
                f'[log-probe] MULTILINE falcon-asgi line2 probe={log_probe}',
                flush=True,
            )
            if log_probe == 'error':
                try:
                    raise RuntimeError(
                        f'[log-probe] ERROR falcon-asgi probe={log_probe}'
                    )
                except RuntimeError:
                    probe_logger.exception(
                        '[log-probe] EXC falcon-asgi probe=%s', log_probe
                    )
        resp.media = await _sync_payload_async()


class MockAsync:
    """Native ``async def`` Falcon ASGI responder."""

    async def on_get(self, req, resp):
        task = await _run_async_task()
        resp.media = {
            'mock': 'ok',
            'mode': 'async',
            'framework': MOCK_FRAMEWORK,
            'task': task,
        }


class MockItem:
    """Item lookup with a Falcon path parameter; sync logic in thread pool."""

    async def on_get(self, req, resp, item_id):
        item = await _find_item_async(item_id)
        resp.media = {
            'mock': 'ok',
            'mode': 'sync',
            'framework': MOCK_FRAMEWORK,
            'item': item,
        }
