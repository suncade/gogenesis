package cmd

import (
	"log"
	"strings"

	"github.com/spf13/cobra"
	"github.com/suncade/gogenesis/internal/config"
	"github.com/suncade/gogenesis/internal/infrastructure/database"
	"github.com/suncade/gogenesis/migrations"
	"gorm.io/gorm"
)

func initDB() *gorm.DB {
	cfg := config.Load()
	db, err := database.NewPostgresDatabase(cfg)
	if err != nil {
		log.Fatalf("Failed to connect database: %v", err)
	}

	return db
}

var migrateCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new empty migration file",
	Run: func(cmd *cobra.Command, args []string) {
		name, err := cmd.Flags().GetString("name")
		if err != nil {
			log.Println("Unable to read flag `name`", err.Error())
			return
		}

		if err := migrations.Create(name); err != nil {
			log.Println("Unable to create migration", err.Error())
			return
		}
	},
}

var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "Run pending migrations",
	Run: func(cmd *cobra.Command, args []string) {
		// Setup database connection
		db := initDB()

		migrator, err := migrations.Init(db)
		if err != nil {
			log.Println("Unable to fetch migrator", err.Error())
			return
		}

		log.Println("Running migrations...")
		err = migrator.Up()
		if err != nil {
			log.Println("Unable to run `up` migrations", err.Error())
			return
		}

		log.Println("Migrations completed successfully")
	},
}

var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "Revert the last batch of migrations",
	Run: func(cmd *cobra.Command, args []string) {
		// Setup database connection
		db := initDB()

		migrator, err := migrations.Init(db)
		if err != nil {
			log.Println("Unable to fetch migrator", err.Error())
			return
		}

		log.Println("Reverting last batch of migrations...")
		err = migrator.Down()
		if err != nil {
			log.Println("Unable to run `down` migrations", err.Error())
			return
		}

		log.Println("Migrations reverted successfully")
	},
}

var migrateStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Display status of each migration",
	Run: func(cmd *cobra.Command, args []string) {
		db := initDB()

		migrator, err := migrations.Init(db)
		if err != nil {
			log.Println("Unable to fetch migrator", err.Error())
			return
		}

		if err := migrator.Status(); err != nil {
			log.Println("Unable to fetch migration status", err.Error())
			return
		}
	},
}

func initMigrate() *cobra.Command {
	var migrateCmd = &cobra.Command{
		Use:   "migrate",
		Short: "Database migration commands",
		Long:  `Manage database migrations: create new migrations, run pending migrations, revert migrations, or check migration status.`,
		Run: func(cmd *cobra.Command, args []string) {
			if len(args) > 0 {
				log.Fatalf("unknown command %q", strings.Join(args, " "))
			}

			_ = cmd.Help()
		},
	}

	// Add "--name" flag to "create" command
	migrateCreateCmd.Flags().StringP("name", "n", "", "Name for the migration")
	_ = migrateCreateCmd.MarkFlagRequired("name")

	migrateCmd.AddCommand(migrateCreateCmd)
	migrateCmd.AddCommand(migrateDownCmd)
	migrateCmd.AddCommand(migrateUpCmd)
	migrateCmd.AddCommand(migrateStatusCmd)

	return migrateCmd
}

func init() {
	rootCmd.AddCommand(initMigrate())
}
