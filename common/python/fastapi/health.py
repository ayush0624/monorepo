"""Typed liveness endpoint shared by FastAPI applications."""

from collections.abc import Awaitable
from typing import Literal, Protocol

from fastapi import APIRouter, Depends
from pydantic import BaseModel


class HealthCheck(Protocol):
    """A sync or async check that raises HTTPException if the app is unhealthy."""

    def __call__(self) -> None | Awaitable[None]: ...


class PingResponse(BaseModel):
    message: Literal["pong"]


async def ping() -> PingResponse:
    return PingResponse(message="pong")


def create_health_router(*, check: HealthCheck | None = None) -> APIRouter:
    """Run the optional health check before responding to each /ping request."""
    router = APIRouter()
    router.add_api_route(
        "/ping",
        ping,
        methods=["GET"],
        dependencies=[Depends(check)] if check is not None else [],
    )
    return router
