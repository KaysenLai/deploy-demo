# 以 _ 开头：共享模块，打包但不生成路由
USERS = {
    "1": {"id": "1", "name": "alice"},
    "2": {"id": "2", "name": "bob"},
}

ORDERS = [
    {"id": "o-1", "user_id": "1", "amount": 42},
    {"id": "o-2", "user_id": "2", "amount": 7},
]


def current_user():
    return USERS["1"]
