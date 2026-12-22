package ru.spb.miwm64.lab4.reports;

import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RequestAttribute;

import ru.spb.miwm64.lab4.comparison.ReportRepository;
import ru.spb.miwm64.lab4.security.CurrentUser;

@Controller
public class ReportController {
    private final ReportRepository reports;

    public ReportController(ReportRepository reports) {
        this.reports = reports;
    }

    @GetMapping("/reports")
    public String reports(@RequestAttribute("currentUser") CurrentUser user, Model model) {
        model.addAttribute("overview", reports.overview(user.id()));
        return "reports";
    }
}
