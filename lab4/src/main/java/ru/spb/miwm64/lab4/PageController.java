package ru.spb.miwm64.lab4;

import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.ModelAttribute;
import org.springframework.web.bind.annotation.RequestAttribute;

@Controller
public class PageController {
    @ModelAttribute("csrfToken")
    public String csrfToken(@RequestAttribute("csrfToken") String token) {
        return token;
    }

    @GetMapping("/reports")
    public String reports() {
        return "reports";
    }

    @GetMapping("/compare")
    public String compare() {
        return "compare";
    }
}
