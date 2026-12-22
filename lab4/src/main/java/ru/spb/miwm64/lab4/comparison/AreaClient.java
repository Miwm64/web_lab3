package ru.spb.miwm64.lab4.comparison;

import java.net.http.HttpClient;
import java.time.Duration;
import java.util.List;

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
        if (token.isBlank()) {
            throw new RestClientException("LAB3_INTERNAL_TOKEN is missing");
        }
        var result = client.get().uri("/internal/v1/area-versions").retrieve().body(Versions.class);
        if (result == null || result.versions() == null) {
            throw new RestClientException("Missing published versions");
        }
        return result.versions();
    }

    public record Version(long id, double offsetX, double offsetY, double rotationRadians, String publishedAt) {
    }

    public record Versions(List<Version> versions) {
    }
}
