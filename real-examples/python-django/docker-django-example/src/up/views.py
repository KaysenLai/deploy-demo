from django.http import HttpResponse


def index(request):
    return HttpResponse("")


def databases(request):
    """Database/Redis checks are mocked: the demo runs without any DB or Redis."""
    return HttpResponse("ok")
