from urllib.parse import quote

from flask import Flask, jsonify, request

from api._shared import parse_json, payload, request_info

ENTRY = "api/users/echo.py"
application = Flask(__name__)


@application.after_request
def disable_cache(response):
    response.headers["Cache-Control"] = "no-store"
    return response


@application.route("/api/users/echo", methods=["GET", "POST"])
def echo():
    received = None
    if request.method == "POST":
        try:
            received = parse_json(request.get_data())
        except (ValueError, UnicodeError):
            return jsonify(error="Invalid JSON"), 400
    query = request.query_string.decode("latin-1")
    raw_uri = (
        request.environ.get("RAW_URI") or request.environ.get("REQUEST_URI")
        or quote(request.path, safe="/") + ("?" + query if query else "")
    )
    info = request_info(
        request.method, request.path, query, raw_uri, request.headers,
    )
    return jsonify(payload(ENTRY, received, info))
