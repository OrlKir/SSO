package main

import (
	"errors"
	"flag"
	"fmt"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var dbHost, dbPort, dbUser, dbPassword, dbName, migrationsPath, migrationsTable string

	flag.StringVar(&dbHost, "db-host", "localhost", "PostgreSQL host")
	flag.StringVar(&dbPort, "db-port", "5432", "PostgreSQL port")
	flag.StringVar(&dbUser, "db-user", "", "PostgreSQL user")
	flag.StringVar(&dbPassword, "db-password", "", "PostgreSQL password")
	flag.StringVar(&dbName, "db-name", "", "PostgreSQL database name")
	flag.StringVar(&migrationsPath, "migrations-path", "", "path to migrations folder")
	flag.StringVar(&migrationsTable, "migrations-table", "schema_migrations", "migrations table name")
	flag.Parse()

	if migrationsTable == "" {
		panic("migrations-table is required")
	}

	if dbUser == "" || dbName == "" {
		panic("db-user and db-name are required for PostgreSQL")
	}

	if migrationsPath == "" {
		panic("migrations-path is required")
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable&x-migrations-table=%s",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
		migrationsTable,
	)

	m, err := migrate.New("file://"+migrationsPath, dsn)
	if err != nil {
		panic(fmt.Sprintf("Failed to create migrate instance: %v", err))
	}
	defer m.Close()

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("No migrations to apply")
			return
		}
		panic(fmt.Sprintf("Migration failed: %v", err))
	}

	fmt.Println("Migrations applied successfully!")
}
