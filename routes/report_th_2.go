package routes

import (
	"net/http"

	"go_sp_web/lib"

	"github.com/labstack/echo/v4"
)

// GetReportTH2 hhh
func GetReportTH2(c echo.Context) error {
	return c.Render(http.StatusOK, "report_th_2.html", map[string]interface{}{
		"name": "mandu",
	})
}

// PostReport_th_2 hhh
func PostReport_th_2(c echo.Context) error {
	rp := map[string]interface{}{}
	err := c.Bind(&rp)
	lib.CheckErr(err)

	sqlText := ""
	switch c.Param("id") {
	case "getTh2":
		sqlText = `SELECT	일자시간2,
	  						SUM((데이터->>'온도')::float) OVER (ORDER BY 일자시간2) AS 온도,
  							SUM((데이터->>'조도')::float) OVER (ORDER BY 일자시간2) AS 조도
					FROM 센서데이터
					ORDER BY 일자시간2
		`

		rows, err := lib.GetListJo(sqlText, nil)
		lib.CheckErr(err)

		return c.JSON(http.StatusOK, rows)

	case "saveMemo":
		sqlText = `update 메모 
					set 구분1 = $1,
				       	구분2 = $2,
						구분3 = $3,
						제목 = $4,
						내용1 = $5,
						내용2 = $6
					where 메모번호 = $7
					`
		sqlJo := lib.MakeJo(rp["구분1"], rp["구분2"], rp["구분3"], rp["제목"], rp["내용1"], rp["내용2"], rp["메모번호"])
		rows, err := lib.GetListJo(sqlText, sqlJo)
		lib.CheckErr(err)
		return c.JSON(http.StatusOK, rows)

	case "delMemo":
		sqlText = `delete from 메모
					where 메모번호 = $1
					`
		sqlJo := lib.MakeJo(rp["메모번호"])
		rows, err := lib.GetListJo(sqlText, sqlJo)
		lib.CheckErr(err)
		return c.JSON(http.StatusOK, rows)

	case "newMemo":
		sqlText = `insert into 메모
		            (메모번호, 구분1, 제목)
					values
					((select max(메모번호)+1 from 메모), $1, '새메모')
					RETURNING 메모번호					
					`
		// sqlJo := lib.MakeJo(max_id[0]["MAX_ID"], rp["구분1"])
		sqlJo := lib.MakeJo(rp["구분1"])

		rows, err := lib.GetListJo(sqlText, sqlJo)
		lib.CheckErr(err)
		// lib.JIJI(rows[0]["메모번호"])
		return c.JSON(http.StatusOK, rows[0]["메모번호"])

	default:
		sqlText = "머임?"
	}

	return c.String(http.StatusOK, sqlText)
}
