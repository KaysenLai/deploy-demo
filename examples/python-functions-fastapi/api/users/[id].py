# api/users/[id].py → /api/users/:id
from fastapi import FastAPI, Request

app = FastAPI()


# 路径原样透传，由 FastAPI 解析 {id}；平台同时把 id 注入了 query
@app.get("/api/users/{id}")
async def get_user(id: int, request: Request):
    return {"id": id, "query_id": request.query_params.get("id")}
