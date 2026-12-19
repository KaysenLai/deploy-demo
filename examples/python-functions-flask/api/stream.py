# api/stream.py → /api/stream
import json
import time

from flask import Flask, Response, stream_with_context

app = Flask(__name__)


@app.get("/api/stream")
def stream():
    def events():
        for seq in range(3):
            yield f"data: {json.dumps({'seq': seq})}\n\n"
            time.sleep(0.2)

    return Response(
        stream_with_context(events()),
        mimetype="text/event-stream",
        headers={"Cache-Control": "no-cache"},
    )
