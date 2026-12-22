from __future__ import annotations

from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from litestar import Litestar


def create_app() -> Litestar:
    """Create the ASGI Litestar application.

    The full upstream stack (SQLAlchemy/Advanced Alchemy, ``litestar-queues``,
    SMTP email, S3 storage, Vite, auth) is replaced by the offline application
    factory so the sample starts with no database or external-service
    connection. Routes are still assembled with native Litestar controllers and
    handlers.

    Returns:
        Configured ``Litestar`` ASGI application instance.
    """
    from app.server.lightweight import create_offline_app

    return create_offline_app()


# ESA 入口（regionFunction.entry 指向 app），与 Vercel 一样只接受应用对象，不调用工厂函数。
app = create_app()
