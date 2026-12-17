import typing as t
from string import ascii_uppercase
from starlette.config import Config

# Load the `env` file
env_config = Config('.env')


def handled_value_error(
    name: str, default: t.Optional[t.Any] = None,
    cast: type = None, allow_empty: bool = False
) -> t.Any:
    """
    Get an Env variable value

    :param name: variable name
    :param default: default value
    :param cast: type caster
    :param allow_empty: if the variable is found, allow empty string value
    :return: variable value
    """
    try:
        value = env_config(name, cast=cast, default=default)
        if allow_empty:
            return value or default
        else:
            return value
    except ValueError:
        return default


class Base:
    DEBUG = False
    TESTING = False
    SECRET_KEY = env_config(
        "SECRET_KEY", default="local-dev-only-secret-change-me"
    )

    # Database connections are intentionally disabled for this offline sample.
    # No DATABASE_URL / SQLAlchemy engine is created at startup.

    # Redis (optional queue worker configuration, not connected at startup)
    REDIS_HOST = env_config('REDIS_HOST', default='127.0.0.1') or '127.0.0.1'
    REDIS_PORT = handled_value_error('REDIS_PORT', cast=int, default=6379)
    REDIS_USER = env_config('REDIS_USER', default='') or ''
    REDIS_PASS = env_config('REDIS_PASS', default='')
    REDIS_DB_ARQ = handled_value_error('REDIS_DB_ARQ', cast=int, default=0)

    # SMTP (optional worker configuration, not connected at startup)
    SMTP_HOST = handled_value_error('SMTP_HOST', cast=str, default='localhost')
    SMTP_PORT = handled_value_error('SMTP_PORT', cast=int, default=25)
    SMTP_USER = env_config('SMTP_USER', default='')
    SMTP_PASS = env_config('SMTP_PASS', default='')
    SMTP_SSL = handled_value_error('SMTP_SSL', cast=bool, default=False)
    SMTP_START_SSL = handled_value_error('SMTP_START_SSL', cast=bool, default=False)

    # OAuth 2 (disabled when client id/secret are absent)
    GITHUB_CLIENT_ID = env_config('GITHUB_CLIENT_ID', default=None)
    GITHUB_CLIENT_SECRET = env_config('GITHUB_CLIENT_SECRET', default=None)
    GOOGLE_CLIENT_ID = env_config('GOOGLE_CLIENT_ID', default=None)
    GOOGLE_CLIENT_SECRET = env_config('GOOGLE_CLIENT_SECRET', default=None)

    def get(self, key: str, default: t.Any = None):
        return getattr(self, key, default)

    def dict(self) -> dict:
        result = {}
        for prop_meth in dir(self):
            if prop_meth[0] in ascii_uppercase:
                value = getattr(self, prop_meth)
                result[prop_meth] = value
        return result


class Development(Base):
    """Configuration for development"""
    DEBUG = True


class Production(Base):
    """Live configuration"""
    pass


class Testing(Base):
    """Configuration for testing"""
    DEBUG = True
    TESTING = True


if env_config('ENV', default='prod') in ['DEV', 'dev', 'Development']:
    configs = Development()
else:
    configs = Production()
