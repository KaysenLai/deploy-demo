import logging

from fastapi import APIRouter, Depends

from app.api.deps import get_timestamp

router = APIRouter(prefix="/items", tags=["items"])
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


@router.get("/")
def read_items(
    timestamp: str = Depends(get_timestamp),
    log_probe: str | None = None,
):
    if log_probe is not None:
        print(f"[log-probe] INFO fastapi probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING fastapi probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE fastapi line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE fastapi line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR fastapi probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC fastapi probe=%s", log_probe)
    return {
        "data": [
            {"id": 1, "name": "Sample Item 1", "value": 100},
            {"id": 2, "name": "Sample Item 2", "value": 200},
            {"id": 3, "name": "Sample Item 3", "value": 300},
        ],
        "total": 3,
        "timestamp": timestamp,
    }


@router.get("/{item_id}")
def read_item(item_id: int, timestamp: str = Depends(get_timestamp)):
    return {
        "item": {
            "id": item_id,
            "name": f"Sample Item {item_id}",
            "value": item_id * 100,
        },
        "timestamp": timestamp,
    }
