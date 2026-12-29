from pathlib import Path

from pydantic import Field
from pydantic_settings import BaseSettings, SettingsConfigDict


class DatabaseSettings(BaseSettings):
    database_url: str = Field(validation_alias="DATABASE_URL", min_length=1)

    model_config = SettingsConfigDict(env_file=Path.home() / ".env", extra="ignore")


class Settings(DatabaseSettings):
    jwt_secret: str = Field(validation_alias="CONCORD_JWT_SECRET", min_length=1)
