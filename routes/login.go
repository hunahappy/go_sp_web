package routes

import (
	"net/http"

	"go_sp_web/lib"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo-contrib/session"
	"github.com/labstack/echo/v4"
)

// GetLogin hhh
func GetLogin(c echo.Context) error {
	return c.Render(http.StatusOK, "login.html", map[string]interface{}{
		"name": "mandu",
	})
}

// PostGoLogin hhh
func PostGoLogin(c echo.Context) error {
	sess, _ := session.Get("session", c)
	sess.Options = &sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
	}
	sqlJo := lib.MakeJo(c.FormValue("user"), c.FormValue("passwd"))
	rows, err := lib.GetListJo("select 아이디, 비밀번호 from 사용자 where 아이디=$1 and 비밀번호=$2", sqlJo)
	lib.CheckErr(err)

	if len(rows) == 1 {
		sess.Values["spLogin"] = "spLoginOk"
		sess.Save(c.Request(), c.Response())

		return c.Redirect(http.StatusMovedPermanently, "/report_th_1")
	}

	sess.Values["spLogin"] = "no"
	sess.Save(c.Request(), c.Response())

	return c.Redirect(http.StatusMovedPermanently, "/")
}
