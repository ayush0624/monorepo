from jose import jwt, JWTError
from datetime import datetime, timedelta, timezone
from pydantic import BaseModel, ValidationError
from fastapi import Request, Depends, status, HTTPException
from fastapi.security import OAuth2PasswordBearer

ALGORITHM = "HS256"
ACCESS_TOKEN_EXPIRE_MINUTES = 30

oath2_scheme = OAuth2PasswordBearer(tokenUrl="login")


class JWTPayload(BaseModel):
    user_id: int


class JWTToken(JWTPayload):
    exp: datetime


class JWTResponse(BaseModel):
    access_token: str
    token_type: str = "bearer"


def create_access_token(payload: JWTPayload, secret: str) -> str:
    expires = datetime.now(timezone.utc) + timedelta(
        minutes=ACCESS_TOKEN_EXPIRE_MINUTES
    )
    token = JWTToken(user_id=payload.user_id, exp=expires)
    return jwt.encode(token.model_dump(), secret, algorithm=ALGORITHM)


class CredentialsException(HTTPException):
    def __init__(self, detail: str = "Could not validate credentials"):
        super().__init__(
            status_code=status.HTTP_401_UNAUTHORIZED,
            detail=detail,
            headers={"WWW-Authenticate": "Bearer"},
        )


def get_current_user_id(request: Request, token: str = Depends(oath2_scheme)) -> int:
    try:
        payload = jwt.decode(
            token, request.app.state.jwt_secret, algorithms=[ALGORITHM]
        )
        jwt_token = JWTToken(**payload)
    except JWTError as e:
        raise CredentialsException(f"Invalid JWT Token: {e}")
    except ValidationError as e:
        raise CredentialsException(f"Malformed Token Payload: {e}")

    return jwt_token.user_id
