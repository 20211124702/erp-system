from fastapi import APIRouter, HTTPException, BackgroundTasks
from pydantic import BaseModel
from typing import List, Optional
import pandas as pd
from datetime import datetime, timedelta

from app.services.forecast_service import ForecastService
from app.core.logger import logger

router = APIRouter()
forecast_service = ForecastService()


class SalesForecastRequest(BaseModel):
    product_id: Optional[int] = None
    category_id: Optional[int] = None
    forecast_days: int = 30
    historical_days: int = 365


class SalesForecastResponse(BaseModel):
    dates: List[str]
    predictions: List[float]
    lower_bound: List[float]
    upper_bound: List[float]
    confidence: float


class DemandForecastRequest(BaseModel):
    material_id: int
    warehouse_id: Optional[int] = None
    forecast_days: int = 30


@router.post("/sales", response_model=SalesForecastResponse)
async def sales_forecast(request: SalesForecastRequest):
    """
    销售预测
    
    基于历史销售数据，使用Prophet和XGBoost模型预测未来销售趋势
    """
    try:
        logger.info(f"Sales forecast request: {request}")
        
        result = await forecast_service.predict_sales(
            product_id=request.product_id,
            category_id=request.category_id,
            forecast_days=request.forecast_days,
            historical_days=request.historical_days
        )
        
        return SalesForecastResponse(
            dates=result["dates"],
            predictions=result["predictions"],
            lower_bound=result["lower_bound"],
            upper_bound=result["upper_bound"],
            confidence=result["confidence"]
        )
    except Exception as e:
        logger.error(f"Sales forecast error: {str(e)}")
        raise HTTPException(status_code=500, detail=f"预测失败: {str(e)}")


@router.post("/demand")
async def demand_forecast(request: DemandForecastRequest):
    """
    需求预测
    
    预测物料需求，用于库存管理和采购计划
    """
    try:
        logger.info(f"Demand forecast request: {request}")
        
        result = await forecast_service.predict_demand(
            material_id=request.material_id,
            warehouse_id=request.warehouse_id,
            forecast_days=request.forecast_days
        )
        
        return result
    except Exception as e:
        logger.error(f"Demand forecast error: {str(e)}")
        raise HTTPException(status_code=500, detail=f"预测失败: {str(e)}")


@router.post("/churn")
async def customer_churn_prediction(customer_ids: List[int]):
    """
    客户流失预测
    
    预测客户流失风险，识别高风险客户
    """
    try:
        logger.info(f"Churn prediction request for {len(customer_ids)} customers")
        
        result = await forecast_service.predict_churn(customer_ids)
        
        return {
            "predictions": result,
            "total": len(customer_ids),
            "high_risk_count": len([r for r in result if r["risk_level"] == "high"])
        }
    except Exception as e:
        logger.error(f"Churn prediction error: {str(e)}")
        raise HTTPException(status_code=500, detail=f"预测失败: {str(e)}")


@router.get("/models")
async def list_forecast_models():
    """获取可用的预测模型列表"""
    return {
        "models": [
            {
                "id": "prophet",
                "name": "Prophet",
                "description": "Facebook Prophet时间序列预测模型",
                "use_case": "销售预测、需求预测"
            },
            {
                "id": "xgboost",
                "name": "XGBoost",
                "description": "梯度提升决策树模型",
                "use_case": "客户流失预测、分类任务"
            },
            {
                "id": "lstm",
                "name": "LSTM",
                "description": "长短期记忆神经网络",
                "use_case": "复杂时间序列预测"
            }
        ]
    }
