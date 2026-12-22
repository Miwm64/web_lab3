package ru.spb.miwm64.lab4;

import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;

@Controller
public class PageController {
    @GetMapping("/reports")
    public String reports() {
        return "reports";
    }

}
