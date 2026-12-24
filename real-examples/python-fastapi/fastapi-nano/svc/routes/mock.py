from __future__ import annotations

import asyncio
import logging

from fastapi import APIRouter, HTTPException
from pydantic import BaseModel

router = APIRouter(tags=["mock"])
probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)

MOCK_ITEMS = [
    {"id": 1, "name": "mock-item-1"},
    {"id": 2, "name": "mock-item-2"},
    {"id": 3, "name": "mock-item-3"},
]


class MockItem(BaseModel):
    id: int
    name: str


class MockSyncResponse(BaseModel):
    mock: str
    mode: str
    framework: str
    items: list[MockItem]


class MockTask(BaseModel):
    id: int
    status: str


class MockAsyncResponse(BaseModel):
    mock: str
    mode: str
    framework: str
    task: MockTask


class MockItemResponse(BaseModel):
    mock: str
    mode: str
    framework: str
    item: MockItem


@router.get("/mock/sync", response_model=MockSyncResponse)
def mock_sync(log_probe: str | None = None) -> MockSyncResponse:
    """Synchronous mock endpoint executed in FastAPI's threadpool."""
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
    return MockSyncResponse(
        mock="ok",
        mode="sync",
        framework="fastapi",
        items=[MockItem(**item) for item in MOCK_ITEMS],
    )


@router.get("/mock/async", response_model=MockAsyncResponse)
async def mock_async() -> MockAsyncResponse:
    """Asynchronous mock endpoint executed on the event loop."""
    await asyncio.sleep(0)
    return MockAsyncResponse(
        mock="ok",
        mode="async",
        framework="fastapi",
        task=MockTask(id=1, status="done"),
    )


@router.get("/mock/items/{item_id}", response_model=MockItemResponse)
def mock_item(item_id: int) -> MockItemResponse:
    """Synchronous mock endpoint resolving a path parameter."""
    for item in MOCK_ITEMS:
        if item["id"] == item_id:
            return MockItemResponse(
                mock="ok",
                mode="sync",
                framework="fastapi",
                item=MockItem(**item),
            )
    raise HTTPException(status_code=404, detail="Mock item not found")
