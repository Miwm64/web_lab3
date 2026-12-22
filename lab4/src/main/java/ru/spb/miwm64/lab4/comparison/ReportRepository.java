package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;
import java.util.List;
import java.util.Optional;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Repository;
import org.springframework.transaction.annotation.Transactional;

@Repository
public class ReportRepository {
    private final JdbcClient jdbc;

    public ReportRepository(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    @Transactional
    public long save(long userId, Comparison comparison) {
        jdbc.sql("INSERT INTO lab4.report_state (user_id) VALUES (?) ON CONFLICT DO NOTHING")
                .param(userId).update();
        jdbc.sql("SELECT user_id FROM lab4.report_state WHERE user_id = ? FOR UPDATE")
                .param(userId).query(Long.class).single();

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

    public Optional<Summary> find(long userId, long reportId) {
        return jdbc.sql("""
                SELECT r.version_a_id, r.version_b_id, r.radius,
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
                rs.getLong("both_hit"), rs.getLong("both_miss"), rs.getLong("gained"), rs.getLong("lost")
        )).optional();
    }

    public record Summary(long versionA, long versionB, BigDecimal radius,
                          long bothHit, long bothMiss, long gained, long lost) {
    }
}
