"""
URL configuration for locallibrary project.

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
from django.urls import path

# Use include() to add URLS from the catalog application and authentication system
from django.urls import include


urlpatterns = [
    path('admin/', admin.site.urls),
]


# Public mock endpoints (no login, no database), sync + async Django views
from locallibrary import mock_views

urlpatterns += [
    path('mock/sync', mock_views.mock_sync, name='mock-sync'),
    path('mock/sync/', mock_views.mock_sync),
    path('mock/async', mock_views.mock_async, name='mock-async'),
    path('mock/async/', mock_views.mock_async),
    path('mock/items/<int:pk>', mock_views.mock_item, name='mock-item'),
    path('mock/items/<int:pk>/', mock_views.mock_item),
]


urlpatterns += [
    path('catalog/', include('catalog.urls')),
]


# Streaming SSE endpoint (no trailing slash, no login required)
from catalog import views as catalog_views

urlpatterns += [
    path('stream', catalog_views.stream, name='stream'),
]


# Use static() to add url mapping to serve static files during development (only)
from django.conf import settings
from django.conf.urls.static import static


urlpatterns+= static(settings.STATIC_URL, document_root=settings.STATIC_ROOT)


# Add URL maps to redirect the base URL to our application
from django.views.generic import RedirectView
urlpatterns += [
    path('', RedirectView.as_view(url='/catalog/', permanent=True)),
]



# Add Django site authentication urls (for login, logout, password management)
urlpatterns += [
    path('accounts/', include('django.contrib.auth.urls')),
]
