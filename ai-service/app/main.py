from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from contextlib import asynccontextmanager

from app.api.v1 import forecast, nlp, cv, recommendation, anomaly
from app.core.config import settings
from app.core.logger import logger


@asynccontextmanager
async def lifespan(app: FastAPI):
    """应用生命周期管理"""
    # 启动时执行
    logger.info("AI Service starting...")
    yield
    # 关闭时执行
    logger.info("AI Service shutting down...")


app = FastAPI(
    title=settings.PROJECT_NAME,
    description="ERP AI Service - 提供智能预测、NLP、计算机视觉等AI能力",
    version=settings.VERSION,
    lifespan=lifespan
)

# CORS配置
app.add_middleware(
    CORSMiddleware,
    allow_origins=settings.ALLOWED_HOSTS,
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# 注册路由
app.include_router(forecast.router, prefix="/api/v1/ai/forecast", tags=["预测分析"])
app.include_router(nlp.router, prefix="/api/v1/ai/nlp", tags=["自然语言处理"])
app.include_router(cv.router, prefix="/api/v1/ai/cv", tags=["计算机视觉"])
app.include_router(recommendation.router, prefix="/api/v1/ai/recommend", tags=["推荐系统"])
app.include_router(anomaly.router, prefix="/api/v1/ai/anomaly", tags=["异常检测"])


@app.get("/")
async def root():
    return {
        "message": "ERP AI Service",
        "version": settings.VERSION,
        "docs": "/docs"
    }


@app.get("/health")
async def health_check():
    return {"status": "healthy"}


if __name__ == "__main__":
    import uvicorn
    uvicorn.run(
        "app.main:app",
        host=settings.HOST,
        port=settings.PORT,
        reload=settings.DEBUG
    )
