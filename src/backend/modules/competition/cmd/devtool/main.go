// Command devtool holds the developer commands of module competition for a local compose stack. It refuses to run
// unless EW_ENV=local and is built into no image.
//
//	devtool world-areas > projected.json
//
// world-areas prints the world areas module competition has projected from the content events of module game
// (ref.world_areas, F091 T035) as JSON: {"areas":[{"area_id","status","source_version"}]}. It only reads (role
// competition_app, EW_DB_COMPETITION_DSN). `make seed-republish-world` feeds it to `seed-content -republish-world` of
// module game, which republishes only the areas whose content.published left the event stream before they were
// projected (LOCAL_DEVELOPMENT §5).
package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // database/sql driver "pgx"
)

// ErrNotLocal is the refusal outside EW_ENV=local.
var ErrNotLocal = errors.New("devtool runs only with EW_ENV=local")

const usage = "usage: devtool world-areas"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Getenv, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "devtool:", err)
		if errors.Is(err, ErrNotLocal) {
			os.Exit(3)
		}
		os.Exit(1)
	}
}

// Area is one projected world area (ref.world_areas): source_version is the released_at of the game release in
// microseconds (order of the projection).
type Area struct {
	AreaID        string `json:"area_id"`
	Status        string `json:"status"`
	SourceVersion int64  `json:"source_version"`
}

// Areas is the output of world-areas.
type Areas struct {
	Areas []Area `json:"areas"`
}

func run(ctx context.Context, argv []string, getenv func(string) string, stdout io.Writer) error {
	if getenv("EW_ENV") != "local" {
		return ErrNotLocal
	}
	if len(argv) != 1 || argv[0] != "world-areas" {
		return errors.New(usage)
	}
	dsn := getenv("EW_DB_COMPETITION_DSN")
	if dsn == "" {
		return errors.New("set EW_DB_COMPETITION_DSN (role competition_app)")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("open competition db: %w", err)
	}
	defer func() { _ = db.Close() }()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := worldAreas(ctx, db)
	if err != nil {
		return err
	}
	return json.NewEncoder(stdout).Encode(out)
}

// worldAreas reads ref.world_areas: global platform content (no tenant_id, rows never deleted — an unpublished area is
// status inactive), so no tenant or soft-delete filter applies.
func worldAreas(ctx context.Context, db *sql.DB) (Areas, error) {
	out := Areas{Areas: []Area{}}
	// tenancyguard:ok ref.world_areas is global platform content without tenant_id or deleted_at (DATABASE_DESIGN §2.17)
	rows, err := db.QueryContext(ctx, `SELECT area_id, status, source_version FROM ref.world_areas ORDER BY area_id`)
	if err != nil {
		return out, fmt.Errorf("read ref.world_areas: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var a Area
		if err := rows.Scan(&a.AreaID, &a.Status, &a.SourceVersion); err != nil {
			return out, fmt.Errorf("read ref.world_areas: %w", err)
		}
		out.Areas = append(out.Areas, a)
	}
	if err := rows.Err(); err != nil {
		return out, fmt.Errorf("read ref.world_areas: %w", err)
	}
	return out, nil
}
