from collections import deque
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field
from threading import Lock
from statistics import mean, median, stdev
from typing import Optional

app = FastAPI(title="Python EDA Engine")

class TelemetryPayload(BaseModel):
    metric_name: str = Field(..., example="cpu_usage")
    value: Optional[float] = Field(None, example=45.5)
    timestamp: str = Field(..., example="2026-06-01T10:00:00Z")

class AnalyticsResponse(BaseModel):
    metric_name: str
    value: float
    mean: float
    median: float
    std_dev: float
    z_score: float
    anomaly: bool

class RollingStats:
    def __init__(self, window_size: int = 100):
        self.values = deque(maxlen=window_size)
        self.lock = Lock()

    def add(self, value: float) -> None:
        with self.lock:
            self.values.append(value)

    def snapshot(self) -> list[float]:
        with self.lock:
            return list(self.values)

    def median_or_default(self, fallback: float = 0.0) -> float:
        values = self.snapshot()
        if not values:
            return fallback
        return median(values)

stats = RollingStats(window_size=100)

@app.get("/health")
def health():
    return {"status": "ok"}

@app.post("/analyze", response_model=AnalyticsResponse)
def analyze(payload: TelemetryPayload):
    if payload.metric_name.strip() == "":
        raise HTTPException(status_code=400, detail="metric_name is required")
    if payload.timestamp.strip() == "":
        raise HTTPException(status_code=400, detail="timestamp is required")

    current_values = stats.snapshot()
    if payload.value is None:
        fallback = stats.median_or_default(0.0)
        payload.value = fallback

    stats.add(payload.value)
    current_values = stats.snapshot()

    if len(current_values) == 1:
        current_mean = current_values[0]
        current_median = current_values[0]
        current_std_dev = 0.0
        z_score = 0.0
    else:
        current_mean = mean(current_values)
        current_median = median(current_values)
        current_std_dev = stdev(current_values)
        z_score = abs((payload.value - current_mean) / current_std_dev) if current_std_dev > 0 else 0.0

    return AnalyticsResponse(
        metric_name=payload.metric_name,
        value=payload.value,
        mean=round(current_mean, 4),
        median=round(current_median, 4),
        std_dev=round(current_std_dev, 4),
        z_score=round(z_score, 4),
        anomaly=z_score > 3.0,
    )
