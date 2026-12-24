"""Mock GET endpoints for local verification (no external dependencies).

Falcon's WSGI App uses native synchronous responders (``on_get``). WSGI has no
native async responders, so ``/mock/async`` uses
``concurrent.futures.ThreadPoolExecutor`` to run the work in a worker thread
while keeping the responder's synchronous interface.
"""

import logging
from concurrent.futures import ThreadPoolExecutor

import falcon

probe_logger = logging.getLogger('esa_log_probe')
probe_logger.setLevel(logging.DEBUG)

MOCK_FRAMEWORK = 'falcon-wsgi'
MOCK_ITEMS = [
    {'id': 1, 'name': 'mock-item-1'},
    {'id': 2, 'name': 'mock-item-2'},
    {'id': 3, 'name': 'mock-item-3'},
]

_ASYNC_EXECUTOR = ThreadPoolExecutor(max_workers=4)


def _run_mock_async_task():
    return {'id': 1, 'status': 'done'}


class MockSync:
    """Native synchronous Falcon WSGI responder."""

    def on_get(self, req, resp):
        log_probe = req.get_param('log_probe')
        if log_probe is not None:
            print(f'[log-probe] INFO falcon-wsgi probe={log_probe}', flush=True)
            probe_logger.warning('[log-probe] WARNING falcon-wsgi probe=%s', log_probe)
            print(
                f'[log-probe] MULTILINE falcon-wsgi line1 probe={log_probe}\n'
                f'[log-probe] MULTILINE falcon-wsgi line2 probe={log_probe}',
                flush=True,
            )
            if log_probe == 'error':
                try:
                    raise RuntimeError(
                        f'[log-probe] ERROR falcon-wsgi probe={log_probe}'
                    )
                except RuntimeError:
                    probe_logger.exception(
                        '[log-probe] EXC falcon-wsgi probe=%s', log_probe
                    )
        resp.media = {
            'mock': 'ok',
            'mode': 'sync',
            'framework': MOCK_FRAMEWORK,
            'items': MOCK_ITEMS,
        }


class MockAsync:
    """Async-semantics responder via ThreadPoolExecutor/Future."""

    def on_get(self, req, resp):
        future = _ASYNC_EXECUTOR.submit(_run_mock_async_task)
        resp.media = {
            'mock': 'ok',
            'mode': 'async',
            'framework': MOCK_FRAMEWORK,
            'task': future.result(),
        }


class MockItem:
    """Native synchronous responder with a Falcon path parameter."""

    def on_get(self, req, resp, item_id):
        for item in MOCK_ITEMS:
            if item['id'] == item_id:
                resp.media = {
                    'mock': 'ok',
                    'mode': 'sync',
                    'framework': MOCK_FRAMEWORK,
                    'item': item,
                }
                return
        raise falcon.HTTPNotFound(title='Mock item not found')
