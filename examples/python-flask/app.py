import json
import os
import time

from flask import Flask, Response, request, stream_with_context


def create_app():
    app = Flask(__name__)

    @app.get("/")
    def index():
        return {"example": "python-flask", "mode": "framework", "protocol": "wsgi"}

    @app.get("/items/<int:item_id>")
    def get_item(item_id):
        return {"id": item_id}

    @app.post("/echo")
    def echo():
        payload = request.get_json(silent=True)
        if payload is None:
            return {"error": "request body must be JSON"}, 400
        return {
            "method": request.method,
            "path": request.path,
            "query": request.args.to_dict(),
            "body": payload,
        }

    @app.get("/stream")
    def stream():
        def events():
            for seq in range(3):
                yield f"data: {json.dumps({'seq': seq})}\n\n"
                time.sleep(0.2)

        return Response(stream_with_context(events()), mimetype="text/event-stream")

    return app


# 工厂模式必须在模块顶层实例化并赋值给 app，平台按 app:app 导入
app = create_app()


if __name__ == "__main__":
    # 仅用于本地调试；平台导入模块时不会执行
    app.run(host="0.0.0.0", port=int(os.getenv("PORT", "3000")))
