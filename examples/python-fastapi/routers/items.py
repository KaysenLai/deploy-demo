import time

from fastapi import APIRouter

router = APIRouter(prefix="/items")


@router.get("/{item_id}")
async def get_item(item_id: int):
    return {"id": item_id}


# 含阻塞调用的接口用普通 def，FastAPI 会放到线程池执行，不会卡住事件循环
@router.get("/{item_id}/slow")
def get_item_slow(item_id: int):
    time.sleep(0.5)
    return {"id": item_id, "slow": True}
