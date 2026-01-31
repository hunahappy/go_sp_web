package routes

import (
	"fmt"
	"net/http"

	"go_sp_web/lib"

	"github.com/labstack/echo/v4"
)

// GetReportTH1 hhh
func GetReportTH1(c echo.Context) error {
	return c.Render(http.StatusOK, "report_th_1.html", map[string]interface{}{
		"name": "mandu",
	})
}

// PostReport_th_1 hhh
func PostReport_th_1(c echo.Context) error {
	rp := map[string]interface{}{}
	err := c.Bind(&rp)
	lib.CheckErr(err)

	sql_jo, sql_head := "", ""
	if rp["단계"] == "m1" {
		sql_head = "1 minutes"
	} else if rp["단계"] == "m10" {
		sql_head = "10 minutes"
	} else if rp["단계"] == "h1" {
		sql_head = "1 hour"
	} else if rp["단계"] == "d1" {
		sql_head = "1 day"
	} else {
		sql_head = "???"
	}

	if rp["주야"] == "ju" {
		sql_jo = " and ts::time >= '08:00' and ts::time < '19:00' "
	} else if rp["주야"] == "ya" {
		sql_jo = " and ts::time >= '19:00' or ts::time < '08:00' "
	}

	sqlText := ""
	switch c.Param("id") {
	case "getTh1":
		sqlText = fmt.Sprintf(`
		select	to_char(ts, 'MM-DD') AS 일자,
				time_bucket('%s', ts) AS 시간대,
        		ROUND(avg((데이터->>'온도')::numeric), 2) as 온도,
        		ROUND(avg((데이터->>'습도')::numeric), 2) as 습도,
        		ROUND(avg((데이터->>'조도')::numeric), 2) as 조도
		from    센서데이터
		where   일자 between $1 and $2
		  %s
		group by to_char(ts, 'MM-DD'), 시간대
		order by 일자, 시간대
		`, sql_head, sql_jo)

		sqlJo := lib.MakeJo(rp["시작일"], rp["종료일"])
		rows, err := lib.GetListJo(sqlText, sqlJo)
		lib.CheckErr(err)

		return c.JSON(http.StatusOK, rows)
	default:
		sqlText = "머임?"
	}

	return c.String(http.StatusOK, sqlText)
}
