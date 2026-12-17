from django.contrib import admin
from django.urls import path

from demo import views

urlpatterns = [
    path("", views.index),
    path("items/<int:item_id>", views.get_item),
    path("echo", views.echo),
    path("stream", views.stream),
    path("admin/", admin.site.urls),
]
