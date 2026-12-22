package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;
import java.net.http.HttpClient;
import java.time.Duration;
import java.util.List;
import java.util.Objects;

import org.springframework.http.MediaType;
import org.springframework.http.client.JdkClientHttpRequestFactory;
import org.springframework.stereotype.Component;
import org.springframework.web.client.RestClient;
import org.springframework.web.client.RestClientException;

@Component
public class AreaClient {
    private final String token = System.getenv().getOrDefault("LAB3_INTERNAL_TOKEN", "");
    private final RestClient client;

    public AreaClient() {
        var requests = new JdkClientHttpRequestFactory(HttpClient.newBuilder()
                .connectTimeout(Duration.ofSeconds(2))
                .build());
        requests.setReadTimeout(Duration.ofSeconds(6));
        client = RestClient.builder()
                .baseUrl(System.getenv().getOrDefault("LAB3_INTERNAL_URL", "http://web:4001"))
                .requestFactory(requests)
                .defaultHeaders(headers -> headers.setBearerAuth(token))
                .build();
    }

    public List<Version> list() {
        requireToken();
        var result = client.get().uri("/internal/v1/area-versions").retrieve().body(Versions.class);
        if (result == null || result.versions() == null || result.versions().stream().anyMatch(Objects::isNull)) {
            throw new RestClientException("Missing published versions");
        }
        return result.versions();
    }

    List<Evaluation> evaluate(ComparisonForm form, List<Coordinate> points) {
        requireToken();
        var ids = List.of(form.versionA(), form.versionB());
        var request = new EvaluationRequest(ids, form.radius(), points);
        var result = client.post().uri("/internal/v1/area-evaluations")
                .contentType(MediaType.APPLICATION_JSON)
                .body(request)
                .retrieve().body(Evaluations.class);
        if (result == null || result.evaluations() == null || result.evaluations().size() != ids.size()) {
            throw new RestClientException("Incomplete area evaluations");
        }
        for (int i = 0; i < ids.size(); i++) {
            var entry = result.evaluations().get(i);
            if (entry == null || entry.version() == null || entry.version().id() != ids.get(i)
                    || entry.hits() == null || entry.hits().size() != points.size()
                    || entry.hits().stream().anyMatch(Objects::isNull)) {
                throw new RestClientException("Invalid area evaluation");
            }
        }
        return result.evaluations();
    }

    private void requireToken() {
        if (token.isBlank()) {
            throw new RestClientException("LAB3_INTERNAL_TOKEN is missing");
        }
    }

    public record Version(long id, double offsetX, double offsetY, double rotationRadians, String publishedAt) {
    }

    public record Versions(List<Version> versions) {
    }

    public record EvaluationRequest(List<Long> versionIds, BigDecimal r, List<Coordinate> points) {
    }

    public record Evaluation(Version version, List<Boolean> hits) {
    }

    public record Evaluations(List<Evaluation> evaluations) {
    }
}
