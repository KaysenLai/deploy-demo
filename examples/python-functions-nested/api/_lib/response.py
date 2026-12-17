# _lib/ 目录整体不生成路由
import json


def json_bytes(data):
    return json.dumps(data, ensure_ascii=False).encode()


def json_headers(body):
    return [
        ("Content-Type", "application/json"),
        ("Content-Length", str(len(body))),
    ]
