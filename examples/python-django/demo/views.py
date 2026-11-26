import asyncio
import json

from django.http import JsonResponse, StreamingHttpResponse
from django.views.decorators.csrf import csrf_exempt
from django.views.decorators.http import require_GET, require_POST


@require_GET
def index(request):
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
