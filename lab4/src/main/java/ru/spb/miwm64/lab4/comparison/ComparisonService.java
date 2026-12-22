package ru.spb.miwm64.lab4.comparison;

import org.springframework.stereotype.Service;

@Service
public class ComparisonService {
    private final AreaClient areas;
    private final ReportRepository reports;

    public ComparisonService(AreaClient areas, ReportRepository reports) {
        this.areas = areas;
        this.reports = reports;
    }

    public long compare(long userId, ComparisonForm form) {
        var points = Coordinate.grid();
        var evaluations = areas.evaluate(form, points);
        return reports.save(userId, Comparison.from(form.radius(), points, evaluations));
    }
}
