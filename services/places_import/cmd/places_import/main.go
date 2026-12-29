// Command places_import synchronizes route_generator.places from
// OpenStreetMap, All The Places, 2GIS and the Wikipedia/Wikidata APIs.
//
// Every city is geocoded through Nominatim unless -bbox is given; -pbf
// streams a local OSM extract and -atp reads an All The Places GeoJSON file
// instead of Overpass. Database runs read the shared PostgreSQL variables and
// can import once, on -schedule, or with -dry-run. See the flag descriptions
// for the provider and cleanup modes.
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
	places_atp_provider "github.com/AlexeyBobkovDev/tripmate/services/places_import/internal/features/places/provider/alltheplaces"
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
	// errATPCannotBeTwoGIS is returned when -atp is combined with the 2GIS provider.
	errATPCannotBeTwoGIS = errors.New("-atp cannot be combined with -provider 2gis")
	// errConflictingSources is returned when both -pbf and -atp are given.
	errConflictingSources = errors.New("-pbf and -atp cannot be used together")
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

// defaultPlaceLanguage is the language of names and descriptions when
// -language is omitted.
const defaultPlaceLanguage = "ru"

// defaultPlaceCurrency is used for a free place when OSM carries no currency.
const defaultPlaceCurrency = "RUB"

// cliOptions holds the parsed command-line flags of one run.
type cliOptions struct {
	City             string
	BBox             string
	ProviderName     string
	OverpassURLs     string
	TwoGISKey        string
	TwoGISQueries    string
	PBFPath          string
	ATPPath          string
	CleanupSince     string
	Language         string
	Currency         string
	PhoneCountryCode string
	Limit            int
	BatchSize        int
	DryRun           bool
	Wikipedia        bool
	Refresh          bool
	CleanupApply     bool
	Schedule         time.Duration
}

// parseOptions parses args (the command line without the program name). It
// returns flag.ErrHelp when -h or -help is passed.
func parseOptions(args []string) (cliOptions, error) {
	flags := flag.NewFlagSet("places_import", flag.ContinueOnError)
	var opts cliOptions
	flags.StringVar(&opts.City, "city", places_service.DefaultCity, "free-form city name; geocoded unless -bbox is given")
	flags.StringVar(&opts.BBox, "bbox", "", "bounding box south,west,north,east (default: city default or Nominatim geocode)")
	flags.IntVar(&opts.Limit, "limit", 0, "maximum number of mapped places to process (0 = all)")
	flags.BoolVar(&opts.DryRun, "dry-run", false, "map and report without writing to the database")
	flags.StringVar(&opts.OverpassURLs, "overpass", "", "comma-separated Overpass endpoints (default: built-in mirror list)")
	flags.StringVar(&opts.ProviderName, "provider", "osm", "places source: osm, 2gis or all (osm then 2gis)")
	flags.BoolVar(&opts.Wikipedia, "wikipedia", true, "enrich OSM elements from their wikipedia/wikidata tags")
	flags.StringVar(&opts.TwoGISKey, "twogis-key", os.Getenv("TWOGIS_API_KEY"), "2GIS Places API key (provider 2gis)")
	flags.StringVar(&opts.TwoGISQueries, "twogis-queries", "", "comma-separated 2GIS search queries (default: built-in rubric list)")
	flags.BoolVar(&opts.Refresh, "refresh", true, "rewrite existing places from upstream data (false: keep existing rows)")
	flags.StringVar(&opts.PBFPath, "pbf", "", "local OSM PBF file (for example a Geofabrik extract) instead of Overpass")
	flags.StringVar(&opts.ATPPath, "atp", "", "local All The Places GeoJSON file (alltheplaces.xyz) instead of Overpass")
	flags.IntVar(&opts.BatchSize, "batch", 0, "candidates per database transaction in streaming mode (0 = 100)")
	flags.DurationVar(&opts.Schedule, "schedule", 0, "run imports periodically with this interval (0 = run once)")
	flags.StringVar(&opts.CleanupSince, "cleanup-since", "", "RFC3339 time: list places created and fully synced after it (cleanup dry run)")
	flags.BoolVar(&opts.CleanupApply, "cleanup-apply", false, "with -cleanup-since: delete the listed places instead of only listing them")
	flags.StringVar(&opts.Language, "language", defaultPlaceLanguage, "place language: ru, en, local (plain OSM tags) or any OSM language code")
	flags.StringVar(&opts.Currency, "currency", defaultPlaceCurrency, "currency of a free place when OSM gives none")
	flags.StringVar(&opts.PhoneCountryCode, "phone-country-code", "7", "country code prepended to national phone numbers without a + (7 keeps the Russian 8/7 expansion)")
	if err := flags.Parse(args); err != nil {
		return cliOptions{}, err
	}
	return opts, nil
}

// run parses the flags, connects to PostgreSQL unless dry-running, and
// synchronizes the places. It logs the run statistics and returns the sync
// error.
func run() error {
	opts, err := parseOptions(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var (
		pool      *pgxpool.Pool
		opTimeout time.Duration
	)
	if !opts.DryRun {
		cfg, configErr := config.FromEnv()
		if configErr != nil {
			return configErr
		}
		opTimeout = cfg.OpTimeout
		var poolErr error
		pool, poolErr = openPool(ctx, cfg)
		if poolErr != nil {
			return poolErr
		}
		defer pool.Close()
	}

	if opts.CleanupSince != "" {
		return cleanup(ctx, pool, opTimeout, opts.CleanupSince, opts.CleanupApply)
	}

	passes, err := importPasses(opts)
	if err != nil {
		return err
	}

	options := places_service.Options{
		City:      opts.City,
		BBox:      opts.BBox,
		Limit:     opts.Limit,
		DryRun:    opts.DryRun,
		Refresh:   opts.Refresh,
		BatchSize: opts.BatchSize,
	}
	job := func(ctx context.Context) (places_service.Stats, error) {
		return runPasses(ctx, pool, opTimeout, passes, options)
	}

	if opts.Schedule <= 0 {
		_, err := job(ctx)
		return err
	}
	scheduler := places_scheduler.New(places_scheduler.Config{
		Interval: opts.Schedule,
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
// With PBFPath the OSM pass streams that file and with ATPPath it reads an
// All The Places GeoJSON file instead of querying Overpass.
func importPasses(opts cliOptions) ([]importPass, error) {
	if opts.PBFPath != "" && opts.ATPPath != "" {
		return nil, errConflictingSources
	}

	switch opts.ProviderName {
	case "osm":
		pass, err := newOSMPass(opts)
		if err != nil {
			return nil, err
		}
		return []importPass{pass}, nil
	case "2gis":
		if opts.PBFPath != "" {
			return nil, errPBFIsOSMOnly
		}
		if opts.ATPPath != "" {
			return nil, errATPCannotBeTwoGIS
		}
		pass, err := newTwoGISPass(opts)
		if err != nil {
			return nil, err
		}
		return []importPass{pass}, nil
	case "all":
		osm, err := newOSMPass(opts)
		if err != nil {
			return nil, err
		}
		twoGIS, err := newTwoGISPass(opts)
		if err != nil {
			return nil, err
		}
		return []importPass{osm, twoGIS}, nil
	default:
		return nil, fmt.Errorf("%w: %q", errUnknownProvider, opts.ProviderName)
	}
}

// newOSMPass builds the base catalog pass: Overpass by default, a local PBF
// file with -pbf, or a local All The Places GeoJSON file with -atp.
func newOSMPass(opts cliOptions) (importPass, error) {
	mapper := places_osm_provider.Mapper{
		Language:         opts.Language,
		Currency:         opts.Currency,
		PhoneCountryCode: opts.PhoneCountryCode,
	}
	if opts.PBFPath != "" {
		pbfProvider, err := newPBFProvider(opts.PBFPath, opts.BBox, opts.Language, opts.Wikipedia)
		if err != nil {
			return importPass{}, err
		}
		pbfProvider.Mapper = mapper
		// A PBF extract does not retain the identity of every node in
		// memory, so an unseen place is no proof that it disappeared.
		return importPass{name: "osm-pbf", provider: pbfProvider, skipPrune: true}, nil
	}
	if opts.ATPPath != "" {
		atpProvider, err := newATPProvider(opts.ATPPath, opts.BBox, mapper)
		if err != nil {
			return importPass{}, err
		}
		// One All The Places file is one spider, not a whole city, so an
		// unseen place is no proof that it disappeared.
		return importPass{name: "alltheplaces", provider: atpProvider, skipPrune: true}, nil
	}
	overpass := places_osm_provider.NewOverpassClient()
	if opts.OverpassURLs != "" {
		overpass = places_osm_provider.NewOverpassClient(strings.Split(opts.OverpassURLs, ",")...)
	}
	osmProvider := places_osm_provider.NewProvider(overpass)
	osmProvider.Mapper = mapper
	if opts.Wikipedia {
		osmProvider.Wikipedia = newWikiEnricher(opts.Language)
	}
	return importPass{name: "osm", provider: osmProvider}, nil
}

// newTwoGISPass builds the optional 2GIS enrichment pass.
func newTwoGISPass(opts cliOptions) (importPass, error) {
	if strings.TrimSpace(opts.TwoGISKey) == "" {
		return importPass{}, errTwoGISKeyRequired
	}
	twoGIS := places_twogis_provider.NewProvider(places_twogis_provider.NewClient(opts.TwoGISKey))
	if opts.TwoGISQueries != "" {
		twoGIS.Queries = splitQueries(opts.TwoGISQueries)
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

// newWikiEnricher builds the Wikipedia/Wikidata enricher for the output
// language.
func newWikiEnricher(language string) *places_osm_provider.WikiEnricher {
	enricher := places_osm_provider.NewWikiEnricher()
	enricher.DefaultLanguage = wikiLanguage(language)
	return enricher
}

// wikiLanguage maps the place language to the language of unprefixed
// wikipedia tags: Russian stays Russian, "local" uses English and every other
// code is used as is.
func wikiLanguage(language string) string {
	switch normalized := strings.ToLower(strings.TrimSpace(language)); normalized {
	case "", "ru":
		return "ru"
	case "local":
		return "en"
	default:
		return normalized
	}
}

// newPBFProvider opens a local OSM PBF file as the OSM source. An explicit
// bounding box filters the stream, so a regional extract can feed one city.
func newPBFProvider(path, bbox, language string, wikipedia bool) (*places_osm_provider.PBFProvider, error) {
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
		provider.Wikipedia = newWikiEnricher(language)
	}
	return provider, nil
}

// newATPProvider opens a local All The Places GeoJSON file as the base source.
// An explicit bounding box filters the features, so a spider file covering
// many cities can feed one city.
func newATPProvider(
	path, bbox string,
	mapper places_osm_provider.Mapper,
) (*places_atp_provider.Provider, error) {
	provider := &places_atp_provider.Provider{
		Open:   func() (io.ReadCloser, error) { return os.Open(path) }, //nolint:gosec // the operator chooses the file
		Mapper: mapper,
	}
	if strings.TrimSpace(bbox) != "" {
		filter, err := domain.ParseBBox(bbox)
		if err != nil {
			return nil, err
		}
		provider.Filter = &filter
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
