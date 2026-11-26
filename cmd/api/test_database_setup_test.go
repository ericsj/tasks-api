package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var schemaSeq atomic.Uint64

func newTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dbUrl := os.Getenv("TEST_DATABASE_URL")
	if dbUrl == "" {
		t.Skip("Set TEST_DATABASE_URL to a disposable test dabase")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15 * time.Second)
	defer cancel()
	admin, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		t.Fatalf("Opening admin pool: %v", err)
	}
	t.Cleanup(admin.Close)
	if err := admin.Ping(ctx); err != nil {
		admin.Close()
		t.Fatalf("pinging test database: %v", err)
	}
	schema := fmt.Sprintf("tst_%d_%d", os.Getpid(), schemaSeq.Add(1))
	quotedSchema := pgx.Identifier{schema}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+quotedSchema); err != nil {
		admin.Close()
		t.Fatalf("creating schema: %v", err)
	}
	config, err := pgxpool.ParseConfig(dbUrl)
	if err != nil { t.Fatalf("parse test DSN: %v", err) }
	if config.ConnConfig.RuntimeParams == nil {
		config.ConnConfig.RuntimeParams = map[string]string{}
	}
	config.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, config)
	t.Cleanup(func() {
		if pool != nil {
			pool.Close()
		}
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 15* time.Second)
		defer cleanupCancel()
		_, err = admin.Exec(cleanupCtx, "DROP SCHEMA "+quotedSchema+" CASCADE")
		if err != nil {
			t.Errorf("Dropping test schema: %v", err)
		}
		admin.Close()
	})
	if err != nil {
		_,_ = admin.Exec(context.Background(), "DROP SCHEMA "+quotedSchema+" CASCADE")
		admin.Close()
		t.Fatalf("open isolated pool: %v", err)
	}
	entries, err := os.ReadDir(filepath.Join("..", "..", "migrations"))
	var files []string
	for _,entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".sql" {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)
	for _, name := range files {
		path := filepath.Join("..", "..", "migrations", name)
		sql, err := os.ReadFile(path)
		if err != nil { t.Fatalf("read %s: %v", name, err)}
		if _, err := pool.Exec(ctx, string(sql));err != nil {
			t.Fatalf("apply %s: %v", name, err)
		}
	}
	return pool
}

func TestTasksHTTPFlow(t *testing.T) {
	t.Parallel()
	pool := newTestPool(t)
	server := httptest.NewServer(newHttpHandler(pool))
	defer server.Close()
}