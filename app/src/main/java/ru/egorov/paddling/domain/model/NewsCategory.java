package ru.egorov.paddling.domain.model;

public enum NewsCategory {
    COMPETITIONS("competitions"),
    GEAR("gear"),
    WATER_LEVELS("water_levels"),
    ROUTES("routes"),
    GENERAL("general");

    private final String value;

    NewsCategory(String value) {
        this.value = value;
    }

    public String getValue() {
        return value;
    }
}
