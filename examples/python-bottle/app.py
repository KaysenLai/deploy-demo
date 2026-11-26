import json
import os
import time

import bottle
from bottle import HTTPResponse, request, response

app = bottle.Bottle()


@app.get("/")
def index():
    return {"example": "python-bottle", "mode": "framework", "protocol": "wsgi"}


@app.get("/items/<item_id:int>")
def get_item(item_id):
    return {"id": item_id}


@app.post("/echo")
def echo():
    try:
        payload = request.json
    except bottle.HTTPError:
        payload = None
    if payload is None:
        return HTTPResponse({"error": "request body must be JSON"}, status=400)
    return {
        "method": request.method,
        "path": request.path,
        "query": dict(request.query),
        "body": payload,
    }


@app.get("/stream")
def stream():
    response.content_type = "text/event-stream"
    for seq in range(3):
        yield f"data: {json.dumps({'seq': seq})}\n\n"
        time.sleep(0.2)


if __name__ == "__main__":
    app.run(host="0.0.0.0", port=int(os.getenv("PORT", "3000")))
