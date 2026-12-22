package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;
import java.time.OffsetDateTime;
import java.util.List;
import java.util.Optional;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import org.springframework.transaction.annotation.Isolation;
import org.springframework.transaction.annotation.Transactional;

@Repository
public class ReportRepository {
    private final JdbcClient jdbc;

    public ReportRepository(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    @Transactional
    public long save(long userId, Comparison comparison) {
        lockUser(userId);

        var a = comparison.a();
        var b = comparison.b();
        long reportId = jdbc.sql("""
                INSERT INTO lab4.reports (user_id, version_a_id, version_b_id, radius,
                    a_offset_x, a_offset_y, a_rotation_radians, b_offset_x, b_offset_y, b_rotation_radians)
                VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
                RETURNING id
                """)
                .params(userId, a.id(), b.id(), comparison.radius(), a.offsetX(), a.offsetY(),
                        a.rotationRadians(), b.offsetX(), b.offsetY(), b.rotationRadians())
                .query(Long.class).single();

        var batch = jdbc.sql("""
                INSERT INTO lab4.report_points (report_id, x, y, hit_a, hit_b)
                VALUES (?, ?, ?, ?, ?)
                """).batch();
        for (var point : comparison.points()) {
            batch.entry(List.of(reportId, point.coordinate().x(), point.coordinate().y(), point.hitA(), point.hitB()));
        }
        batch.update();

        return reportId;
    }

    @Transactional
    public void clear(long userId) {
        lockUser(userId);
        jdbc.sql("DELETE FROM lab4.reports WHERE user_id = ?").param(userId).update();
        jdbc.sql("UPDATE lab4.report_state SET last_cleared_at = clock_timestamp() WHERE user_id = ?")
                .param(userId).update();
    }

    private void lockUser(long userId) {
        jdbc.sql("INSERT INTO lab4.report_state (user_id) VALUES (?) ON CONFLICT DO NOTHING")
                .param(userId).update();
        jdbc.sql("SELECT user_id FROM lab4.report_state WHERE user_id = ? FOR UPDATE")
                .param(userId).query(Long.class).single();
    }

    @Transactional(readOnly = true, isolation = Isolation.REPEATABLE_READ)
    public Optional<SavedReport> find(long userId, long reportId) {
        return jdbc.sql("""
                SELECT r.version_a_id, r.version_b_id, r.radius,
                       r.a_offset_x, r.a_offset_y, r.a_rotation_radians,
                       r.b_offset_x, r.b_offset_y, r.b_rotation_radians,
                       count(*) FILTER (WHERE p.hit_a AND p.hit_b) AS both_hit,
                       count(*) FILTER (WHERE NOT p.hit_a AND NOT p.hit_b) AS both_miss,
                       count(*) FILTER (WHERE NOT p.hit_a AND p.hit_b) AS gained,
                       count(*) FILTER (WHERE p.hit_a AND NOT p.hit_b) AS lost
                FROM lab4.reports r
                JOIN lab4.report_points p ON p.report_id = r.id
                WHERE r.id = ? AND r.user_id = ?
                GROUP BY r.id
                """).params(reportId, userId).query((rs, row) -> new Summary(
                rs.getLong("version_a_id"), rs.getLong("version_b_id"), rs.getBigDecimal("radius"),
                new Transform(rs.getDouble("a_offset_x"), rs.getDouble("a_offset_y"), rs.getDouble("a_rotation_radians")),
                new Transform(rs.getDouble("b_offset_x"), rs.getDouble("b_offset_y"), rs.getDouble("b_rotation_radians")),
                rs.getLong("both_hit"), rs.getLong("both_miss"), rs.getLong("gained"), rs.getLong("lost")
        )).optional().map(summary -> new SavedReport(summary, changedPoints(userId, reportId)));
    }

    @Transactional(readOnly = true, isolation = Isolation.REPEATABLE_READ)
    public Overview overview(long userId) {
        var reports = jdbc.sql("""
                SELECT id, version_a_id, version_b_id, radius, started_at
                FROM lab4.reports
                WHERE user_id = ?
                ORDER BY started_at DESC, id DESC
                """).param(userId).query((rs, row) -> new ReportEntry(
                rs.getLong("id"), rs.getLong("version_a_id"), rs.getLong("version_b_id"),
                rs.getBigDecimal("radius"), rs.getObject("started_at", OffsetDateTime.class)
        )).list();
        var totals = jdbc.sql("""
                SELECT count(*) AS examined,
                       count(*) FILTER (WHERE NOT p.hit_a AND p.hit_b) AS gained,
                       count(*) FILTER (WHERE p.hit_a AND NOT p.hit_b) AS lost
                FROM lab4.reports r
                JOIN lab4.report_points p ON p.report_id = r.id
                WHERE r.user_id = ?
                """).param(userId).query((rs, row) -> new Totals(
                rs.getLong("examined"), rs.getLong("gained"), rs.getLong("lost")
        )).single();
        var lastClearedAt = jdbc.sql("""
                SELECT last_cleared_at FROM lab4.report_state
                WHERE user_id = ? AND last_cleared_at IS NOT NULL
                """).param(userId).query(OffsetDateTime.class).optional().orElse(null);
        return new Overview(reports, totals, lastClearedAt);
    }

    private List<ChangedPoint> changedPoints(long userId, long reportId) {
        return jdbc.sql("""
                SELECT p.x, p.y, p.hit_a, p.hit_b
                FROM lab4.report_points p
                JOIN lab4.reports r ON r.id = p.report_id
                WHERE r.id = ? AND r.user_id = ? AND p.hit_a <> p.hit_b
                ORDER BY p.x, p.y
                """).params(reportId, userId).query((rs, row) -> new ChangedPoint(
                rs.getInt("x"), rs.getBigDecimal("y"), rs.getBoolean("hit_a"), rs.getBoolean("hit_b")
        )).list();
    }

    public record Summary(long versionA, long versionB, BigDecimal radius,
                          Transform a, Transform b,
                          long bothHit, long bothMiss, long gained, long lost) {
    }

    public record SavedReport(Summary summary, List<ChangedPoint> changedPoints) {
    }

    public record ReportEntry(long id, long versionA, long versionB, BigDecimal radius, OffsetDateTime startedAt) {
    }

    public record Totals(long examined, long gained, long lost) {
    }

    public record Overview(List<ReportEntry> reports, Totals totals, OffsetDateTime lastClearedAt) {
    }

    public record ChangedPoint(int x, BigDecimal y, boolean hitA, boolean hitB) {
        public BigDecimal svgY() {
            return y.negate();
        }
    }

    public record Transform(double x, double y, double radians) {
        public String svg(double radius) {
            double degrees = Math.toDegrees(Math.atan2(Math.sin(radians), Math.cos(radians)));
            return "translate(" + x + " " + y + ") rotate(" + degrees + ") scale(" + radius + ")";
        }
    }
}
