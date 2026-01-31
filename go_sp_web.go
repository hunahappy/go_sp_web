package main

import (
	"go_sp_web/routes"

	"io"
	"net/http"
	"text/template"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// TemplateRenderer is a custom html/template renderer for Echo framework
type TemplateRenderer struct {
	templates *template.Template
}

// Render renders a template document
func (t *TemplateRenderer) Render(w io.Writer, name string, data interface{}, c echo.Context) error {

	// Add global methods if data is a map
	if viewContext, isMap := data.(map[string]interface{}); isMap {
		viewContext["reverse"] = c.Echo().Reverse
	}

	return t.templates.ExecuteTemplate(w, name, data)
}

func checkLogin(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		sess, _ := session.Get("session", c)

		if sess.Values["spLogin"] == "spLoginOk" {
			sess.Values["spLogin"] = "spLoginOk"
			sess.Save(c.Request(), c.Response())
			return next(c)
		}

		return c.Render(http.StatusOK, "login.html", map[string]interface{}{
			"name": "mandu",
		})
	}
}

func main() {
	e := echo.New()
	e.Use(middleware.Gzip())
	e.Use(session.Middleware(sessions.NewCookieStore([]byte("spSession"))))
	e.Static("/public", "public")

	e.IPExtractor = echo.ExtractIPFromXFFHeader(
		echo.TrustLoopback(true),
	)

	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "${time_rfc3339} ${remote_ip} method=${method}, uri=${uri}, status=${status}, header=${header}, query=${query}, form=${form}\n",
	}))

	renderer := &TemplateRenderer{
		templates: template.Must(template.ParseGlob("views/*.html")),
	}
	e.Renderer = renderer

	e.GET("/", routes.GetLogin)
	e.POST("/gogo", routes.PostGoLogin)

	e.GET("/report_th_1", routes.GetReportTH1, checkLogin)
	e.POST("/report_th_1/:id", routes.PostReport_th_1, checkLogin)

	e.GET("/report_th_2", routes.GetReportTH2, checkLogin)
	e.POST("/report_th_2/:id", routes.PostReport_th_2, checkLogin)

	e.GET("/system_info", routes.GetSystemInfo, checkLogin)
	e.POST("/system_info/:id", routes.PostSystemInfo, checkLogin)

	e.Logger.Fatal(e.Start("127.0.0.1:10201"))
}
