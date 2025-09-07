package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/pressly/goose/v3"

	_ "github.com/lib/pq"
)

var (
	flags = flag.NewFlagSet("migrate", flag.ExitOnError)
	dir   = flags.String("dir", "migrations", "directory with migration files")
)

func main() {
	flags.Usage = usage
	flags.Parse(os.Args[1:])
	args := flags.Args()

	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		flags.Usage()
		return
	}

	command := args[0]

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatalf("Failed to get database url")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("Failed to set dialect: %v", err)
	}

	switch command {
	case "up":
		if err := goose.Up(db, *dir); err != nil {
			log.Fatalf("Migration up failed: %v", err)
		}

	case "down":
		if err := goose.Down(db, *dir); err != nil {
			log.Fatalf("Migration down failed: %v", err)
		}

	case "status":
		if err := goose.Status(db, *dir); err != nil {
			log.Fatalf("Migration status failed: %v", err)
		}

	case "version":
		version, err := goose.GetDBVersion(db)
		if err != nil {
			log.Fatalf("Failed to get version: %v", err)
		}
		fmt.Printf("Current version: %d\n", version)

	case "reset":
		if err := goose.Reset(db, *dir); err != nil {
			log.Fatalf("Migration reset failed: %v", err)
		}

	case "create":
		if len(args) < 2 {
			log.Fatal("Usage: migrate create <migration_name>")
		}
		migrationName := args[1]
		if err := goose.Create(db, *dir, migrationName, "sql"); err != nil {
			log.Fatalf("Failed to create migration: %v", err)
		}

	default:
		log.Printf("Unknown command: %s", command)
		flags.Usage()
		os.Exit(1)
	}
}

func usage() {
	fmt.Print(`
Feature Flags Database Migration Tool (powered by Goose)

Usage:
    go run cmd/migrate/main.go [OPTIONS] COMMAND

Examples:
    go run cmd/migrate/main.go up          # Apply all pending migrations
    go run cmd/migrate/main.go down        # Roll back the most recent migration
    go run cmd/migrate/main.go status      # Show migration status
    go run cmd/migrate/main.go version     # Show current migration version
    go run cmd/migrate/main.go reset       # Roll back all migrations
    go run cmd/migrate/main.go create add_user_table  # Create new migration

Environment Variables:
    DATABASE_URL    Database connection string
                   (default: postgres://user:password@localhost:5432/feature_flags?sslmode=disable)

Options:
`)
	flags.PrintDefaults()
	fmt.Print(`
Available Commands:
    up                Apply all pending migrations
    down              Roll back the most recent migration  
    status            Show migration status
    version           Show current migration version
    reset             Roll back all migrations
    create <name>     Create a new migration file
`)
}
