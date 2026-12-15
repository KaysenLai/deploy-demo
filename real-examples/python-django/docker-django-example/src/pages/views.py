import os
import platform

from django import get_version
from django.conf import settings
from django.shortcuts import render


def home(request):
    context = {
        "debug": settings.DEBUG,
        "django_ver": get_version(),
        "python_ver": os.environ.get("PYTHON_VERSION", platform.python_version()),
    }

    return render(request, "pages/home.html", context)
