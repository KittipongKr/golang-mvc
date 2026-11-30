package commands

import (
	configs "go-mvc/src/configs"
	"go-mvc/src/infra/postgres"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/cobra"
)

var migrateCommand = &cobra.Command{
	Use:       "migrate [up|down|status]",
	Short:     "database migration (up = ทั้งหมด, down = ย้อนกลับ 1 ขั้น, status = ดูสถานะ)",
	Args:      cobra.ExactArgs(1),
	ValidArgs: []string{"up", "down", "status"},
	Run: func(cmd *cobra.Command, args []string) {
		////////////////// LOAD YAML CONFIG //////////////////
		conf, err := configs.LoadConfigs("config.loc.yaml")
		if err != nil {
			log.Fatal(err)
		}

		////////////////// CONNECT POSTGRES //////////////////
		if err := postgres.Connect(&conf.Postgres); err != nil {
			log.Fatal(err)
		}
		defer postgres.Close()

		////////////////// NEW DATABASE CONNECTION //////////////////
		db, err := postgres.NewGorm()
		if err != nil {
			log.Fatal(err)
		}

		////////////////// MIGRATE //////////////////
		switch args[0] {
		case "up":
			if err := postgres.Migrate(db); err != nil {
				log.Fatal(err)
			}
		case "status":
			if err := postgres.Status(); err != nil {
				log.Fatal(err)
			}
		}

	},
}

func init() {
	rootCommand.AddCommand(migrateCommand)
}
