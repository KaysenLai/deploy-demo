"""Create SQLite tables for local runs.

Upstream ships alembic.ini but no alembic/versions history, so a fresh
checkout has no way to build the schema. For local smoke runs we create all
tables declared on the SQLAlchemy metadata instead of running migrations.

Usage: .venv/bin/python scripts/init_db.py
"""

import asyncio
import sys
from pathlib import Path

# Allow running as `python scripts/init_db.py` from the project root.
sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

# Importing the model modules registers their tables on Base.metadata.
import apps.apps.account.models  # noqa: F401
import apps.apps.oauth2.models  # noqa: F401
import apps.apps.template.models  # noqa: F401
from apps.core.base.db import Base
from apps.core.configs import configs
from apps.extensions.db import create_db_engine


async def main() -> None:
    engine = create_db_engine(configs.DATABASE_URL)
    async with engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)
    await engine.dispose()
    print(f"tables created on {configs.DATABASE_URL}")


if __name__ == "__main__":
    asyncio.run(main())
