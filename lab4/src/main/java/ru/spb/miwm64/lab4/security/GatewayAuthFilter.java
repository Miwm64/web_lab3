package ru.spb.miwm64.lab4.security;

import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.security.MessageDigest;

import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

import org.springframework.web.filter.OncePerRequestFilter;

public class GatewayAuthFilter extends OncePerRequestFilter {
    private final byte[] credential;

    public GatewayAuthFilter(String token) {
        credential = token == null || token.isBlank()
                ? new byte[0]
                : ("Bearer " + token).getBytes(StandardCharsets.UTF_8);
    }

    @Override
    protected void doFilterInternal(
            HttpServletRequest request, HttpServletResponse response, FilterChain chain)
            throws ServletException, IOException {
        String authorization = request.getHeader("Authorization");
        if (credential.length == 0 || authorization == null
                || !MessageDigest.isEqual(credential, authorization.getBytes(StandardCharsets.UTF_8))) {
            response.sendError(HttpServletResponse.SC_UNAUTHORIZED);
            return;
        }

        long userId;
        try {
            userId = Long.parseLong(request.getHeader("X-User-Id"));
        } catch (NumberFormatException e) {
            response.sendError(HttpServletResponse.SC_BAD_REQUEST);
            return;
        }
        String csrfToken = request.getHeader("X-CSRF-Token");
        if (userId <= 0 || csrfToken == null || csrfToken.isBlank()) {
            response.sendError(HttpServletResponse.SC_BAD_REQUEST);
            return;
        }

        request.setAttribute("currentUser", new CurrentUser(userId));
        request.setAttribute("csrfToken", csrfToken);
        chain.doFilter(request, response);
    }
}
