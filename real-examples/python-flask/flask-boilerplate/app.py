#----------------------------------------------------------------------------#
# Imports
#----------------------------------------------------------------------------#

from flask import Flask, Response, render_template, request, stream_with_context
# from flask.ext.sqlalchemy import SQLAlchemy
import json
import logging
from logging import Formatter, FileHandler
from forms import *
from datetime import datetime, timezone
import os
import sqlite3
import time

#----------------------------------------------------------------------------#
# App Config.
#----------------------------------------------------------------------------#

app = Flask(__name__)
app.config.from_object('config')
#db = SQLAlchemy(app)

# Automatically tear down SQLAlchemy.
'''
@app.teardown_request
def shutdown_session(exception=None):
    db_session.remove()
'''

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
# Item CRUD API (SQLite in a writable path; /code is read-only on ESA).
# --------------------------------------------------------------------------- #

DATABASE_PATH = os.environ.get('DATABASE_PATH', '/tmp/flask-boilerplate.db')


def _connect():
    conn = sqlite3.connect(DATABASE_PATH)
    conn.row_factory = sqlite3.Row
    return conn


def _init_db():
    with _connect() as conn:
        conn.execute(
            'CREATE TABLE IF NOT EXISTS items ('
            'id INTEGER PRIMARY KEY AUTOINCREMENT, '
            'name TEXT NOT NULL, '
            'description TEXT NOT NULL DEFAULT \'\', '
            'created_at TEXT NOT NULL, '
            'updated_at TEXT NOT NULL)'
        )


def _now():
    return datetime.now(timezone.utc).strftime('%Y-%m-%dT%H:%M:%SZ')


def _serialize(row):
    return {
        'id': row['id'],
        'name': row['name'],
        'description': row['description'],
        'created_at': row['created_at'],
        'updated_at': row['updated_at'],
    }


def _json_body():
    data = request.get_json(silent=True)
    return data if isinstance(data, dict) else None


_init_db()


@app.route('/api/items', methods=['GET'])
def list_items():
    with _connect() as conn:
        rows = conn.execute('SELECT * FROM items ORDER BY id').fetchall()
    items = [_serialize(row) for row in rows]
    return {'items': items, 'total': len(items)}


@app.route('/api/items', methods=['POST'])
def create_item():
    data = _json_body()
    if data is None:
        return {'error': 'request body must be a JSON object'}, 400
    name = data.get('name')
    description = data.get('description', '')
    if not isinstance(name, str) or not name.strip():
        return {'error': 'name is required and must be a non-empty string'}, 400
    if len(name.strip()) > 100:
        return {'error': 'name must be at most 100 characters'}, 400
    if not isinstance(description, str) or len(description) > 500:
        return {'error': 'description must be a string of at most 500 characters'}, 400
    now = _now()
    with _connect() as conn:
        cursor = conn.execute(
            'INSERT INTO items (name, description, created_at, updated_at) VALUES (?, ?, ?, ?)',
            (name.strip(), description, now, now),
        )
        row = conn.execute('SELECT * FROM items WHERE id = ?', (cursor.lastrowid,)).fetchone()
    return _serialize(row), 201


@app.route('/api/items/<int:item_id>', methods=['GET'])
def get_item(item_id):
    with _connect() as conn:
        row = conn.execute('SELECT * FROM items WHERE id = ?', (item_id,)).fetchone()
    if row is None:
        return {'error': 'item not found'}, 404
    return _serialize(row)


@app.route('/api/items/<int:item_id>', methods=['PUT'])
def update_item(item_id):
    data = _json_body()
    if data is None:
        return {'error': 'request body must be a JSON object'}, 400
    with _connect() as conn:
        row = conn.execute('SELECT * FROM items WHERE id = ?', (item_id,)).fetchone()
        if row is None:
            return {'error': 'item not found'}, 404
        name = data.get('name', row['name'])
        description = data.get('description', row['description'])
        if not isinstance(name, str) or not name.strip():
            return {'error': 'name is required and must be a non-empty string'}, 400
        if len(name.strip()) > 100:
            return {'error': 'name must be at most 100 characters'}, 400
        if not isinstance(description, str) or len(description) > 500:
            return {'error': 'description must be a string of at most 500 characters'}, 400
        conn.execute(
            'UPDATE items SET name = ?, description = ?, updated_at = ? WHERE id = ?',
            (name.strip(), description, _now(), item_id),
        )
        row = conn.execute('SELECT * FROM items WHERE id = ?', (item_id,)).fetchone()
    return _serialize(row)


@app.route('/api/items/<int:item_id>', methods=['DELETE'])
def delete_item(item_id):
    with _connect() as conn:
        cursor = conn.execute('DELETE FROM items WHERE id = ?', (item_id,))
    if cursor.rowcount == 0:
        return {'error': 'item not found'}, 404
    return '', 204

# Error handlers.


@app.errorhandler(500)
def internal_error(error):
    #db_session.rollback()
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

# Default port:
if __name__ == '__main__':
    app.run()

# Or specify port manually:
'''
if __name__ == '__main__':
    port = int(os.environ.get('PORT', 5000))
    app.run(host='0.0.0.0', port=port)
'''
