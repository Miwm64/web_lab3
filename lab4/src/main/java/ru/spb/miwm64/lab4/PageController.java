package ru.spb.miwm64.lab4;

import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class PageController {
    @GetMapping("/hello")
    public String hello(){
        return "hello";
    }
}
