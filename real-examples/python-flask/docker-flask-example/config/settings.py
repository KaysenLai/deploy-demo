import os


def _bool_env(name, default=False):
    value = os.getenv(name)
    if value is None:
        return default
    return value.strip().lower() in {"1", "true", "yes", "on"}


SECRET_KEY = os.getenv("SECRET_KEY", "local-dev-secret-not-for-production")
DEBUG = _bool_env("FLASK_DEBUG", False)

SERVER_NAME = os.getenv(
    "SERVER_NAME", f"localhost:{os.getenv('PORT', '8000')}"
)
