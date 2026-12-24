# Import Python packages
import json
import logging
import os
from concurrent.futures import ThreadPoolExecutor

# Import Bottle
import bottle
from bottle import jinja2_template as template
from bottle import response, run, static_file

probe_logger = logging.getLogger('esa_log_probe')
probe_logger.setLevel(logging.DEBUG)

# Define dirs
BASE_DIR = os.path.dirname(os.path.abspath(__file__))
STATIC_DIR = os.path.join(BASE_DIR, 'static')

# App Config
bottle.TEMPLATE_PATH.insert(0, os.path.join(BASE_DIR, 'templates'))
bottle.debug(os.environ.get('DEBUG') == '1')  # Enabled only when DEBUG=1

# In-memory articles store (no database / external service required)
ARTICLES = [
    {
        'title': 'Hint #1',
        'description': 'Focus on your web application!',
    },
    {
        'title': 'Hint #2',
        'description': 'Just write code. This kickstart kit helps you!',
    },
    {
        'title': 'Hint #3',
        'description': 'Do not forget to press Star & Watch on GitHub!',
    },
]

MOCK_FRAMEWORK = 'bottle'
MOCK_ITEMS = [
    {'id': 1, 'name': 'mock-item-1'},
    {'id': 2, 'name': 'mock-item-2'},
    {'id': 3, 'name': 'mock-item-3'},
]

# Bottle is a WSGI framework without native async routes; async semantics are
# implemented with a thread pool (concurrent.futures.Future) so the work runs
# in a separate worker thread instead of blocking the request handler body.
_ASYNC_EXECUTOR = ThreadPoolExecutor(max_workers=4)


def _json_response(payload):
    response.headers['Content-Type'] = 'application/json'
    return json.dumps(payload, ensure_ascii=False)


# Starting App
app = bottle.default_app()


# Articles API routes
@app.get('/api/articles/')
def get_all_articles():
    """Get all Articles from the in-memory store"""
    articles = [
        {'title': article['title'], 'description': article['description']}
        for article in ARTICLES
    ]
    return _json_response({'data': articles})


# Index page route
@app.get('/')
def show_index():
    """Show Index page"""
    return template('index')


# Static files route
@app.get('/static/<filename:path>')
def get_static_files(filename):
    """Get Static files"""
    return static_file(filename, root=STATIC_DIR)


# Mock routes (public GET, no database / external service)
@app.get('/mock/sync')
def mock_sync():
    """Synchronous mock endpoint using Bottle's native sync route."""
    log_probe = bottle.request.query.get('log_probe')
    if log_probe is not None:
        print(f'[log-probe] INFO bottle probe={log_probe}', flush=True)
        probe_logger.warning('[log-probe] WARNING bottle probe=%s', log_probe)
        print(
            f'[log-probe] MULTILINE bottle line1 probe={log_probe}\n'
            f'[log-probe] MULTILINE bottle line2 probe={log_probe}',
            flush=True,
        )
        if log_probe == 'error':
            try:
                raise RuntimeError(f'[log-probe] ERROR bottle probe={log_probe}')
            except RuntimeError:
                probe_logger.exception('[log-probe] EXC bottle probe=%s', log_probe)
    return _json_response({
        'mock': 'ok',
        'mode': 'sync',
        'framework': MOCK_FRAMEWORK,
        'items': MOCK_ITEMS,
    })


def _run_mock_async_task():
    return {'id': 1, 'status': 'done'}


@app.get('/mock/async')
def mock_async():
    """Async-semantics mock endpoint via ThreadPoolExecutor/Future."""
    future = _ASYNC_EXECUTOR.submit(_run_mock_async_task)
    task = future.result()
    return _json_response({
        'mock': 'ok',
        'mode': 'async',
        'framework': MOCK_FRAMEWORK,
        'task': task,
    })


@app.get('/mock/items/<item_id:int>')
def mock_item(item_id):
    """Mock item lookup by native Bottle path parameter."""
    for item in MOCK_ITEMS:
        if item['id'] == item_id:
            return _json_response({
                'mock': 'ok',
                'mode': 'sync',
                'framework': MOCK_FRAMEWORK,
                'item': item,
            })
    raise bottle.HTTPError(404, 'Mock item not found')


# Run server
if __name__ == '__main__':
    run(
        app,
        server='auto',
        host=os.environ.get('HOST', '0.0.0.0'),
        port=int(os.environ.get('PORT', '8107')),
        reloader=os.environ.get('DEBUG') == '1',
    )
