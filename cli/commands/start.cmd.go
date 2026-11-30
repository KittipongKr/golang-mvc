package commands

import (
	configs "go-mvc/src/configs"
	"go-mvc/src/infra/postgres"
	"go-mvc/src/routes"
	"log"

	"github.com/spf13/cobra"
)

var startCommand = &cobra.Command{
	Use:   "start",
	Short: "start server",
	Run: func(cmd *cobra.Command, args []string) {
		conf, err := configs.LoadConfigs("config.loc.yaml")
		if err != nil {
			log.Fatal(err)
		}

		////////////////// CONNECT POSTGRES //////////////////
		if err := postgres.Connect(&conf.Postgres); err != nil {
			log.Fatal(err)
		}
		defer postgres.Close()

		////////////////// START HTTP SERVER //////////////////
		srv, err := routes.Routes(conf)
		if err != nil {
			log.Fatal(err)
		}
		if err := routes.Launch(srv); err != nil {
			log.Fatal(err)
		}
	},
}

func init() {
	rootCommand.AddCommand(startCommand)
}
