package main

import (
	_ "github.com/microsoft/go-mssqldb"
	"github.com/wal-g/wal-g/v3/cmd/sqlserver"
)

func main() {
	sqlserver.Execute()
}
