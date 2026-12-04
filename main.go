package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func versionString(version, commit, date string) string {
	return fmt.Sprintf("bottleneck %s (%s) %s", version, commit, date)
}

// GraphQL Response Structures

func main() {
	showVersion := flag.Bool("version", false, "Print version and exit")
	excludeOutliers := flag.Bool("exclude-outliers", false, "Exclude top and bottom 5% of outliers")
	limit := flag.Int("limit", 100, "Max number of merged PRs to fetch (max 100 per request)")
	openLimit := flag.Int("open-limit", 100, "Max number of open PRs to fetch (max 100 per request)")
	reqTimeout := flag.Duration("timeout", 30*time.Second, "Timeout for each API request")
	reqDelay := flag.Duration("delay", 200*time.Millisecond, "Delay between API requests to avoid rate limits")
	maxRetries := flag.Int("retries", 2, "Number of retries for transient gh GraphQL failures")
	sinceStr := flag.String("since", "", "Only include PRs created on/after this date (RFC3339 or YYYY-MM-DD)")
	untilStr := flag.String("until", "", "Only include PRs created on/before this date (RFC3339 or YYYY-MM-DD)")
	teamFile := flag.String("team", "", "Path to team YAML file (mutually exclusive with positional repo argument)")
	reportModeStr := flag.String("report", "full", "Output mode: full, summary, table, json")
	saModeStr := flag.String("service-accounts", "separate", "How to handle service accounts: separate, exclude, label")
	var saLogins stringListFlag
	flag.Var(&saLogins, "service-account", "Service account login to exclude/separate/label (repeatable or comma-separated; single-repo mode)")
	staleDays := flag.Int("stale-days", 7, "Days without update before an open PR is considered stale")
	ghostHours := flag.Int("ghost-hours", 48, "Hours before a requested reviewer is considered a ghost")
	heroWarningPct := flag.Float64("hero-warning-pct", 20, "Review share percentage to flag a hero warning")
	heroHighPct := flag.Float64("hero-high-pct", 30, "Review share percentage to flag high hero load")
	heroCriticalPct := flag.Float64("hero-critical-pct", 50, "Review share percentage to flag critical hero load")
	flag.Parse()

	if *showVersion {
		fmt.Println(versionString(version, commit, date))
		return
	}

	// Validate report mode
	rMode := ReportMode(*reportModeStr)
	switch rMode {
	case ReportFull, ReportSummary, ReportTable, ReportJSON:
	default:
		fmt.Fprintf(os.Stderr, "Error: --report must be one of: full, summary, table, json\n")
		os.Exit(1)
	}

	// Validate SA mode
	saMode := SAMode(*saModeStr)
	switch saMode {
	case SAModeSeparate, SAModeExclude, SAModeLabel:
	default:
		fmt.Fprintf(os.Stderr, "Error: --service-accounts must be one of: separate, exclude, label\n")
		os.Exit(1)
	}

	since, err := parseDateFlag(*sinceStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid --since: %v\n", err)
		os.Exit(1)
	}
	until, err := parseDateFlag(*untilStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: invalid --until: %v\n", err)
		os.Exit(1)
	}

	flags := runFlags{
		excludeOutliers: *excludeOutliers,
		limit:           *limit,
		openLimit:       *openLimit,
		reqTimeout:      *reqTimeout,
		reqDelay:        *reqDelay,
		maxRetries:      *maxRetries,
		since:           since,
		until:           until,
		reportMode:      rMode,
		saMode:          saMode,
		thresholds: Thresholds{
			StaleDays:       *staleDays,
			GhostHours:      *ghostHours,
			HeroWarningPct:  *heroWarningPct,
			HeroHighPct:     *heroHighPct,
			HeroCriticalPct: *heroCriticalPct,
		},
	}

	args := flag.Args()

	// Mutually exclusive: --team vs positional arg
	if *teamFile != "" && len(args) > 0 {
		fmt.Fprintln(os.Stderr, "Error: --team and a positional <owner/repo> argument are mutually exclusive.")
		os.Exit(1)
	}

	if *teamFile != "" {
		cfg, err := loadTeamConfig(*teamFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading team file: %v\n", err)
			os.Exit(1)
		}
		runTeamAnalysis(cfg, flags)
		return
	}

	// Single-repo mode
	if len(args) < 1 {
		fmt.Fprintln(os.Stderr, "Usage: bottleneck [flags] <owner/repo>")
		fmt.Fprintln(os.Stderr, "       bottleneck --team <team.yml> [flags]")
		flag.PrintDefaults()
		os.Exit(1)
	}
	repo := args[0]
	parts := strings.Split(repo, "/")
	if len(parts) != 2 {
		fmt.Fprintln(os.Stderr, "Error: Repo must be in format owner/repo")
		os.Exit(1)
	}
	owner, name := parts[0], parts[1]

	saSet := toSet([]string(saLogins))

	fmt.Printf("🔍 Fetching merged PRs for %s (limit %d)...\n", repo, flags.limit)
	mergedPRs, err := fetchPRsWithOptions(FetchOptions{Owner: owner, Name: name, Limit: flags.limit, State: "MERGED", Timeout: flags.reqTimeout, Delay: flags.reqDelay, MaxRetries: flags.maxRetries, Since: flags.since, Until: flags.until})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching merged PRs: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("🔍 Fetching open PRs for %s (limit %d)...\n", repo, flags.openLimit)
	openPRs, err := fetchPRsWithOptions(FetchOptions{Owner: owner, Name: name, Limit: flags.openLimit, State: "OPEN", Timeout: flags.reqTimeout, Delay: flags.reqDelay, MaxRetries: flags.maxRetries, Since: flags.since, Until: flags.until})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching open PRs: %v\n", err)
	}

	if len(mergedPRs) == 0 && len(openPRs) == 0 {
		fmt.Println("No PRs found.")
		return
	}

	printSingleRepoReport(repo, mergedPRs, openPRs, flags, saSet)
}

// runTeamAnalysis orchestrates multi-repo analysis.
func runTeamAnalysis(cfg TeamConfig, flags runFlags) {
	members := toSet(cfg.Members)
	serviceAccounts := toSet(cfg.ServiceAccounts)

	var results []RepoResult

	for _, repo := range cfg.Repos {
		parts := strings.Split(repo, "/")
		if len(parts) != 2 {
			fmt.Fprintf(os.Stderr, "Warning: skipping invalid repo %q (expected owner/repo)\n", repo)
			continue
		}
		owner, name := parts[0], parts[1]

		fmt.Printf("🔍 [%s] Fetching merged PRs (limit %d)...\n", repo, flags.limit)
		merged, err := fetchPRsWithOptions(FetchOptions{Owner: owner, Name: name, Limit: flags.limit, State: "MERGED", Timeout: flags.reqTimeout, Delay: flags.reqDelay, MaxRetries: flags.maxRetries, Since: flags.since, Until: flags.until})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: [%s] error fetching merged PRs: %v\n", repo, err)
		}

		fmt.Printf("🔍 [%s] Fetching open PRs (limit %d)...\n", repo, flags.openLimit)
		open, err := fetchPRsWithOptions(FetchOptions{Owner: owner, Name: name, Limit: flags.openLimit, State: "OPEN", Timeout: flags.reqTimeout, Delay: flags.reqDelay, MaxRetries: flags.maxRetries, Since: flags.since, Until: flags.until})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: [%s] error fetching open PRs: %v\n", repo, err)
		}

		// Annotate service accounts
		annotateServiceAccounts(merged, serviceAccounts)
		annotateServiceAccounts(open, serviceAccounts)

		results = append(results, RepoResult{
			Repo:      repo,
			MergedPRs: merged,
			OpenPRs:   open,
		})
	}

	if len(results) == 0 {
		fmt.Println("No data fetched.")
		return
	}

	switch flags.reportMode {
	case ReportJSON:
		printTeamJSON(cfg, results, members, serviceAccounts, flags)
	case ReportTable:
		printTeamTable(cfg, results, members, serviceAccounts, flags)
		fmt.Println()
		printTeamConsolidated(cfg, results, members, serviceAccounts, flags)
	case ReportSummary:
		printTeamConsolidated(cfg, results, members, serviceAccounts, flags)
	default: // full
		for _, r := range results {
			fmt.Printf("\n%s\n", strings.Repeat("=", 60))
			fmt.Printf("📦 REPOSITORY: %s\n", r.Repo)
			fmt.Println(strings.Repeat("=", 60))
			printSingleRepoWithSAMode(r.MergedPRs, r.OpenPRs, flags, serviceAccounts)
		}
		fmt.Printf("\n%s\n", strings.Repeat("=", 60))
		fmt.Printf("🏢 TEAM CONSOLIDATED REPORT: %s\n", cfg.Name)
		fmt.Println(strings.Repeat("=", 60))
		printTeamConsolidated(cfg, results, members, serviceAccounts, flags)
	}
}
