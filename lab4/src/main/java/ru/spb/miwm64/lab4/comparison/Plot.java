package ru.spb.miwm64.lab4.comparison;

public record Plot(double left, double top, double right, double bottom, double unit,
                   String transformA, String transformB) {
    static Plot of(ReportRepository.Summary report) {
        double radius = report.radius().doubleValue();
        // The farthest point on the base outline is the rectangle corner at (R, -R/2).
        double reach = Math.hypot(radius, radius / 2);
        var a = report.a();
        var b = report.b();
        double left = Math.min(-5, Math.min(a.x(), b.x()) - reach);
        double right = Math.max(3, Math.max(a.x(), b.x()) + reach);
        double top = Math.min(-3, -Math.max(a.y(), b.y()) - reach);
        double bottom = Math.max(3, -Math.min(a.y(), b.y()) + reach);
        double span = Math.max(right - left, bottom - top);
        double margin = span * 0.08;
        return new Plot(left - margin, top - margin, right + margin, bottom + margin, span / 100,
                a.svg(radius), b.svg(radius));
    }

    public String viewBox() {
        return left + " " + top + " " + (right - left) + " " + (bottom - top);
    }

    public double gridStep() {
        return Math.pow(10, Math.ceil(Math.log10(unit * 5)));
    }
}
