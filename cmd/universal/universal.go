package universal

import (
	"github.com/spf13/cobra"
	"github.com/wal-g/wal-g/v3/cmd/common"
	"github.com/wal-g/wal-g/v3/cmd/etcd"
	"github.com/wal-g/wal-g/v3/cmd/fdb"
	"github.com/wal-g/wal-g/v3/cmd/mongo"
	"github.com/wal-g/wal-g/v3/cmd/mysql"
	"github.com/wal-g/wal-g/v3/cmd/pg"
	"github.com/wal-g/wal-g/v3/cmd/redis"
	"github.com/wal-g/wal-g/v3/cmd/sqlserver"
)

var (
	universalCmd = &cobra.Command{
		Use:   "wal-g",
		Short: "Universal database backup tool",
	}
)

func Execute() {
	common.ExecuteContext(universalCmd)
}

func init() {
	etcdCmd := etcd.GetCmd()
	etcdCmd.Use = "etcd"
	universalCmd.AddCommand(etcdCmd)

	fdbCmd := fdb.GetCmd()
	fdbCmd.Use = "fdb"
	universalCmd.AddCommand(fdbCmd)

	mongoCmd := mongo.GetCmd()
	mongoCmd.Use = "mongo"
	universalCmd.AddCommand(mongoCmd)

	mysqlCmd := mysql.GetCmd()
	mysqlCmd.Use = "mysql"
	universalCmd.AddCommand(mysqlCmd)

	pgCmd := pg.GetCmd()
	pgCmd.Use = "pg"
	universalCmd.AddCommand(pgCmd)

	redisCmd := redis.GetCmd()
	redisCmd.Use = "redis"
	universalCmd.AddCommand(redisCmd)

	sqlserverCmd := sqlserver.GetCmd()
	sqlserverCmd.Use = "sqlserver"
	universalCmd.AddCommand(sqlserverCmd)
}
