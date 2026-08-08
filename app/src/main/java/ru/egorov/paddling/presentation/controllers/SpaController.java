package ru.egorov.paddling.presentation.controllers;

import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;

// Роутинг между / и /admin решается на клиенте (App.jsx смотрит на
// window.location.pathname) — без этого контроллера прямой переход на
// /admin (например, из закладки, не с самого сайта) получил бы честный
// 404: WelcomePageHandlerMapping отдаёт index.html только на "/".
// RequestDispatcher.forward() перенаправляет обработку того же запроса
// на /index.html, откуда его подхватывает штатный static-resource
// handler — без ViewResolver'а/Thymeleaf, которых в проекте нет.
@Controller
public class SpaController {

    @GetMapping("/admin")
    public void admin(HttpServletRequest request, HttpServletResponse response) throws Exception {
        request.getRequestDispatcher("/index.html").forward(request, response);
    }
}
