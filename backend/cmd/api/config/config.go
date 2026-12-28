package config

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
)

func ConnectDB() (*sql.DB, error) {
	return sql.Open(
		"mysql",
		"myuser:mypassword@tcp(localhost:3306)/myapp?parseTime=true&loc=Asia%2FJakarta",
	)
}
