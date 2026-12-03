package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

func splitBySA(prs []PullRequest, saSet map[string]bool, mode SAMode) (human []PullRequest, bots []PullRequest) {
	for _, pr := range prs {
		if pr.IsServiceAccount || saSet[pr.Author] {
			bots = append(bots, pr)
		} else {
			human = append(human, pr)
		}
	}
	switch mode {
	case SAModeExclude:
		return human, nil
	case SAModeLabel:
		// merge back — callers will label by checking IsServiceAccount
		return append(human, bots...), nil
	default: // separate
		return human, bots
	}
}

func printSingleRepoReport(repo string, mergedPRs, openPRs []PullRequest, flags runFlags, saSet map[string]bool) {
	mode := flags.reportMode
	if mode == "" {
		mode = ReportFull
	}

	annotateServiceAccounts(mergedPRs, saSet)
	annotateServiceAccounts(openPRs, saSet)

	result := RepoResult{Repo: repo, MergedPRs: mergedPRs, OpenPRs: openPRs}
	cfg := TeamConfig{Name: repo}
	emptyMembers := map[string]bool{}

	switch mode {
	case ReportJSON:
		printSingleRepoJSON(repo, mergedPRs, openPRs, flags, saSet)
	case ReportTable:
		printTeamTable(cfg, []RepoResult{result}, emptyMembers, saSet, flags)
	case ReportSummary:
		printTeamConsolidated(cfg, []RepoResult{result}, emptyMembers, saSet, flags)
	default: // full
		printSingleRepoWithSAMode(mergedPRs, openPRs, flags, saSet)
	}
}

func printSingleRepoJSON(repo string, mergedPRs, openPRs []PullRequest, flags runFlags, saSet map[string]bool) {
	humanMerged, _ := splitBySA(mergedPRs, saSet, flags.saMode)
	humanOpen, _ := splitBySA(openPRs, saSet, flags.saMode)
	if flags.excludeOutliers && len(humanMerged) > 0 {
		humanMerged = filterOutliers(humanMerged)
	}
	stats := buildJSONRepoStats(repo, humanMerged, humanOpen, nil, saSet, flags.thresholds)
	report := JSONReport{
		Repos:        []JSONRepoStats{stats},
		Consolidated: &stats,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(report)
}

func printSingleRepo(mergedPRs, openPRs []PullRequest, flags runFlags) {
	printSingleRepoWithSAMode(mergedPRs, openPRs, flags, nil)
}

func printSingleRepoWithSAMode(mergedPRs, openPRs []PullRequest, flags runFlags, saSet map[string]bool) {
	humanMerged, botMerged := splitBySA(mergedPRs, saSet, flags.saMode)
	humanOpen, _ := splitBySA(openPRs, saSet, flags.saMode)

	if len(humanMerged) > 0 {
		prs := humanMerged
		if flags.excludeOutliers {
			orig := len(prs)
			prs = filterOutliers(prs)
			fmt.Printf("✂️  Outlier filtering active. Reduced from %d to %d PRs.\n", orig, len(prs))
		}
		fmt.Println(strings.Repeat("-", 60))
		printGeneralStats(prs)
		fmt.Println(strings.Repeat("-", 60))
		printReviewStats(prs)
		fmt.Println(strings.Repeat("-", 60))
		printSizeAnalysis(prs)
		fmt.Println(strings.Repeat("-", 60))
		printHotspots(prs)
		fmt.Println(strings.Repeat("-", 60))
		printLongTailAuthors(prs)
		fmt.Println(strings.Repeat("-", 60))
		printTrends(prs)
		fmt.Println(strings.Repeat("-", 60))
		printForecast(prs)
		fmt.Println(strings.Repeat("-", 60))
		printHistogram(prs)
		fmt.Println(strings.Repeat("-", 60))
		printHeroAnalysis(prs, flags.thresholds)
		fmt.Println(strings.Repeat("-", 60))
	}

	if len(humanOpen) > 0 {
		printStaleAnalysis(humanOpen, flags.thresholds.StaleDays)
		fmt.Println(strings.Repeat("-", 60))
		printGhostAnalysis(humanOpen, flags.thresholds.GhostHours)
		fmt.Println(strings.Repeat("-", 60))
	}

	// Service account section (only in separate mode)
	if flags.saMode == SAModeSeparate && len(botMerged) > 0 {
		printServiceAccountActivity(botMerged, openPRs, saSet)
		fmt.Println(strings.Repeat("-", 60))
	}
}

// --- Team consolidated report ---

func printTeamConsolidated(cfg TeamConfig, results []RepoResult, members, serviceAccounts map[string]bool, flags runFlags) {
	// Pool all PRs
	var allMerged, allOpen []PullRequest
	for _, r := range results {
		allMerged = append(allMerged, r.MergedPRs...)
		allOpen = append(allOpen, r.OpenPRs...)
	}

	humanMerged, botMerged := splitBySA(allMerged, serviceAccounts, flags.saMode)
	humanOpen, _ := splitBySA(allOpen, serviceAccounts, flags.saMode)

	prs := humanMerged
	if flags.excludeOutliers && len(prs) > 0 {
		prs = filterOutliers(prs)
	}

	if len(prs) > 0 {
		fmt.Println(strings.Repeat("-", 60))
		printGeneralStats(prs)
		fmt.Println(strings.Repeat("-", 60))
		printReviewStats(prs)
		fmt.Println(strings.Repeat("-", 60))
		printSizeAnalysis(prs)
		fmt.Println(strings.Repeat("-", 60))
		printHotspots(prs)
		fmt.Println(strings.Repeat("-", 60))
		printLongTailAuthors(prs)
		fmt.Println(strings.Repeat("-", 60))
		printTrends(prs)
		fmt.Println(strings.Repeat("-", 60))
		printForecast(prs)
		fmt.Println(strings.Repeat("-", 60))
		printHistogram(prs)
		fmt.Println(strings.Repeat("-", 60))
		printHeroAnalysis(prs, flags.thresholds)
		fmt.Println(strings.Repeat("-", 60))
	}

	if len(humanOpen) > 0 {
		printStaleAnalysis(humanOpen, flags.thresholds.StaleDays)
		fmt.Println(strings.Repeat("-", 60))
		printGhostAnalysis(humanOpen, flags.thresholds.GhostHours)
		fmt.Println(strings.Repeat("-", 60))
	}

	if len(members) > 0 {
		printMemberActivity(allMerged, members)
		fmt.Println(strings.Repeat("-", 60))
	}

	if flags.saMode == SAModeSeparate && len(botMerged) > 0 {
		printServiceAccountActivity(botMerged, allOpen, serviceAccounts)
		fmt.Println(strings.Repeat("-", 60))
	}
}

// --- Table report ---

func printTeamTable(cfg TeamConfig, results []RepoResult, members, serviceAccounts map[string]bool, flags runFlags) {
	fmt.Printf("\n🏢 TEAM: %s\n", cfg.Name)
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("%-30s %6s %8s %8s %10s %6s %6s\n",
		"REPO", "PRs", "AVG", "MEDIAN", "1ST REV", "STALE", "GHOSTS")
	fmt.Println(strings.Repeat("-", 80))

	for _, r := range results {
		humanMerged, _ := splitBySA(r.MergedPRs, serviceAccounts, flags.saMode)
		humanOpen, _ := splitBySA(r.OpenPRs, serviceAccounts, flags.saMode)

		prs := humanMerged
		if flags.excludeOutliers && len(prs) > 0 {
			prs = filterOutliers(prs)
		}

		avgMerge, medianMerge := calcAvgMedian(prs)
		avgFirstReview := calcAvgFirstReview(prs)
		staleCount := countStale(humanOpen, flags.thresholds.StaleDays)
		ghostCount := countGhosts(humanOpen, flags.thresholds.GhostHours)

		repoDisplay := r.Repo
		if len(repoDisplay) > 28 {
			repoDisplay = "..." + repoDisplay[len(repoDisplay)-25:]
		}

		fmt.Printf("%-30s %6d %8s %8s %10s %6d %6d\n",
			repoDisplay,
			len(prs),
			humanizeDurationShort(avgMerge),
			humanizeDurationShort(medianMerge),
			humanizeDurationShort(avgFirstReview),
			staleCount,
			ghostCount,
		)
	}
	fmt.Println(strings.Repeat("-", 80))

	// Totals row
	var allMerged, allOpen []PullRequest
	for _, r := range results {
		allMerged = append(allMerged, r.MergedPRs...)
		allOpen = append(allOpen, r.OpenPRs...)
	}
	humanMerged, _ := splitBySA(allMerged, serviceAccounts, flags.saMode)
	humanOpen, _ := splitBySA(allOpen, serviceAccounts, flags.saMode)
	if flags.excludeOutliers && len(humanMerged) > 0 {
		humanMerged = filterOutliers(humanMerged)
	}
	avgMerge, medianMerge := calcAvgMedian(humanMerged)
	avgFirstReview := calcAvgFirstReview(humanMerged)
	staleCount := countStale(humanOpen, flags.thresholds.StaleDays)
	ghostCount := countGhosts(humanOpen, flags.thresholds.GhostHours)

	fmt.Printf("%-30s %6d %8s %8s %10s %6d %6d\n",
		"TOTAL",
		len(humanMerged),
		humanizeDurationShort(avgMerge),
		humanizeDurationShort(medianMerge),
		humanizeDurationShort(avgFirstReview),
		staleCount,
		ghostCount,
	)
}

// --- JSON report ---

func printTeamJSON(cfg TeamConfig, results []RepoResult, members, serviceAccounts map[string]bool, flags runFlags) {
	report := JSONReport{
		SchemaVersion: "1",
		TeamName:      cfg.Name,
	}

	for _, r := range results {
		humanMerged, _ := splitBySA(r.MergedPRs, serviceAccounts, flags.saMode)
		humanOpen, _ := splitBySA(r.OpenPRs, serviceAccounts, flags.saMode)
		if flags.excludeOutliers && len(humanMerged) > 0 {
			humanMerged = filterOutliers(humanMerged)
		}
		stats := buildJSONRepoStats(r.Repo, humanMerged, humanOpen, members, serviceAccounts, flags.thresholds)
		report.Repos = append(report.Repos, stats)
	}

	// Consolidated
	var allMerged, allOpen []PullRequest
	for _, r := range results {
		allMerged = append(allMerged, r.MergedPRs...)
		allOpen = append(allOpen, r.OpenPRs...)
	}
	humanMerged, _ := splitBySA(allMerged, serviceAccounts, flags.saMode)
	humanOpen, _ := splitBySA(allOpen, serviceAccounts, flags.saMode)
	if flags.excludeOutliers && len(humanMerged) > 0 {
		humanMerged = filterOutliers(humanMerged)
	}
	consolidated := buildJSONRepoStats("consolidated", humanMerged, humanOpen, members, serviceAccounts, flags.thresholds)
	report.Consolidated = &consolidated

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(report)
}

func buildJSONRepoStats(repo string, merged, open []PullRequest, members, serviceAccounts map[string]bool, thresholds Thresholds) JSONRepoStats {
	avgMerge, medianMerge := calcAvgMedian(merged)
	avgFirstReview := calcAvgFirstReview(merged)

	ghosts := ghostNames(open, thresholds.GhostHours)
	heroes := buildHeroList(merged, thresholds.HeroWarningPct)

	stats := JSONRepoStats{
		Repo:            repo,
		MergedCount:     len(merged),
		OpenCount:       len(open),
		AvgMergeTime:    humanizeDuration(avgMerge),
		MedianMergeTime: humanizeDuration(medianMerge),
		AvgTimeToReview: humanizeDuration(avgFirstReview),
		StaleCount:      countStale(open, thresholds.StaleDays),
		GhostReviewers:  ghosts,
		Heroes:          heroes,
	}

	if len(members) > 0 {
		stats.MemberActivity = buildActivityList(merged, members)
	}
	if len(serviceAccounts) > 0 {
		stats.ServiceAccountActivity = buildActivityList(merged, serviceAccounts)
	}

	return stats
}

// --- Member activity ---

func printMemberActivity(prs []PullRequest, members map[string]bool) {
	fmt.Println("👥 TEAM MEMBER ACTIVITY")
	fmt.Println("   • Concept: PRs authored and reviews given by each known team member.")
	fmt.Println("   • Why:     Surfaces uneven load distribution and who might need support.")
	fmt.Println("")

	type stat struct {
		prs     int
		reviews int
	}
	activity := make(map[string]*stat)
	for m := range members {
		activity[m] = &stat{}
	}

	for _, pr := range prs {
		if s, ok := activity[pr.Author]; ok {
			s.prs++
		}
		for _, reviewer := range pr.Reviewers {
			if s, ok := activity[reviewer]; ok {
				s.reviews++
			}
		}
	}

	type entry struct {
		name    string
		prs     int
		reviews int
	}
	var entries []entry
	for name, s := range activity {
		entries = append(entries, entry{name, s.prs, s.reviews})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].name < entries[j].name })

	for _, e := range entries {
		fmt.Printf("   %-20s: %3d PRs authored, %3d reviews given\n", e.name, e.prs, e.reviews)
	}
}

func printServiceAccountActivity(botMerged, allOpen []PullRequest, saSet map[string]bool) {
	fmt.Println("🤖 SERVICE ACCOUNT ACTIVITY")
	fmt.Println("   • Concept: PRs opened and reviews given by service accounts (bots).")
	fmt.Println("   • Why:     Tracks automated tooling load; bots are not bottlenecks but skew human metrics.")
	fmt.Println("")

	type stat struct {
		prs     int
		reviews int
	}
	activity := make(map[string]*stat)

	for _, pr := range botMerged {
		if _, ok := activity[pr.Author]; !ok {
			activity[pr.Author] = &stat{}
		}
		activity[pr.Author].prs++
		for _, reviewer := range pr.Reviewers {
			if saSet[reviewer] {
				if _, ok := activity[reviewer]; !ok {
					activity[reviewer] = &stat{}
				}
				activity[reviewer].reviews++
			}
		}
	}

	if len(activity) == 0 {
		fmt.Println("   No service account activity found.")
		return
	}

	var names []string
	for n := range activity {
		names = append(names, n)
	}
	sort.Strings(names)

	for _, name := range names {
		s := activity[name]
		fmt.Printf("   %-25s: %3d PRs opened, %3d reviews given\n", name, s.prs, s.reviews)
	}
}
