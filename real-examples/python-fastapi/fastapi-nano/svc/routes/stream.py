from __future__ import annotations

import asyncio
from collections.abc import AsyncIterator

from fastapi import APIRouter
from fastapi.responses import StreamingResponse

router = APIRouter()


def _parse_int(value: str | None, default: int, minimum: int, maximum: int) -> int:
    """Parse an integer query parameter; fall back to default on invalid input and clamp to range."""
    if value is None:
        parsed = default
    else:
        try:
            parsed = int(value)
        except (TypeError, ValueError):
            parsed = default
    return max(minimum, min(maximum, parsed))


@router.get("/stream")
async def stream(
    chunks: str | None = None,
    delay_ms: str | None = None,
) -> StreamingResponse:
    """Server-Sent Events stream emitting `chunks` events paced by `delay_ms`."""
    total = _parse_int(chunks, default=5, minimum=1, maximum=20)
    delay = _parse_int(delay_ms, default=250, minimum=0, maximum=1000)

    async def event_generator() -> AsyncIterator[str]:
        for index in range(1, total + 1):
            yield f'data: {{"index":{index},"total":{total}}}\n\n'
            if index < total:
                await asyncio.sleep(delay / 1000)

    return StreamingResponse(
        event_generator(),
        media_type="text/event-stream",
        headers={
            "Cache-Control": "no-cache",
            "X-Accel-Buffering": "no",
        },
    )
