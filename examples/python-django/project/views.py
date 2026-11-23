import json

from django.http import JsonResponse
from django.views.decorators.http import require_GET, require_POST

from . import GREETING, SAFE_HEADERS, identity


def no_store(payload: dict, status: int = 200) -> JsonResponse:
    response = JsonResponse(
        payload, status=status, json_dumps_params={"separators": (",", ":")}
    )
    response["Cache-Control"] = "no-store"
    return response


def request_info(request) -> dict:
    scope = getattr(request, "scope", {})
    query = (
        scope["query_string"].decode("latin-1")
        if "query_string" in scope else request.META.get("QUERY_STRING", "")
    )
    raw_path = scope.get("raw_path")
    raw_uri = (
        raw_path.decode("latin-1") + ("?" + query if query else "")
        if raw_path is not None else (
            request.META.get("RAW_URI") or request.META.get("REQUEST_URI")
            or request.get_full_path()
        )
    )
    return {
        "method": request.method,
        "path": request.path,
        "query": query,
        "raw_uri": raw_uri,
        "headers": {
            name: request.headers[name]
            for name in SAFE_HEADERS if name in request.headers
        },
    }


def reject_constant(value: str):
    raise ValueError(f"Invalid JSON constant: {value}")


@require_GET
def healthz(request) -> JsonResponse:
    return no_store({"status": "ok"})


@require_GET
def hello(request) -> JsonResponse:
    return no_store({**identity(), "greeting": GREETING})


@require_POST
def echo(request) -> JsonResponse:
    try:
        received = json.loads(request.body, parse_constant=reject_constant)
    except (ValueError, UnicodeError):
        return no_store({"error": "Invalid JSON"}, 400)
    return no_store({
        **identity(), "received": received, "request": request_info(request),
    })
