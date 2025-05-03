package commands

import (
	logs "go-mvc/pkg/logs"
	cfg "go-mvc/src/configs"
	mongodb "go-mvc/src/repository/mongo"
	redis "go-mvc/src/repository/redis"
	route "go-mvc/src/routes"

	"github.com/spf13/cobra"
)

var startCommand = &cobra.Command{
	Use:   "start",
	Short: "start server",
	Run: func(cmd *cobra.Command, args []string) {
		logs.Launch()

		if err := cfg.LoadEnv(); err != nil {
			logs.Panic(err.Error())
		}

		if err := mongodb.Connect(&cfg.Cfgs.Mongo); err != nil {
			logs.Panic(err.Error())
		}

		if err := redis.Connect(&cfg.Cfgs.Redis, 10); err != nil {
			logs.Panic(err.Error())
		}

		if err := route.Launch(
			route.Routes(
				&cfg.Cfgs.Fiber,
				&cfg.Cfgs.Allowed,
			),
		); err != nil {
			logs.Panic(err.Error())
		}
	},
}

func init() {
	rootCommand.AddCommand(startCommand)
}
