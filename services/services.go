package services

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
	"verktygsdata.se/internal/sqlc"
)

type ServicesConfig func(*Services) error

type Services struct {
	db       *sql.DB
	queries  *sqlc.Queries
	User     UserService
	Frontend *FrontendService
}

func NewServices(cfgs ...ServicesConfig) (*Services, error) {
	var s Services

	for _, cfg := range cfgs {
		if err := cfg(&s); err != nil {
			return nil, err
		}
	}
	return &s, nil
}

func WithFrontend(developmentMode bool) ServicesConfig {
	return func(s *Services) error {
		s.Frontend = NewFrontendService(developmentMode)
		return nil
	}
}

func WithUser(pepper, hmacKey string) ServicesConfig {
	return func(s *Services) error {
		s.User = NewUserService(s.queries, pepper, hmacKey)
		return nil
	}
}

func WithSqlite(dbFile string) ServicesConfig {
	return func(s *Services) error {

		db, err := sql.Open("sqlite3", dbFile)
		if err != nil {
			return err
		}

		// Create a new Queries instance from the *sql.DB
		queries := sqlc.New(db)
		s.queries = queries
		s.db = db
		return nil
	}
}

func (s *Services) Close() error {

	if s.Frontend.FileWatcher != nil {
		fmt.Println("stopping filewatcher")
		s.Frontend.FileWatcher.Stop()
	}

	fmt.Println("Closing database connection...")
	return s.db.Close()
}

func (s *Services) AutoMigrate() error {

	ctx := context.Background()

	if err := s.queries.UsersAutoMigrate(ctx); err != nil {
		return err
	}

	fmt.Println("Automigrated users table")

	return nil
}
