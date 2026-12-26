package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/firefly-zero/api.fireflyzero.com/lib/db"
	"github.com/firefly-zero/api.fireflyzero.com/lib/shared"
	"github.com/jackc/pgx/v5"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal(err)
	}
}

func run() error {
	config := shared.Config{}
	err := config.ParseEnv(os.Environ())
	if err != nil {
		return fmt.Errorf("read config: %v", err)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, config.PostgresURL)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %v", err)
	}
	defer func() {
		_ = conn.Close(ctx)
	}()
	queries := db.New(conn)

	id := os.Args[1]
	mod := db.Moderation(os.Args[2])

	if strings.Contains(id, ".") {
		app, err := queries.SetAppModeration(ctx, db.SetAppModerationParams{
			Moderation: mod,
			ID:         id,
		})
		if err != nil {
			return fmt.Errorf("update app: %v", err)
		}
		fmt.Printf("%s (%s)", app.Name, app.ID)
	} else {
		pub, err := queries.SetPublisherModeration(ctx, db.SetPublisherModerationParams{
			Moderation: mod,
			ID:         id,
		})
		if err != nil {
			return fmt.Errorf("update publisher: %v", err)
		}
		fmt.Printf("%s <%s>", pub.Name, pub.Email)
	}
	return nil
}
