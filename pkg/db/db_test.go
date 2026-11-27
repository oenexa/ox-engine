package db

import (
	"context"
	"os"
	"testing"
)

func testDSN() string {
	if v := os.Getenv("OX_TEST_POSTGRES_DSN"); v != "" {
		return v
	}
	return "postgres://postgres@127.0.0.1:55432/ox_platform_test?sslmode=disable"
}

func testRedis() string {
	if v := os.Getenv("OX_TEST_REDIS_ADDR"); v != "" {
		return v
	}
	return "127.0.0.1:56379"
}

func TestRealPostgresAndRedisConnections(t *testing.T) {
	ctx := context.Background()

	pool, err := OpenPostgres(ctx, testDSN())
	if err != nil {
		t.Fatalf("OpenPostgres failed against real local Postgres: %v", err)
	}
	defer pool.Close()

	var one int
	if err := pool.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Fatalf("Postgres query failed: %v", err)
	}

	rdb, err := OpenRedis(ctx, testRedis(), "")
	if err != nil {
		t.Fatalf("OpenRedis failed against real local Redis: %v", err)
	}
	defer rdb.Close()

	if err := rdb.Set(ctx, "ox:test:ping", "pong", 0).Err(); err != nil {
		t.Fatalf("Redis SET failed: %v", err)
	}
	val, err := rdb.Get(ctx, "ox:test:ping").Result()
	if err != nil || val != "pong" {
		t.Fatalf("Redis GET failed: %v val=%s", err, val)
	}
	_ = rdb.Del(ctx, "ox:test:ping")

	if _, err := OpenPostgres(ctx, ""); err == nil {
		t.Fatalf("expected empty DSN error")
	}
	if _, err := OpenPostgres(ctx, "postgres://bad:bad@127.0.0.1:1/none?sslmode=disable"); err == nil {
		t.Fatalf("expected connection error on closed port")
	}
	if _, err := OpenRedis(ctx, "", ""); err == nil {
		t.Fatalf("expected empty redis addr error")
	}
	if _, err := OpenRedis(ctx, "127.0.0.1:1", ""); err == nil {
		t.Fatalf("expected redis ping failure on closed port")
	}
}
