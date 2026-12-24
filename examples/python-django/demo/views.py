import asyncio
import json
import logging

from django.http import JsonResponse, StreamingHttpResponse
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_GET, require_POST

probe_logger = logging.getLogger("esa_log_probe")
probe_logger.setLevel(logging.DEBUG)


@require_GET
def index(request):
    log_probe = request.GET.get("log_probe")
    if log_probe is not None:
        print(f"[log-probe] INFO django probe={log_probe}", flush=True)
        probe_logger.warning("[log-probe] WARNING django probe=%s", log_probe)
        print(
            f"[log-probe] MULTILINE django line1 probe={log_probe}\n"
            f"[log-probe] MULTILINE django line2 probe={log_probe}",
            flush=True,
        )
        if log_probe == "error":
            try:
                raise RuntimeError(f"[log-probe] ERROR django probe={log_probe}")
            except RuntimeError:
                probe_logger.exception("[log-probe] EXC django probe=%s", log_probe)
    return JsonResponse({"example": "python-django", "mode": "framework", "protocol": "asgi"})


@require_GET
def get_item(request, item_id):
    return JsonResponse({"id": item_id})


@csrf_exempt
@require_POST
def echo(request):
    try:
        payload = json.loads(request.body)
    except json.JSONDecodeError:
        return JsonResponse({"error": "request body must be JSON"}, status=400)
    return JsonResponse(
        {
            "method": request.method,
            "path": request.path,
            "query": request.GET.dict(),
            "body": payload,
        }
    )


@require_GET
def stream(request):
    async def events():
        for seq in range(3):
            yield f"data: {json.dumps({'seq': seq})}\n\n"
            await asyncio.sleep(0.2)

    return StreamingHttpResponse(events(), content_type="text/event-stream")
