import shutil
from pathlib import Path

from .settings import *  # noqa: F401,F403
from .settings import BASE_DIR

ALLOWED_HOSTS = ["*"]

_seed = Path(BASE_DIR) / "db.sqlite3"
_target = Path("/tmp/db.sqlite3")
if _seed.exists() and not _target.exists():
    shutil.copyfile(_seed, _target)

DATABASES = {
    "default": {
        "ENGINE": "django.db.backends.sqlite3",
        "NAME": str(_target),
    }
}
