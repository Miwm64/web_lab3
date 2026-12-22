package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;
import java.util.List;

import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.ModelAttribute;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.client.RestClientException;

@Controller
public class ComparisonController {
    private final AreaClient areas;

    public ComparisonController(AreaClient areas) {
        this.areas = areas;
    }

    @ModelAttribute("csrfToken")
    public String csrfToken(@RequestAttribute("csrfToken") String token) {
        return token;
    }

    @GetMapping("/compare")
    public String compare(Model model) {
        model.addAttribute("form", new ComparisonForm(null, null, BigDecimal.valueOf(2)));
        return renderForm(model);
    }

    private String renderForm(Model model) {
        try {
            model.addAttribute("versions", areas.list());
        } catch (RestClientException e) {
            model.addAttribute("versions", List.of());
            model.addAttribute("areaError", "Published versions are unavailable.");
        }
        return "compare";
    }
}
