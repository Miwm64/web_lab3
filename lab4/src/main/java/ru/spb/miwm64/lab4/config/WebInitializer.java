package ru.spb.miwm64.lab4.config;

import java.util.EnumSet;

import jakarta.servlet.DispatcherType;
import jakarta.servlet.ServletContext;
import jakarta.servlet.ServletException;

import org.jspecify.annotations.Nullable;
import org.springframework.web.servlet.support.AbstractAnnotationConfigDispatcherServletInitializer;

import ru.spb.miwm64.lab4.security.GatewayAuthFilter;

public class WebInitializer extends AbstractAnnotationConfigDispatcherServletInitializer {
    @Override
    public void onStartup(ServletContext context) throws ServletException {
        super.onStartup(context);
        context.addFilter("gatewayAuth", new GatewayAuthFilter(System.getenv("LAB4_GATEWAY_TOKEN")))
                .addMappingForUrlPatterns(EnumSet.of(DispatcherType.REQUEST), false, "/*");
    }

    @Override
    protected Class<?> @Nullable [] getRootConfigClasses() {
        return new Class<?>[0];
    }

    @Override
    protected Class<?> @Nullable [] getServletConfigClasses() {
        return new Class<?>[]{WebConfig.class};
    }

    @Override
    protected String[] getServletMappings() {
        return new String[]{
            "/"
        };
    }
}
