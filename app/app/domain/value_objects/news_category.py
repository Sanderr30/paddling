from __future__ import annotations
from enum import Enum


class NewsCategory(str, Enum):
    COMPETITIONS = "competitions"
    GEAR = "gear"
    WATER_LEVELS = "water_levels"
    ROUTES = "routes"
    GENERAL = "general"
