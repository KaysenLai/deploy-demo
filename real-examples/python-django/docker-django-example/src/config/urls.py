"""
URL configuration for hello project.

The `urlpatterns` list routes URLs to views. For more information please see:
    https://docs.djangoproject.com/en/6.1/topics/http/urls/
Examples:
Function views
    1. Add an import:  from my_app import views
    2. Add a URL to urlpatterns:  path('', views.home, name='home')
Class-based views
    1. Add an import:  from other_app.views import Home
    2. Add a URL to urlpatterns:  path('', Home.as_view(), name='home')
Including another URLconf
    1. Import the include() function: from django.urls import include, path
    2. Add a URL to urlpatterns:  path('blog/', include('blog.urls'))
"""

from django.contrib import admin
from django.urls import include, path

from . import mock_views

urlpatterns = [
    path("mock/sync", mock_views.mock_sync, name="mock-sync"),
    path("mock/sync/", mock_views.mock_sync),
    path("mock/async", mock_views.mock_async, name="mock-async"),
    path("mock/async/", mock_views.mock_async),
    path("mock/items/<int:pk>", mock_views.mock_item, name="mock-item"),
    path("mock/items/<int:pk>/", mock_views.mock_item),
    path("up/", include("up.urls")),
    path("", include("pages.urls")),
    path("admin/", admin.site.urls),
]
