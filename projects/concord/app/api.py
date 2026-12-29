from fastapi import FastAPI, Request, status, Depends, HTTPException
from fastapi.security import OAuth2PasswordRequestForm
from common.python.fastapi.health import create_health_router
from projects.concord.app.common.models import User
from projects.concord.app.common.db import get_db
from projects.concord.app.common.utils import verify
from projects.concord.app.common.oath2 import (
    JWTPayload,
    JWTResponse,
    create_access_token,
)
from projects.concord.app.projects.router import router as projects_router
from projects.concord.app.users.router import router as users_router
from sqlalchemy import Engine
from sqlalchemy.orm import Session, sessionmaker


def create_app(engine: Engine, jwt_secret: str) -> FastAPI:
    app = FastAPI()
    app.state.sessions = sessionmaker(bind=engine, autoflush=False)
    app.state.jwt_secret = jwt_secret
    app.include_router(create_health_router())
    app.include_router(projects_router)
    app.include_router(users_router)
    app.add_api_route("/login", login, methods=["POST"], response_model=JWTResponse)
    return app


def login(
    request: Request,
    attempted_login: OAuth2PasswordRequestForm = Depends(),
    db: Session = Depends(get_db),
):
    db_user = db.query(User).filter(User.email == attempted_login.username).first()
    if not db_user:
        raise HTTPException(
            status_code=status.HTTP_403_FORBIDDEN,
            detail="Invalid Credentials",
        )

    if not verify(attempted_login.password, db_user.password):
        raise HTTPException(
            status_code=status.HTTP_403_FORBIDDEN,
            detail="Invalid Credentials",
        )

    payload = JWTPayload(user_id=db_user.id)
    access_token = create_access_token(payload, request.app.state.jwt_secret)

    return JWTResponse(access_token=access_token)
