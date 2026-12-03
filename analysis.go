package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

func calcAvgMedian(prs []PullRequest) (avg, median time.Duration) {
	if len(prs) == 0 {
		return 0, 0
	}
	var total time.Duration
	var durations []time.Duration
	for _, pr := range prs {
		d := pr.MergedAt.Sub(pr.CreatedAt)
		durations = append(durations, d)
		total += d
	}
	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })
	avg = total / time.Duration(len(prs))
	mid := len(durations) / 2
	if len(durations)%2 == 0 {
		median = (durations[mid-1] + durations[mid]) / 2
	} else {
		median = durations[mid]
	}
	return
}

func calcAvgFirstReview(prs []PullRequest) time.Duration {
	var total time.Duration
	count := 0
	for _, pr := range prs {
		if pr.FirstReviewAt != nil {
			wait := pr.FirstReviewAt.Sub(pr.CreatedAt)
			if wait > 0 {
				total += wait
				count++
			}
		}
	}
	if count == 0 {
		return 0
	}
	return total / time.Duration(count)
}

func countStale(prs []PullRequest, staleDays int) int {
	if staleDays <= 0 {
		staleDays = 7
	}
	now := time.Now()
	threshold := time.Duration(staleDays) * 24 * time.Hour
	count := 0
	for _, pr := range prs {
		if now.Sub(pr.UpdatedAt) > threshold {
			count++
		}
	}
	return count
}

func countGhosts(prs []PullRequest, ghostHours int) int {
	if ghostHours <= 0 {
		ghostHours = 48
	}
	now := time.Now()
	threshold := time.Duration(ghostHours) * time.Hour
	seen := make(map[string]bool)
	for _, pr := range prs {
		if now.Sub(pr.CreatedAt) > threshold {
			for _, r := range pr.Requested {
				seen[r] = true
			}
		}
	}
	return len(seen)
}

func ghostNames(prs []PullRequest, ghostHours int) []string {
	if ghostHours <= 0 {
		ghostHours = 48
	}
	now := time.Now()
	threshold := time.Duration(ghostHours) * time.Hour
	seen := make(map[string]bool)
	for _, pr := range prs {
		if now.Sub(pr.CreatedAt) > threshold {
			for _, r := range pr.Requested {
				seen[r] = true
			}
		}
	}
	var names []string
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

func buildHeroList(prs []PullRequest, warningPct float64) []JSONHero {
	counts := make(map[string]int)
	total := 0
	for _, pr := range prs {
		for _, r := range pr.Reviewers {
			counts[r]++
			total++
		}
	}
	if total == 0 {
		return nil
	}
	var heroes []JSONHero
	for name, c := range counts {
		pct := float64(c) / float64(total) * 100
		if warningPct <= 0 {
			warningPct = 20
		}
		if pct > warningPct {
			heroes = append(heroes, JSONHero{Login: name, Reviews: c, Percentage: math.Round(pct*10) / 10})
		}
	}
	sort.Slice(heroes, func(i, j int) bool { return heroes[i].Percentage > heroes[j].Percentage })
	return heroes
}

func buildActivityList(prs []PullRequest, filter map[string]bool) []JSONMemberActivity {
	type stat struct{ prs, reviews int }
	m := make(map[string]*stat)
	for k := range filter {
		m[k] = &stat{}
	}
	for _, pr := range prs {
		if s, ok := m[pr.Author]; ok {
			s.prs++
		}
		for _, r := range pr.Reviewers {
			if s, ok := m[r]; ok {
				s.reviews++
			}
		}
	}
	var list []JSONMemberActivity
	for name, s := range m {
		list = append(list, JSONMemberActivity{Login: name, PRs: s.prs, Reviews: s.reviews})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Login < list[j].Login })
	return list
}

func filterOutliers(prs []PullRequest) []PullRequest {
	if len(prs) < 4 {
		out := make([]PullRequest, len(prs))
		copy(out, prs)
		return out
	}
	out := make([]PullRequest, len(prs))
	copy(out, prs)
	sort.Slice(out, func(i, j int) bool {
		return out[i].MergedAt.Sub(out[i].CreatedAt) < out[j].MergedAt.Sub(out[j].CreatedAt)
	})
	cut := int(float64(len(out)) * 0.05)
	if cut == 0 {
		cut = 1
	}
	return out[cut : len(out)-cut]
}

func printGeneralStats(prs []PullRequest) {
	var totalDuration time.Duration
	var durations []time.Duration

	for _, pr := range prs {
		d := pr.MergedAt.Sub(pr.CreatedAt)
		durations = append(durations, d)
		totalDuration += d
	}

	sort.Slice(durations, func(i, j int) bool { return durations[i] < durations[j] })

	avg := totalDuration / time.Duration(len(prs))
	var median time.Duration
	mid := len(durations) / 2
	if len(durations)%2 == 0 {
		median = (durations[mid-1] + durations[mid]) / 2
	} else {
		median = durations[mid]
	}

	fmt.Println("📊 GENERAL STATISTICS")
	fmt.Println("   • Concept: Measures the total lifecycle of a Pull Request from creation to merge.")
	fmt.Println("   • Why:     High average vs median indicates outliers dragging the team down. This is your baseline velocity.")
	fmt.Println("")

	fmt.Printf("   Count:   %d\n", len(prs))
	fmt.Printf("   Average: %s\n", humanizeDuration(avg))
	fmt.Printf("   Median:  %s\n", humanizeDuration(median))
	fmt.Printf("   Min:     %s\n", humanizeDuration(durations[0]))
	fmt.Printf("   Max:     %s\n", humanizeDuration(durations[len(durations)-1]))
}

func printReviewStats(prs []PullRequest) {
	var totalWait, totalReview time.Duration
	var countWait, countReview int

	for _, pr := range prs {
		if pr.FirstReviewAt != nil {
			wait := pr.FirstReviewAt.Sub(pr.CreatedAt)
			review := pr.MergedAt.Sub(*pr.FirstReviewAt)
			if wait < 0 {
				wait = 0
			}
			if review < 0 {
				review = 0
			}
			totalWait += wait
			totalReview += review
			countWait++
			countReview++
		}
	}

	fmt.Println("🚦 REVIEW EFFICIENCY")
	fmt.Println("   • Concept: Splits time into 'Waiting for Review' vs 'Active Review Process'.")
	fmt.Println("   • Why:     Helps distinguish between a Triage problem (ignoring PRs) and a Complexity problem (hard to approve).")
	fmt.Println("")

	if countWait == 0 {
		fmt.Println("   No reviews detected (Direct merges?).")
	} else {
		avgWait := totalWait / time.Duration(countWait)
		avgReview := totalReview / time.Duration(countReview)
		fmt.Printf("   Avg Time to First Review:   %s (Triage Speed)\n", humanizeDuration(avgWait))
		fmt.Printf("   Avg Review to Merge:        %s (Coding/Fixing Speed)\n", humanizeDuration(avgReview))
	}
}

func printSizeAnalysis(prs []PullRequest) {
	fmt.Println("📐 SIZE vs SPEED ANALYSIS")
	fmt.Println("   • Concept: Correlation between lines of code changed and merge duration.")
	fmt.Println("   • Why:     Determines if 'Big PRs' are the bottleneck or if the process is slow regardless of size.")
	fmt.Println("")

	var sumX, sumY, sumXY, sumX2, sumY2 float64
	n := float64(len(prs))

	for _, pr := range prs {
		size := float64(pr.Size)
		duration := float64(pr.MergedAt.Sub(pr.CreatedAt).Hours())

		sumX += size
		sumY += duration
		sumXY += size * duration
		sumX2 += size * size
		sumY2 += duration * duration
	}

	numerator := n*sumXY - sumX*sumY
	denominator := math.Sqrt((n*sumX2 - sumX*sumX) * (n*sumY2 - sumY*sumY))

	correlation := 0.0
	if denominator != 0 {
		correlation = numerator / denominator
	}

	fmt.Printf("   Correlation Coeff: %.2f  (Range: -1.0 to +1.0)\n", correlation)

	if correlation > 0.5 {
		fmt.Println("   🚨 RESULT: Strong Positive Correlation (> 0.5)")
		fmt.Println("      Insight: Larger PRs take significantly longer to merge.")
		fmt.Println("      Action:  Break tasks into smaller, atomic PRs to speed up velocity.")
	} else if correlation > 0.3 {
		fmt.Println("   ⚠️  RESULT: Moderate Correlation (0.3 - 0.5)")
		fmt.Println("      Insight: Size is a factor, but not the only one.")
		fmt.Println("      Action:  Encourage smaller PRs, but also look for process bottlenecks.")
	} else {
		fmt.Println("   ✅ RESULT: Weak/No Correlation (< 0.3)")
		fmt.Println("      Insight: Small PRs are getting stuck just as often as huge ones.")
		fmt.Println("      Action:  Your bottleneck is likely PROCESS (Triage/CI/Availability), not code size.")
	}
}

func printHotspots(prs []PullRequest) {
	fmt.Println("🔥 DIRECTORY HOTSPOTS (Avg Merge Time)")
	fmt.Println("   • Concept: Average merge time grouped by root directory.")
	fmt.Println("   • Why:     Identifies parts of the codebase that are 'swamps'—hard to review, prone to debate, or lacking owners.")
	fmt.Println("")

	type DirStat struct {
		TotalDuration time.Duration
		Count         int
	}
	stats := make(map[string]*DirStat)

	for _, pr := range prs {
		seenDirs := make(map[string]bool)
		duration := pr.MergedAt.Sub(pr.CreatedAt)

		for _, path := range pr.FilePaths {
			parts := strings.Split(path, "/")
			root := parts[0]
			if len(parts) == 1 {
				root = "(root files)"
			}

			if !seenDirs[root] {
				if _, exists := stats[root]; !exists {
					stats[root] = &DirStat{}
				}
				stats[root].TotalDuration += duration
				stats[root].Count++
				seenDirs[root] = true
			}
		}
	}

	var dirs []string
	for d := range stats {
		dirs = append(dirs, d)
	}

	sort.Slice(dirs, func(i, j int) bool {
		return (stats[dirs[i]].TotalDuration / time.Duration(stats[dirs[i]].Count)) > (stats[dirs[j]].TotalDuration / time.Duration(stats[dirs[j]].Count))
	})

	for i, d := range dirs {
		if i >= 5 {
			break
		}
		s := stats[d]
		avg := s.TotalDuration / time.Duration(s.Count)
		fmt.Printf("   %-20s: %s (avg over %d PRs)\n", d, humanizeDuration(avg), s.Count)
	}
}

func printLongTailAuthors(prs []PullRequest) {
	fmt.Println("🐌 LONG TAIL CONTRIBUTORS (Handling the Slowest 10%)")
	fmt.Println("   • Concept: Authors frequently found in the slowest 10% of merges.")
	fmt.Println("   • Why:     These devs might be tackling the hardest problems, or they need help breaking down tasks. Prevents burnout.")
	fmt.Println("")

	sortedPRs := make([]PullRequest, len(prs))
	copy(sortedPRs, prs)
	sort.Slice(sortedPRs, func(i, j int) bool {
		return sortedPRs[i].MergedAt.Sub(sortedPRs[i].CreatedAt) > sortedPRs[j].MergedAt.Sub(sortedPRs[j].CreatedAt)
	})

	lim := len(prs) / 10
	if lim == 0 {
		lim = 1
	}
	slowest := sortedPRs[:lim]

	authorCounts := make(map[string]int)
	for _, pr := range slowest {
		authorCounts[pr.Author]++
	}

	var authors []string
	for a := range authorCounts {
		authors = append(authors, a)
	}
	sort.Slice(authors, func(i, j int) bool { return authorCounts[authors[i]] > authorCounts[authors[j]] })

	for i, a := range authors {
		if i >= 5 {
			break
		}
		fmt.Printf("   %-15s: %d slow PRs\n", a, authorCounts[a])
	}
	fmt.Println("   (Note: These authors might be tackling the hardest complexity, not working slowly.)")
}

func printTrends(prs []PullRequest) {
	fmt.Println("📈 MONTHLY TRENDS")
	fmt.Println("   • Concept: Monthly average merge times over the requested period.")
	fmt.Println("   • Why:     Spot if the team is getting faster (🚀) or bogging down (🐢) over time.")
	fmt.Println("")

	type MonthStats struct {
		TotalDuration time.Duration
		Count         int
	}
	stats := make(map[string]*MonthStats)
	var months []string

	for _, pr := range prs {
		m := pr.MergedAt.Format("2006-01")
		if _, exists := stats[m]; !exists {
			stats[m] = &MonthStats{}
			months = append(months, m)
		}
		stats[m].TotalDuration += pr.MergedAt.Sub(pr.CreatedAt)
		stats[m].Count++
	}

	sort.Strings(months)

	var prevAvg time.Duration
	for _, m := range months {
		s := stats[m]
		avg := s.TotalDuration / time.Duration(s.Count)

		trend := ""
		if prevAvg != 0 {
			if avg < prevAvg {
				trend = "🚀"
			} else if avg > prevAvg {
				trend = "🐢"
			} else {
				trend = "➖"
			}
		}
		prevAvg = avg
		fmt.Printf("   %s: %-15s (%2d PRs) %s\n", m, humanizeDuration(avg), s.Count, trend)
	}
}

func printForecast(prs []PullRequest) {
	fmt.Println("🔮 FORECAST (Next 30 Days)")
	fmt.Println("   • Concept: A 3-month moving average projection of merge times.")
	fmt.Println("   • Why:     Predicts where your velocity is heading if current habits continue.")
	fmt.Println("")

	type MonthStat struct {
		Total time.Duration
		Count int
	}
	stats := make(map[string]*MonthStat)
	var months []string

	for _, pr := range prs {
		m := pr.MergedAt.Format("2006-01")
		if _, exists := stats[m]; !exists {
			stats[m] = &MonthStat{}
			months = append(months, m)
		}
		stats[m].Total += pr.MergedAt.Sub(pr.CreatedAt)
		stats[m].Count++
	}
	sort.Strings(months)

	if len(months) < 3 {
		fmt.Println("   (Not enough data for a reliable forecast. Need 3+ months.)")
		return
	}

	last3 := months[len(months)-3:]
	var totalAvg time.Duration

	fmt.Println("   Based on last 3 months:")
	for _, m := range last3 {
		s := stats[m]
		avg := s.Total / time.Duration(s.Count)
		totalAvg += avg
		fmt.Printf("   - %s: %s\n", m, humanizeDuration(avg))
	}

	forecast := totalAvg / 3
	first := stats[last3[0]].Total / time.Duration(stats[last3[0]].Count)
	last := stats[last3[2]].Total / time.Duration(stats[last3[2]].Count)

	trendEmoji := "➡️"
	trendText := "Stable"

	diff := last - first
	threshold := first / 10

	if diff > threshold {
		trendEmoji = "📉"
		trendText = "Slowing Down"
	} else if diff < -threshold {
		trendEmoji = "📈"
		trendText = "Speeding Up"
	}

	fmt.Printf("\n   🎯 PREDICTION: ~%s / PR\n", humanizeDuration(forecast))
	fmt.Printf("   🏁 TREND:      %s %s\n", trendEmoji, trendText)
}

func printHistogram(prs []PullRequest) {
	fmt.Println("📊 MERGE TIME DISTRIBUTION")
	fmt.Println("   • Concept: Distribution of merge times into buckets.")
	fmt.Println("   • Why:     Averages lie. This reveals the 'long tail' of stuck PRs that frustrate the team.")
	fmt.Println("")

	buckets := []struct {
		Label string
		Max   time.Duration
		Count int
	}{
		{"< 1h", time.Hour, 0},
		{"1h - 1d", 24 * time.Hour, 0},
		{"1d - 1w", 7 * 24 * time.Hour, 0},
		{"1w - 1mo", 30 * 24 * time.Hour, 0},
		{"> 1mo", time.Duration(math.MaxInt64), 0},
	}

	maxCount := 0
	for _, pr := range prs {
		d := pr.MergedAt.Sub(pr.CreatedAt)
		for i := range buckets {
			if d < buckets[i].Max {
				buckets[i].Count++
				if buckets[i].Count > maxCount {
					maxCount = buckets[i].Count
				}
				break
			}
		}
	}

	for _, b := range buckets {
		barLen := 0
		if maxCount > 0 {
			barLen = (b.Count * 20) / maxCount
		}
		bar := strings.Repeat("■", barLen)
		fmt.Printf("   %-10s : %-20s (%d)\n", b.Label, bar, b.Count)
	}
}

func printHeroAnalysis(prs []PullRequest, t Thresholds) {
	fmt.Println("🦸 HERO SYNDROME DETECTOR")
	fmt.Println("   • Concept: Identifies developers reviewing a disproportionate amount of code.")
	fmt.Println("   • Why:     Heroes are single points of failure. If they leave or burn out, velocity crashes.")
	fmt.Println("")

	reviewCounts := make(map[string]int)
	totalReviews := 0

	for _, pr := range prs {
		for _, reviewer := range pr.Reviewers {
			reviewCounts[reviewer]++
			totalReviews++
		}
	}

	if totalReviews == 0 {
		fmt.Println("   No reviews found in this dataset.")
		return
	}

	type Reviewer struct {
		Name  string
		Count int
	}
	var heroes []Reviewer
	for name, count := range reviewCounts {
		heroes = append(heroes, Reviewer{name, count})
	}
	sort.Slice(heroes, func(i, j int) bool { return heroes[i].Count > heroes[j].Count })

	foundRisk := false
	for _, h := range heroes {
		percentage := float64(h.Count) / float64(totalReviews) * 100

		if t.HeroWarningPct <= 0 {
			t.HeroWarningPct = 20
		}
		if t.HeroHighPct <= 0 {
			t.HeroHighPct = 30
		}
		if t.HeroCriticalPct <= 0 {
			t.HeroCriticalPct = 50
		}
		if percentage > t.HeroWarningPct {
			riskLevel := ""
			if percentage > t.HeroCriticalPct {
				riskLevel = "🚨 CRITICAL RISK"
				foundRisk = true
			} else if percentage > t.HeroHighPct {
				riskLevel = "⚠️  High Load"
				foundRisk = true
			} else {
				riskLevel = "✅ Healthy"
			}

			fmt.Printf("   %s: %d reviews (%.1f%%) - %s\n", h.Name, h.Count, percentage, riskLevel)
		}
	}

	if !foundRisk {
		fmt.Println("   ✅ Load is well-distributed. No single reviewer is a bottleneck.")
	}
}

func printStaleAnalysis(prs []PullRequest, staleDays int) {
	fmt.Println("📉 STALE PR DETECTOR (The Graveyard)")
	fmt.Println("   • Concept: Open PRs that haven't been touched in >7 days.")
	fmt.Println("   • Why:     Stale PRs rot, cause conflicts, and discourage the team.")
	fmt.Println("")

	now := time.Now()
	if staleDays <= 0 {
		staleDays = 7
	}
	staleThreshold := time.Duration(staleDays) * 24 * time.Hour
	staleCount := 0

	for _, pr := range prs {
		if now.Sub(pr.UpdatedAt) > staleThreshold {
			staleCount++
			days := int(now.Sub(pr.UpdatedAt).Hours() / 24)
			fmt.Printf("   💀 #%d (%s) by %s - %d days inactive\n", pr.Number, limitString(pr.Title, 40), pr.Author, days)
		}
	}

	if staleCount == 0 {
		fmt.Println("   ✅ Clean board! No stale PRs found.")
	} else {
		fmt.Printf("\n   Action: Ping these authors or close the PRs.\n")
	}
}

func printGhostAnalysis(prs []PullRequest, ghostHours int) {
	fmt.Println("👻 GHOST REVIEWER DETECTOR")
	fmt.Println("   • Concept: Reviewers requested >48h ago who haven't responded.")
	fmt.Println("   • Why:     Silent blocking. The PR owner is waiting for a notification that never comes.")
	fmt.Println("")

	now := time.Now()
	if ghostHours <= 0 {
		ghostHours = 48
	}
	ghostThreshold := time.Duration(ghostHours) * time.Hour

	ghosts := make(map[string]int)

	for _, pr := range prs {
		if now.Sub(pr.CreatedAt) > ghostThreshold {
			for _, reviewer := range pr.Requested {
				ghosts[reviewer]++
			}
		}
	}

	if len(ghosts) == 0 {
		fmt.Println("   ✅ No ghosts found. Everyone is responding (or PRs are new).")
		return
	}

	var names []string
	for n := range ghosts {
		names = append(names, n)
	}
	sort.Slice(names, func(i, j int) bool { return ghosts[names[i]] > ghosts[names[j]] })

	for _, name := range names {
		count := ghosts[name]
		fmt.Printf("   👻 %s: Blocking %d PRs (>48h)\n", name, count)
	}
}
