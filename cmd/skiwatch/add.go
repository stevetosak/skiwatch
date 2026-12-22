package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/stevetosak/skiwatch/internal/store"
	"github.com/stevetosak/skiwatch/internal/watch"
)

// minTokenLength refuses a token that could be guessed; 'openssl rand -hex 32'
// makes one of 64 characters.
const minTokenLength = 32

func addWatch(ctx context.Context, w watch.Watch) error {
	database, err := openFromEnv(ctx)
	if err != nil {
		return err
	}
	defer database.Close()
	if err := (store.Store{DB: database.SQL}).AddWatch(ctx, w); err != nil {
		return err
	}
	fmt.Println("the watch is at /w/" + w.Slug)
	return nil
}

// addReporter reads the token from standard input, so it is in no list of
// processes and no shell history.
func addReporter(ctx context.Context, slug, name string, input io.Reader) error {
	line, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("read the token: %w", err)
	}
	token := strings.TrimSpace(string(line))
	if len(token) < minTokenLength {
		return fmt.Errorf("the token has %d characters, want at least %d", len(token), minTokenLength)
	}
	database, err := openFromEnv(ctx)
	if err != nil {
		return err
	}
	defer database.Close()
	reports := store.Store{DB: database.SQL}
	w, err := reports.Watch(ctx, slug)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf("no watch has the slug %q", slug)
	}
	if err != nil {
		return err
	}
	if err := reports.AddReporter(ctx, w, name, token); err != nil {
		return err
	}
	fmt.Printf("%s can report for %s\n", name, w.Slug)
	return nil
}
