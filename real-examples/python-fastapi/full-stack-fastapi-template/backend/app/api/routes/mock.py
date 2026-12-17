from __future__ import annotations

import asyncio

from fastapi import APIRouter, HTTPException
from pydantic import BaseModel

router = APIRouter(tags=["mock"])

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
def mock_sync() -> MockSyncResponse:
    """Synchronous mock endpoint executed in FastAPI's threadpool."""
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
