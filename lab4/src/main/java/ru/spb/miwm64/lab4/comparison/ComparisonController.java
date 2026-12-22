package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;
import java.util.List;

import org.springframework.http.HttpStatus;
import org.springframework.stereotype.Controller;
import org.springframework.ui.Model;
import org.springframework.validation.BindingResult;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.ModelAttribute;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.RequestAttribute;
import org.springframework.web.client.RestClientException;
import org.springframework.web.client.RestClientResponseException;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.web.servlet.ModelAndView;
import org.springframework.web.servlet.view.RedirectView;

import ru.spb.miwm64.lab4.security.CurrentUser;

@Controller
public class ComparisonController {
    private final AreaClient areas;
    private final ComparisonService comparisons;
    private final ReportRepository reports;

    public ComparisonController(AreaClient areas, ComparisonService comparisons, ReportRepository reports) {
        this.areas = areas;
        this.comparisons = comparisons;
        this.reports = reports;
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

    @PostMapping("/compare")
    public ModelAndView compare(@ModelAttribute("form") ComparisonForm form, BindingResult errors,
                                @RequestAttribute("currentUser") CurrentUser user, Model model) {
        form.validate(errors);
        if (!errors.hasErrors()) {
            try {
                long id = comparisons.compare(user.id(), form);
                var redirect = new RedirectView("/compare/" + id, true);
                redirect.setStatusCode(HttpStatus.SEE_OTHER);
                redirect.setExposeModelAttributes(false);
                return new ModelAndView(redirect);
            } catch (RestClientResponseException e) {
                if (e.getStatusCode().value() == 404) {
                    errors.reject("versionMissing", "A selected version is no longer available.");
                } else {
                    errors.reject("evaluationFailed", "Go could not evaluate the comparison.");
                }
            } catch (RestClientException e) {
                errors.reject("evaluationUnavailable", "The area service is unavailable.");
            }
        }
        return new ModelAndView(renderForm(model), model.asMap());
    }

    @GetMapping("/compare/{id}")
    public String saved(@PathVariable("id") long id,
                        @RequestAttribute("currentUser") CurrentUser user, Model model) {
        var report = reports.find(user.id(), id)
                .orElseThrow(() -> new ResponseStatusException(HttpStatus.NOT_FOUND));
        model.addAttribute("report", report.summary());
        model.addAttribute("plot", Plot.of(report.summary()));
        model.addAttribute("changedPoints", report.changedPoints());
        return "compare";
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
