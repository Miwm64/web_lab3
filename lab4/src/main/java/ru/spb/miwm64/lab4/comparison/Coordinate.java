package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;
import java.util.ArrayList;
import java.util.List;

public record Coordinate(int x, BigDecimal y) {
    static List<Coordinate> grid() {
        var points = new ArrayList<Coordinate>(189);
        for (int x = -5; x <= 3; x++) {
            for (int step = -10; step <= 10; step++) {
                points.add(new Coordinate(x, BigDecimal.valueOf(3L * step, 1)));
            }
        }
        return points;
    }
}
