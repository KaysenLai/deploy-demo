#----------------------------------------------------------------------------#
# Imports
#----------------------------------------------------------------------------#

from flask import Flask, Response, jsonify, render_template, request, stream_with_context
import json
import logging
from logging import Formatter, FileHandler
from forms import *
import os
import time

#----------------------------------------------------------------------------#
# App Config.
#----------------------------------------------------------------------------#

app = Flask(__name__)
app.json.sort_keys = False
app.json.compact = True
app.config.from_object('config')

# Login required decorator.
'''
def login_required(test):
    @wraps(test)
    def wrap(*args, **kwargs):
        if 'logged_in' in session:
            return test(*args, **kwargs)
        else:
            flash('You need to login first.')
            return redirect(url_for('login'))
    return wrap
'''
#----------------------------------------------------------------------------#
# Controllers.
#----------------------------------------------------------------------------#


@app.route('/')
def home():
    return render_template('pages/placeholder.home.html')


@app.route('/about')
def about():
    return render_template('pages/placeholder.about.html')


@app.route('/login')
def login():
    form = LoginForm(request.form)
    return render_template('forms/login.html', form=form)


@app.route('/register')
def register():
    form = RegisterForm(request.form)
    return render_template('forms/register.html', form=form)


@app.route('/forgot')
def forgot():
    form = ForgotForm(request.form)
    return render_template('forms/forgot.html', form=form)


@app.route('/stream')
def stream():
    try:
        chunks = int(request.args.get('chunks', 5))
    except (TypeError, ValueError):
        chunks = 5
    chunks = max(1, min(20, chunks))

    try:
        delay_ms = int(request.args.get('delay_ms', 250))
    except (TypeError, ValueError):
        delay_ms = 250
    delay_ms = max(0, min(1000, delay_ms))

    def generate():
        for i in range(1, chunks + 1):
            payload = {'index': i, 'total': chunks}
            yield 'data: ' + json.dumps(payload, separators=(',', ':')) + '\n\n'
            if i < chunks:
                time.sleep(delay_ms / 1000)

    return Response(
        stream_with_context(generate()),
        mimetype='text/event-stream',
        headers={
            'Cache-Control': 'no-cache',
            'X-Accel-Buffering': 'no',
        },
    )


# --------------------------------------------------------------------------- #
# Mock endpoints (no database, public GET, synchronous and async views).
# --------------------------------------------------------------------------- #

MOCK_ITEMS = [
    {'id': 1, 'name': 'mock-item-1'},
    {'id': 2, 'name': 'mock-item-2'},
    {'id': 3, 'name': 'mock-item-3'},
]


@app.get('/mock/sync')
def mock_sync():
    """Synchronous mock view."""
    log_probe = request.args.get('log_probe')
    if log_probe is not None:
        print(f'[log-probe] INFO flask probe={log_probe}', flush=True)
        probe_logger = logging.getLogger('esa_log_probe')
        probe_logger.setLevel(logging.DEBUG)
        probe_logger.warning('[log-probe] WARNING flask probe=%s', log_probe)
        print(
            f'[log-probe] MULTILINE flask line1 probe={log_probe}\n'
            f'[log-probe] MULTILINE flask line2 probe={log_probe}',
            flush=True,
        )
        if log_probe == 'error':
            try:
                raise RuntimeError(f'[log-probe] ERROR flask probe={log_probe}')
            except RuntimeError:
                probe_logger.exception('[log-probe] EXC flask probe=%s', log_probe)
    return jsonify({
        'mock': 'ok',
        'mode': 'sync',
        'framework': 'flask',
        'items': MOCK_ITEMS,
    })


@app.get('/mock/async')
async def mock_async():
    """Flask 3 native async mock view (requires asgiref)."""
    return jsonify({
        'mock': 'ok',
        'mode': 'async',
        'framework': 'flask',
        'task': {'id': 1, 'status': 'done'},
    })


@app.get('/mock/items/<int:item_id>')
def mock_item(item_id):
    """Synchronous mock view with a path parameter."""
    item = next((item for item in MOCK_ITEMS if item['id'] == item_id), None)
    if item is None:
        return jsonify({'mock': 'ok', 'error': 'not found'}), 404
    return jsonify({
        'mock': 'ok',
        'mode': 'sync',
        'framework': 'flask',
        'item': item,
    })


# Error handlers.


@app.errorhandler(500)
def internal_error(error):
    return render_template('errors/500.html'), 500


@app.errorhandler(404)
def not_found_error(error):
    return render_template('errors/404.html'), 404

if not app.debug:
    file_handler = FileHandler('error.log')
    file_handler.setFormatter(
        Formatter('%(asctime)s %(levelname)s: %(message)s [in %(pathname)s:%(lineno)d]')
    )
    app.logger.setLevel(logging.INFO)
    file_handler.setLevel(logging.INFO)
    app.logger.addHandler(file_handler)
    app.logger.info('errors')

#----------------------------------------------------------------------------#
# Launch.
#----------------------------------------------------------------------------#

if __name__ == '__main__':
    port = int(os.environ.get('PORT', 3000))
    app.run(host='0.0.0.0', port=port)
