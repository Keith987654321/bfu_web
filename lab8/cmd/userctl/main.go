package main

import (
	"bufio"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"miniserver/lab8/internal/auth"
	"miniserver/lab8/internal/config"
	"miniserver/lab8/internal/repository/postgres"
)

func main() {
	if err := run(os.Args[1:], os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, input io.Reader) error {
	if len(args) != 2 || args[0] != "set-password" {
		return errors.New("usage: userctl set-password <id>")
	}
	id, err := strconv.Atoi(args[1])
	if err != nil || id < 1 {
		return errors.New("user id must be positive")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	line, err := bufio.NewReader(io.LimitReader(input, 75)).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return errors.New("read password from standard input")
	}
	password := strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return errors.New("invalid database configuration")
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	updated, err := postgres.NewUsers(db).SetInitialPassword(ctx, id, hash)
	if err != nil {
		return errors.New("database password update failed")
	}
	if !updated {
		return errors.New("user does not exist or already has a password")
	}
	return nil
}
