import contextlib
import logging

from sqlalchemy.ext.asyncio import AsyncSession, async_scoped_session
from starlette.applications import Starlette
from starlette.middleware.base import BaseHTTPMiddleware
from starlette.requests import Request

from apps.core.configs import Base
from apps.core.error_handlers import get_error_handlers
from apps.core.middlewares import build_middlewares
from apps.core.routes import get_routes
from apps.extensions.oauth2 import create_oauth2

from .login_manager import create_login_manager, get_middleware
from .secure import secure_headers
from .template import templates

logger = logging.getLogger("uvicorn.error")


def create_application(
    config: Base,
    db_session: async_scoped_session = None,
) -> Starlette:
    """
    Create the Starlette application with the desired configuration.

    Database engine/session creation, SQLAdmin, queue worker and admin bootstrap
    are intentionally disabled: this offline sample starts without any database,
    Redis, SMTP, S3 or OAuth connection. ``db_session`` is kept only as an
    optional injection point for tests that provide their own session.

    :param config: Configuration
    :param db_session: optional session injected by tests
    :return: a ready to use Starlette instance
    """
    # Session auth (anonymous when no session cookie, no DB user lookup)
    login_manager = create_login_manager(config.SECRET_KEY)

    # middlewares
    middleware = build_middlewares(config)
    middleware.append(get_middleware(login_manager))

    async def startup():
        login_manager.set_user_loader(user_loader)
        # No Redis/Celery/queue connection is created.
        app.state.saq_queue = None

    async def shutdown():
        pass

    @contextlib.asynccontextmanager
    async def lifespan(app):
        """docs: https://www.starlette.io/lifespan/"""
        await startup()
        yield
        await shutdown()

    app = Starlette(
        debug=config.DEBUG,
        middleware=middleware,
        routes=get_routes(config),
        lifespan=lifespan,
    )

    # Application states
    app.state.config = config
    app.state.login_manager = login_manager
    app.state.oauth2 = create_oauth2(config)
    app.state.db_session = db_session

    # SQLAdmin requires a live SQLAlchemy engine, so it is not registered.

    # Error handlers
    app.exception_handlers.update(get_error_handlers())

    class CustomMiddleware(BaseHTTPMiddleware):
        async def dispatch(self, request, call_next):
            try:
                # DB Session (None when no database is configured)
                request.state.db = app.state.db_session() if app.state.db_session is not None else None

                # Process the request
                response = await call_next(request)

                # close DB Session when one was injected
                if request.state.db is not None:
                    await request.state.db.close()

            except Exception as exc:
                logger.exception(exc)
                response = templates.TemplateResponse(
                    request,
                    "errors/default.html",
                    status_code=500,
                )
                await secure_headers.set_headers_async(response)
                return response
            else:
                assert response is not None
                await secure_headers.set_headers_async(response)
                return response

    # Request state setup middleware
    app.add_middleware(CustomMiddleware)

    return app


async def user_loader(request: Request, user_id: int):
    """No database lookup: every request is anonymous in offline mode."""
    return None
