package lib

import (
	"fmt"

	"context"

	"github.com/jackc/pgx/v5"
)

// MakeJo dd
func MakeJo(pParam ...interface{}) []interface{} {
	var rJo []interface{}
	rJo = make([]interface{}, len(pParam))

	for i, val := range pParam {
		rJo[i] = val
	}

	return rJo
}

// GetListJo hhh
func GetListJo(sqlText string, sqlJo []interface{}) ([]map[string]any, error) {
	ctx := context.Background()
	mmcpConfig, err := GetConfig()
	CheckErr(err)

	dsn := fmt.Sprintf("postgres://%s:%s@localhost:5432/%s?sslmode=disable",
		mmcpConfig["user"], mmcpConfig["password"], mmcpConfig["db"])

	conn, err := pgx.Connect(ctx, dsn)
	CheckErr(err)
	defer conn.Close(ctx)

	/////////////////////////////////////////////////////////////////////////////////////////////////////////////////////

	rows, err := conn.Query(ctx, sqlText, sqlJo...)
	CheckErr(err)
	defer rows.Close()

	return getMapRow(rows), nil
}

func getMapRow(rows pgx.Rows) []map[string]interface{} {
	cols := rows.FieldDescriptions()

	result := []map[string]any{}

	for rows.Next() {
		values, _ := rows.Values()
		row := map[string]any{}

		for i, col := range cols {
			row[string(col.Name)] = values[i]
		}

		result = append(result, row)
	}

	return result
}
