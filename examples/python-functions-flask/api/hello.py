# api/hello.py → /api/hello
from flask import Flask, request

app = Flask(__name__)


@app.route("/api/hello", methods=["GET", "POST"])
def hello():
    if request.method == "POST":
        payload = request.get_json(silent=True)
        if payload is None:
            return {"error": "request body must be JSON"}, 400
        return {"method": "POST", "body": payload}
    return {"message": f"hello, {request.args.get('name', 'world')}"}
