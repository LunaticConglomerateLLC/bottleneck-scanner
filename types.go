package main

import (
	"strings"
	"time"
)

// GraphQL Response Structures
type GraphQLResponse struct {
	Data struct {
		Repository struct {
			PullRequests struct {
				Nodes    []GraphQLPullRequestNode `json:"nodes"`
				PageInfo struct {
					HasNextPage bool   `json:"hasNextPage"`
					EndCursor   string `json:"endCursor"`
				} `json:"pageInfo"`
			} `json:"pullRequests"`
		} `json:"repository"`
	} `json:"data"`
}

type GraphQLPullRequestNode struct {
	Number    int       `json:"number"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	MergedAt  time.Time `json:"mergedAt"`
	Title     string    `json:"title"`
	Additions int       `json:"additions"`
	Deletions int       `json:"deletions"`
	Author    struct {
		Login string `json:"login"`
	}
	Reviews struct {
		TotalCount int `json:"totalCount"`
		Nodes      []struct {
			CreatedAt time.Time `json:"createdAt"`
			Author    struct {
				Login string `json:"login"`
			} `json:"author"`
		}
	}
	ReviewRequests struct {
		TotalCount int `json:"totalCount"`
		Nodes      []struct {
			RequestedReviewer struct {
				Login string `json:"login"`
			} `json:"requestedReviewer"`
		}
	} `json:"reviewRequests"`
	Files struct {
		TotalCount int `json:"totalCount"`
		Nodes      []struct {
			Path string `json:"path"`
		} `json:"nodes"`
	} `json:"files"`
}

type PullRequest struct {
	Number           int
	CreatedAt        time.Time
	UpdatedAt        time.Time
	MergedAt         time.Time
	FirstReviewAt    *time.Time
	Author           string
	Title            string
	Size             int
	FilePaths        []string
	Reviewers        []string // Who actually reviewed
	Requested        []string // Who is requested (for open PRs)
	IsServiceAccount bool
}

// RepoResult holds fetched data for one repository.
type RepoResult struct {
	Repo      string
	MergedPRs []PullRequest
	OpenPRs   []PullRequest
}

// SAMode controls how service accounts are handled in output.
type SAMode string

const (
	SAModeSeparate SAMode = "separate"
	SAModeExclude  SAMode = "exclude"
	SAModeLabel    SAMode = "label"
)

// ReportMode controls the output format.
type ReportMode string

const (
	ReportFull    ReportMode = "full"
	ReportSummary ReportMode = "summary"
	ReportTable   ReportMode = "table"
	ReportJSON    ReportMode = "json"
)

// Thresholds controls configurable analysis thresholds.
type Thresholds struct {
	StaleDays       int
	GhostHours      int
	HeroWarningPct  float64
	HeroHighPct     float64
	HeroCriticalPct float64
}

func defaultThresholds() Thresholds {
	return Thresholds{StaleDays: 7, GhostHours: 48, HeroWarningPct: 20, HeroHighPct: 30, HeroCriticalPct: 50}
}

// runFlags collects all CLI flags for passing around.
type runFlags struct {
	excludeOutliers bool
	limit           int
	openLimit       int
	reqTimeout      time.Duration
	reqDelay        time.Duration
	maxRetries      int
	since           *time.Time
	until           *time.Time
	reportMode      ReportMode
	saMode          SAMode
	thresholds      Thresholds
}

// --- JSON output types ---

type JSONReport struct {
	SchemaVersion string          `json:"schema_version"`
	TeamName      string          `json:"team_name,omitempty"`
	Repos         []JSONRepoStats `json:"repos,omitempty"`
	Consolidated  *JSONRepoStats  `json:"consolidated,omitempty"`
}

type JSONRepoStats struct {
	Repo                   string               `json:"repo"`
	MergedCount            int                  `json:"merged_count"`
	OpenCount              int                  `json:"open_count"`
	AvgMergeTime           string               `json:"avg_merge_time"`
	MedianMergeTime        string               `json:"median_merge_time"`
	AvgTimeToReview        string               `json:"avg_time_to_first_review"`
	StaleCount             int                  `json:"stale_count"`
	GhostReviewers         []string             `json:"ghost_reviewers"`
	Heroes                 []JSONHero           `json:"heroes"`
	MemberActivity         []JSONMemberActivity `json:"member_activity,omitempty"`
	ServiceAccountActivity []JSONMemberActivity `json:"service_account_activity,omitempty"`
}

type JSONHero struct {
	Login      string  `json:"login"`
	Reviews    int     `json:"reviews"`
	Percentage float64 `json:"percentage"`
}

type JSONMemberActivity struct {
	Login   string `json:"login"`
	PRs     int    `json:"prs_authored"`
	Reviews int    `json:"reviews_given"`
}

type stringListFlag []string

func (s *stringListFlag) String() string { return strings.Join(*s, ",") }
func (s *stringListFlag) Set(v string) error {
	for _, part := range strings.Split(v, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			*s = append(*s, part)
		}
	}
	return nil
}
