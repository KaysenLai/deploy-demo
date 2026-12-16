from functools import lru_cache

from pydantic import BaseModel


class Settings(BaseModel):
    """硬编码的 mock 配置，不读取任何环境变量或 .env 文件。"""

    api_username: str = "ubuntu"
    api_password: str = "debian"
    api_secret_key: str = "09d25e094faa6ca2556c818166b7a9563b93f7099f6f0f4caa6cf63b88e8d3e7"
    api_algorithm: str = "HS256"
    api_access_token_expire_minutes: int = 30


@lru_cache
def get_settings() -> Settings:
    return Settings()
