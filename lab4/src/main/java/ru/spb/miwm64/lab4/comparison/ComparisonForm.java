package ru.spb.miwm64.lab4.comparison;

import java.math.BigDecimal;

import org.springframework.validation.Errors;

public record ComparisonForm(Long versionA, Long versionB, BigDecimal radius) {
    void validate(Errors errors) {
        if (!errors.hasFieldErrors("versionA") && (versionA == null || versionA <= 0)) {
            errors.rejectValue("versionA", "required", "Select version A.");
        }
        if (!errors.hasFieldErrors("versionB") && (versionB == null || versionB <= 0)) {
            errors.rejectValue("versionB", "required", "Select version B.");
        }
        if (!errors.hasFieldErrors("versionA") && !errors.hasFieldErrors("versionB")
                && versionA.equals(versionB)) {
            errors.rejectValue("versionB", "distinct", "Select two different versions.");
        }
        if (!errors.hasFieldErrors("radius") && (radius == null || radius.compareTo(BigDecimal.ONE) < 0
                || radius.compareTo(BigDecimal.valueOf(4)) > 0)) {
            errors.rejectValue("radius", "range", "Enter a radius from 1 to 4.");
        }
    }
}
