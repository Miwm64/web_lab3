package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;
import java.util.List;
import java.util.stream.IntStream;

record Comparison(AreaClient.Version a, AreaClient.Version b, BigDecimal radius, List<Point> points) {
    static Comparison from(BigDecimal radius, List<Coordinate> grid, List<AreaClient.Evaluation> evaluations) {
        var a = evaluations.get(0);
        var b = evaluations.get(1);
        var points = IntStream.range(0, grid.size())
                .mapToObj(i -> new Point(grid.get(i), a.hits().get(i), b.hits().get(i)))
                .toList();
        return new Comparison(a.version(), b.version(), radius, points);
    }

    record Point(Coordinate coordinate, boolean hitA, boolean hitB) {
    }
}
