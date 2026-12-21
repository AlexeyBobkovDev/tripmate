// Command places_import synchronizes route_generator.places from
// OpenStreetMap, 2GIS and the Wikipedia/Wikidata APIs.
//
// Every city is geocoded through Nominatim unless -bbox is given; -pbf
// streams a local OSM extract instead of Overpass. Database runs read the
// shared PostgreSQL variables and can import once, on -schedule, or with
// -dry-run. See the flag descriptions for the provider and cleanup modes.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/config"
	"github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/core/domain"
	places_geocoder "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/geocoder"
	places_osm_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/osm"
	places_twogis_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/twogis"
	places_postgres_repository "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/repository/postgres"
	places_scheduler "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/scheduler"
	places_service "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/service"
)

var (
	// errCleanupNeedsDatabase is returned when cleanup runs without a connection.
	errCleanupNeedsDatabase = errors.New("-cleanup-since needs the database: drop -dry-run")
	// errTwoGISKeyRequired is returned when the 2GIS provider has no API key.
	errTwoGISKeyRequired = errors.New("2gis provider: -twogis-key or TWOGIS_API_KEY is required")
	// errPBFIsOSMOnly is returned when -pbf is combined with the 2GIS provider.
	errPBFIsOSMOnly = errors.New("-pbf is an OpenStreetMap source: drop -provider 2gis")
	// errUnknownProvider is returned for an unsupported -provider value.
	errUnknownProvider = errors.New("unknown provider, want osm, 2gis or all")
)

// main runs the importer and exits non-zero on failure.
func main() {
	if err := run(); err != nil {
		log.Printf("places import failed: %v", err)
		os.Exit(1)
	}
}

// run parses the flags, connects to PostgreSQL unless dry-running, and
// synchronizes the places. It logs the run statistics and returns the sync
// error.
func run() error {
	city := flag.String("city", places_service.DefaultCity, "free-form city name; geocoded unless -bbox is given")
	bbox := flag.String("bbox", "", "bounding box south,west,north,east (default: city default or Nominatim geocode)")
	limit := flag.Int("limit", 0, "maximum number of mapped places to process (0 = all)")
	dryRun := flag.Bool("dry-run", false, "map and report without writing to the database")
	overpassURLs := flag.String("overpass", "", "comma-separated Overpass endpoints (default: built-in mirror list)")
	providerName := flag.String("provider", "osm", "places source: osm, 2gis or all (osm then 2gis)")
	wikipedia := flag.Bool("wikipedia", true, "enrich OSM elements from their wikipedia/wikidata tags")
	twogisKey := flag.String("twogis-key", os.Getenv("TWOGIS_API_KEY"), "2GIS Places API key (provider 2gis)")
	twogisQueries := flag.String("twogis-queries", "", "comma-separated 2GIS search queries (default: built-in rubric list)")
	refresh := flag.Bool("refresh", true, "rewrite existing places from upstream data (false: keep existing rows)")
	pbfPath := flag.String("pbf", "", "local OSM PBF file (for example a Geofabrik extract) instead of Overpass")
	batchSize := flag.Int("batch", 0, "candidates per database transaction in streaming mode (0 = 100)")
	schedule := flag.Duration("schedule", 0, "run imports periodically with this interval (0 = run once)")
	cleanupSince := flag.String("cleanup-since", "", "RFC3339 time: list places created and fully synced after it (cleanup dry run)")
	cleanupApply := flag.Bool("cleanup-apply", false, "with -cleanup-since: delete the listed places instead of only listing them")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var (
		pool      *pgxpool.Pool
		opTimeout time.Duration
	)
	if !*dryRun {
		cfg, err := config.FromEnv()
		if err != nil {
			return err
		}
		opTimeout = cfg.OpTimeout
		pool, err = openPool(ctx, cfg)
		if err != nil {
			return err
		}
		defer pool.Close()
	}

	if *cleanupSince != "" {
		return cleanup(ctx, pool, opTimeout, *cleanupSince, *cleanupApply)
	}

	passes, err := importPasses(*providerName, *overpassURLs, *twogisKey, *twogisQueries, *pbfPath, *bbox, *wikipedia)
	if err != nil {
		return err
	}

	options := places_service.Options{
		City:      *city,
		BBox:      *bbox,
		Limit:     *limit,
		DryRun:    *dryRun,
		Refresh:   *refresh,
		BatchSize: *batchSize,
	}
	job := func(ctx context.Context) (places_service.Stats, error) {
		return runPasses(ctx, pool, opTimeout, passes, options)
	}

	if *schedule <= 0 {
		_, err := job(ctx)
		return err
	}
	scheduler := places_scheduler.New(places_scheduler.Config{
		Interval: *schedule,
		// Spread runs of several deployments over the interval.
		Jitter: func(base time.Duration) time.Duration {
			return time.Duration(rand.Int64N(int64(base / 10))) //nolint:gosec // spreading runs only, not security-sensitive
		},
	}, job)
	return scheduler.Run(ctx)
}

// cleanup lists or deletes the places written after since. Identification is
// deliberately conservative: a place is only a candidate when it was created
// after since and every source it owns was synchronized after since, so a
// place that merely received an update is never deleted.
func cleanup(ctx context.Context, pool *pgxpool.Pool, opTimeout time.Duration, sinceRaw string, apply bool) error {
	since, err := time.Parse(time.RFC3339, sinceRaw)
	if err != nil {
		return fmt.Errorf("parse -cleanup-since: %w", err)
	}
	if pool == nil {
		return errCleanupNeedsDatabase
	}
	repository := places_postgres_repository.New(pool)
	repository.OpTimeout = opTimeout

	candidates, err := repository.PlacesCreatedAfter(ctx, since, apply)
	if err != nil {
		return err
	}
	sources := 0
	for _, candidate := range candidates {
		log.Printf("cleanup: place %d %q with %d sources", candidate.ID, candidate.Name, candidate.Sources)
		sources += candidate.Sources
	}
	mode := "dry run, nothing deleted"
	if apply {
		mode = "deleted"
	}
	log.Printf("cleanup: %d places and %d sources %s (since %s)", len(candidates), sources, mode, since.Format(time.RFC3339))
	return nil
}

// runPasses imports every pass in order and returns the combined counters.
func runPasses(
	ctx context.Context,
	pool *pgxpool.Pool,
	opTimeout time.Duration,
	passes []importPass,
	options places_service.Options,
) (places_service.Stats, error) {
	var total places_service.Stats
	for _, pass := range passes {
		importer := newImporter(pool, opTimeout, pass.provider)

		start := time.Now()
		passOptions := options
		passOptions.Enrich = pass.enrich
		// An explicit bounding box covers only part of the city, so an unseen
		// place is no proof that it disappeared: never prune then.
		passOptions.SkipPrune = options.SkipPrune || pass.skipPrune || options.BBox != ""
		passOptions.OnProgress = func(snapshot places_service.Stats) {
			log.Printf(
				"provider=%s progress mapped=%d inserted=%d updated=%d skipped=%d failed=%d elapsed=%s",
				pass.name,
				snapshot.Mapped,
				snapshot.Inserted,
				snapshot.Updated,
				snapshot.Skipped,
				snapshot.Failed,
				time.Since(start).Round(time.Second),
			)
		}

		stats, err := importer.Run(ctx, passOptions)
		log.Printf("provider=%s", pass.name)
		logStats(stats, time.Since(start))
		logAmbiguities(importer.Ambiguities(), importer.AmbiguityCount())
		addStats(&total, stats)
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// addStats accumulates the counters of one pass into total.
func addStats(total *places_service.Stats, stats places_service.Stats) {
	total.Fetched += stats.Fetched
	total.Mapped += stats.Mapped
	total.Inserted += stats.Inserted
	total.Updated += stats.Updated
	total.Skipped += stats.Skipped
	total.Failed += stats.Failed
	total.Deactivated += stats.Deactivated
	total.FailureSamples = append(total.FailureSamples, stats.FailureSamples...)
	total.Diagnostics = append(total.Diagnostics, stats.Diagnostics...)
}

// importPass is one provider run of the command.
type importPass struct {
	// provider fetches the candidates.
	provider places_service.Provider
	// name labels the pass in logs and selects its provider.
	name string
	// enrich merges details into matched places instead of rewriting them.
	enrich bool
	// skipPrune keeps unseen places, because a paged fetch is partial.
	skipPrune bool
}

// importPasses builds the provider runs of -provider. "all" runs OSM first,
// because it is the base catalog, and 2GIS second, because it only enriches.
// With pbfPath the OSM pass streams that file instead of querying Overpass.
func importPasses(
	providerName, overpassURLs, twogisKey, twogisQueries, pbfPath, bbox string,
	wikipedia bool,
) ([]importPass, error) {
	osmPass := func() (importPass, error) {
		if pbfPath != "" {
			pbfProvider, err := newPBFProvider(pbfPath, bbox, wikipedia)
			if err != nil {
				return importPass{}, err
			}
			// A PBF extract does not retain the identity of every node in
			// memory, so an unseen place is no proof that it disappeared.
			return importPass{name: "osm-pbf", provider: pbfProvider, skipPrune: true}, nil
		}
		overpass := places_osm_provider.NewOverpassClient()
		if overpassURLs != "" {
			overpass = places_osm_provider.NewOverpassClient(strings.Split(overpassURLs, ",")...)
		}
		osmProvider := places_osm_provider.NewProvider(overpass)
		if wikipedia {
			osmProvider.Wikipedia = places_osm_provider.NewWikiEnricher()
		}
		return importPass{name: "osm", provider: osmProvider}, nil
	}
	twogisPass := func() (importPass, error) {
		if strings.TrimSpace(twogisKey) == "" {
			return importPass{}, errTwoGISKeyRequired
		}
		twoGIS := places_twogis_provider.NewProvider(places_twogis_provider.NewClient(twogisKey))
		if twogisQueries != "" {
			twoGIS.Queries = splitQueries(twogisQueries)
		}
		return importPass{
			name:     "2gis",
			provider: twoGIS,
			enrich:   true,
			// Paged search results are partial: an unseen object is no proof
			// that it is gone.
			skipPrune: true,
		}, nil
	}

	switch providerName {
	case "osm":
		pass, err := osmPass()
		if err != nil {
			return nil, err
		}
		return []importPass{pass}, nil
	case "2gis":
		if pbfPath != "" {
			return nil, errPBFIsOSMOnly
		}
		pass, err := twogisPass()
		if err != nil {
			return nil, err
		}
		return []importPass{pass}, nil
	case "all":
		osm, err := osmPass()
		if err != nil {
			return nil, err
		}
		twoGIS, err := twogisPass()
		if err != nil {
			return nil, err
		}
		return []importPass{osm, twoGIS}, nil
	default:
		return nil, fmt.Errorf("%w: %q", errUnknownProvider, providerName)
	}
}

// newPBFProvider opens a local OSM PBF file as the OSM source. An explicit
// bounding box filters the stream, so a regional extract can feed one city.
func newPBFProvider(path, bbox string, wikipedia bool) (*places_osm_provider.PBFProvider, error) {
	provider := &places_osm_provider.PBFProvider{
		Open: func() (io.ReadCloser, error) { return os.Open(path) }, //nolint:gosec // the operator chooses the file
	}
	if strings.TrimSpace(bbox) != "" {
		filter, err := domain.ParseBBox(bbox)
		if err != nil {
			return nil, err
		}
		provider.Filter = &filter
	}
	if wikipedia {
		provider.Wikipedia = places_osm_provider.NewWikiEnricher()
	}
	return provider, nil
}

// connectTimeout bounds establishing one database connection so an
// unreachable host cannot hang the import until the OS TCP timeout.
const connectTimeout = 5 * time.Second

// openPool connects to the route_generator database using the shared
// PostgreSQL environment variables.
func openPool(ctx context.Context, cfg config.Postgres) (*pgxpool.Pool, error) {
	poolConfig, err := pgxpool.ParseConfig(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("parse postgres config: %w", err)
	}
	poolConfig.ConnConfig.ConnectTimeout = connectTimeout

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to postgres: %w", err)
	}
	return pool, nil
}

// newImporter wires the provider, the PostgreSQL repository and the Nominatim
// geocoder. A nil pool is passed as a nil interface so dry runs never call the
// database.
func newImporter(
	pool *pgxpool.Pool,
	opTimeout time.Duration,
	provider places_service.Provider,
) *places_service.Importer {
	var repository places_service.PlaceRepository
	if pool != nil {
		postgresRepository := places_postgres_repository.New(pool)
		postgresRepository.OpTimeout = opTimeout
		repository = postgresRepository
	}

	return places_service.New(repository, provider, places_geocoder.NewNominatimClient())
}

// splitQueries splits the comma-separated query flag and drops empty entries.
func splitQueries(value string) []string {
	queries := make([]string, 0)
	for query := range strings.SplitSeq(value, ",") {
		if trimmed := strings.TrimSpace(query); trimmed != "" {
			queries = append(queries, trimmed)
		}
	}
	return queries
}

// logAmbiguities prints the probable duplicates a run refused to merge.
func logAmbiguities(matches []places_service.AmbiguousMatch, total int) {
	for _, match := range matches {
		log.Printf("ambiguous: %q ~ %q (place %d, %.0f m): %s",
			match.CandidateName, match.ExistingName, match.ExistingPlaceID, match.DistanceMeters, match.Reason)
	}
	if total > len(matches) {
		log.Printf("ambiguous: %d more not shown", total-len(matches))
	}
}

// logStats prints the counters of one run and the sampled failure causes.
func logStats(stats places_service.Stats, elapsed time.Duration) {
	log.Printf(
		"fetched=%d mapped=%d inserted=%d updated=%d skipped=%d failed=%d deactivated=%d elapsed=%s",
		stats.Fetched,
		stats.Mapped,
		stats.Inserted,
		stats.Updated,
		stats.Skipped,
		stats.Failed,
		stats.Deactivated,
		elapsed.Round(time.Millisecond),
	)
	for _, sample := range stats.FailureSamples {
		log.Printf("failure: %s", sample)
	}
	const maxLoggedDiagnostics = 15
	for index, diagnostic := range stats.Diagnostics {
		if index == maxLoggedDiagnostics {
			log.Printf("diagnostic: %d more not shown", len(stats.Diagnostics)-index)
			break
		}
		log.Printf("diagnostic: %s x%d", diagnostic.Reason, diagnostic.Count)
	}
}
