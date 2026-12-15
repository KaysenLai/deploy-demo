from django.contrib import admin
from django.urls import path, include

from . import mock_views

urlpatterns = [
    path("mock/sync", mock_views.mock_sync, name="mock-sync"),
    path("mock/sync/", mock_views.mock_sync),
    path("mock/async", mock_views.mock_async, name="mock-async"),
    path("mock/async/", mock_views.mock_async),
    path("mock/items/<int:pk>", mock_views.mock_item, name="mock-item"),
    path("mock/items/<int:pk>/", mock_views.mock_item),
    path("admin/", admin.site.urls),
    path("accounts/", include("allauth.urls")),
    path("", include("pages.urls")),
]
