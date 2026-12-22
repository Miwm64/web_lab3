package ru.spb.miwm64.lab4.reports;

import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.servlet.view.RedirectView;

import ru.spb.miwm64.lab4.comparison.ReportRepository;
import ru.spb.miwm64.lab4.security.CurrentUser;

@Controller
public class ReportController {
    private final ReportRepository reports;

    public ReportController(ReportRepository reports) {
        this.reports = reports;
    }

    @GetMapping("/reports")
    public String reports(@RequestAttribute("currentUser") CurrentUser user,
                          @RequestAttribute("csrfToken") String csrfToken, Model model) {
        model.addAttribute("overview", reports.overview(user.id()));
        model.addAttribute("csrfToken", csrfToken);
        return "reports";
    }

    @PostMapping("/reports/clear")
    public RedirectView clear(@RequestAttribute("currentUser") CurrentUser user) {
        reports.clear(user.id());
        var redirect = new RedirectView("/reports", true);
        redirect.setStatusCode(HttpStatus.SEE_OTHER);
        redirect.setExposeModelAttributes(false);
        return redirect;
    }
}
