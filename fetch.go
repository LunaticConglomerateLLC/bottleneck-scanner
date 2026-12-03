package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// FetchOptions controls PR fetching behavior.
type FetchOptions struct {
	Owner      string
	Name       string
	Limit      int
	State      string
	Timeout    time.Duration
	Delay      time.Duration
	Since      *time.Time
	Until      *time.Time
	MaxRetries int
}

// PRFetcher allows tests and future callers to inject fetch behavior.
type PRFetcher interface {
	FetchPRs(opts FetchOptions) ([]PullRequest, error)
}

type ghFetcher struct{}

func (ghFetcher) FetchPRs(opts FetchOptions) ([]PullRequest, error) {
	return fetchPRsWithOptions(opts)
}

func fetchPRs(owner, name string, limit int, state string, timeout time.Duration, delay time.Duration) ([]PullRequest, error) {
	return fetchPRsWithOptions(FetchOptions{Owner: owner, Name: name, Limit: limit, State: state, Timeout: timeout, Delay: delay})
}

func fetchPRsWithOptions(opts FetchOptions) ([]PullRequest, error) {
	if opts.Limit <= 0 {
		opts.Limit = 100
	}
	if opts.MaxRetries < 0 {
		opts.MaxRetries = 0
	}

	var allPRs []PullRequest
	var cursor string

	queryTmpl := `
query {
  repository(owner: "%s", name: "%s") {
    pullRequests(%s) {
      nodes {
        number
        createdAt
        updatedAt
        mergedAt
        title
        additions
        deletions
        author { login }
        reviews(first: 10) {
          totalCount
          nodes {
            createdAt
            author { login }
          }
        }
        reviewRequests(first: 10) {
          totalCount
          nodes {
            requestedReviewer {
              ... on User { login }
            }
          }
        }
        files(first: 5) {
          totalCount
          nodes { path }
        }
      }
      pageInfo {
        hasNextPage
        endCursor
      }
    }
  }
}`

	for len(allPRs) < opts.Limit {
		if len(allPRs) > 0 && opts.Delay > 0 {
			time.Sleep(opts.Delay)
		}

		remaining := opts.Limit - len(allPRs)
		toFetch := 100
		if remaining < 100 {
			toFetch = remaining
		}

		orderBy := "CREATED_AT"
		if opts.State == "OPEN" {
			orderBy = "UPDATED_AT"
		}

		args := fmt.Sprintf("first: %d, states: %s, orderBy: {field: %s, direction: DESC}", toFetch, opts.State, orderBy)
		if cursor != "" {
			args += fmt.Sprintf(`, after: "%s"`, cursor)
		}

		query := fmt.Sprintf(queryTmpl, opts.Owner, opts.Name, args)
		output, err := runGHGraphQL(query, opts.Timeout, opts.MaxRetries)
		if err != nil {
			return nil, err
		}

		var resp GraphQLResponse
		if err := json.Unmarshal(output, &resp); err != nil {
			return nil, err
		}

		nodes := resp.Data.Repository.PullRequests.Nodes
		if len(nodes) == 0 {
			break
		}

		for _, node := range nodes {
			pr := PullRequest{
				Number:    node.Number,
				CreatedAt: node.CreatedAt,
				UpdatedAt: node.UpdatedAt,
				MergedAt:  node.MergedAt,
				Author:    node.Author.Login,
				Title:     node.Title,
				Size:      node.Additions + node.Deletions,
			}

			if len(node.Reviews.Nodes) > 0 {
				t := node.Reviews.Nodes[0].CreatedAt
				pr.FirstReviewAt = &t

				seen := make(map[string]bool)
				for _, r := range node.Reviews.Nodes {
					if r.Author.Login != "" && r.Author.Login != pr.Author && !seen[r.Author.Login] {
						pr.Reviewers = append(pr.Reviewers, r.Author.Login)
						seen[r.Author.Login] = true
					}
				}
			}
			if node.Reviews.TotalCount > len(node.Reviews.Nodes) {
				fmt.Fprintf(os.Stderr, "Warning: PR #%d has %d reviews; only first %d fetched\n", node.Number, node.Reviews.TotalCount, len(node.Reviews.Nodes))
			}

			for _, req := range node.ReviewRequests.Nodes {
				if req.RequestedReviewer.Login != "" {
					pr.Requested = append(pr.Requested, req.RequestedReviewer.Login)
				}
			}
			if node.ReviewRequests.TotalCount > len(node.ReviewRequests.Nodes) {
				fmt.Fprintf(os.Stderr, "Warning: PR #%d has %d review requests; only first %d fetched\n", node.Number, node.ReviewRequests.TotalCount, len(node.ReviewRequests.Nodes))
			}

			for _, f := range node.Files.Nodes {
				pr.FilePaths = append(pr.FilePaths, f.Path)
			}
			if node.Files.TotalCount > len(node.Files.Nodes) {
				fmt.Fprintf(os.Stderr, "Warning: PR #%d has %d files; only first %d fetched\n", node.Number, node.Files.TotalCount, len(node.Files.Nodes))
			}

			if opts.Since != nil && pr.CreatedAt.Before(*opts.Since) {
				continue
			}
			if opts.Until != nil && pr.CreatedAt.After(*opts.Until) {
				continue
			}
			allPRs = append(allPRs, pr)
		}

		if !resp.Data.Repository.PullRequests.PageInfo.HasNextPage {
			break
		}
		cursor = resp.Data.Repository.PullRequests.PageInfo.EndCursor
	}

	return allPRs, nil
}

func runGHGraphQL(query string, timeout time.Duration, maxRetries int) ([]byte, error) {
	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		cmd := exec.CommandContext(ctx, "gh", "api", "graphql", "-f", fmt.Sprintf("query=%s", query))
		output, err := cmd.CombinedOutput()
		cancel()
		if err == nil {
			return output, nil
		}
		if ctx.Err() == context.DeadlineExceeded {
			lastErr = fmt.Errorf("request timed out after %v", timeout)
		} else {
			lastErr = fmt.Errorf("gh api graphql failed: %w: %s", err, strings.TrimSpace(string(output)))
		}
		if attempt < maxRetries {
			time.Sleep(time.Duration(attempt+1) * 200 * time.Millisecond)
		}
	}
	return nil, lastErr
}
