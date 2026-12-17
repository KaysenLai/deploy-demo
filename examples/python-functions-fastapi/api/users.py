# api/users.py → /api/users
from fastapi import FastAPI

app = FastAPI()

USERS = [{"id": 1, "name": "alice"}, {"id": 2, "name": "bob"}]


# 平台不剥离前缀，框架内路由要写完整路径
@app.get("/api/users")
async def list_users():
    return USERS


@app.post("/api/users", status_code=201)
async def create_user(user: dict):
    return {"id": len(USERS) + 1, **user}
