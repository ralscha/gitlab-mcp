package gitlab

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestPendingReviewsAndIssueLinks(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/user"):
			fmt.Fprint(w, `{"id":9}`)
		case strings.HasSuffix(r.URL.Path, "/merge_requests"):
			if r.URL.Query().Get("state") != "opened" || r.URL.Query().Get("reviewer_id") != "9" {
				t.Errorf("review query: %v", r.URL.Query())
			}
			fmt.Fprint(w, `[{"project_id":2,"iid":1},{"project_id":2,"iid":2}]`)
		case strings.HasSuffix(r.URL.Path, "/1/reviewers"):
			fmt.Fprint(w, `[{"user":{"id":9},"state":"review_started"}]`)
		case strings.HasSuffix(r.URL.Path, "/2/reviewers"):
			fmt.Fprint(w, `[{"user":{"id":1},"state":"unreviewed"},{"user":{"id":9},"state":"approved"}]`)
		default:
			http.NotFound(w, r)
		}
	})
	items, _, err := client.PendingReviews(t.Context(), 1, 10)
	if err != nil || len(items) != 1 || items[0].IID != 1 {
		t.Fatalf("MRs=%v err=%v", items, err)
	}
	issue := Issue{IID: 4, Title: "Release [May]", WebURL: "https://example.test/group/issues/4"}
	issue.addMarkdownLink()
	if issue.MarkdownLink != `[#4 Release \[May\]](<https://example.test/group/issues/4>)` {
		t.Fatalf("link=%q", issue.MarkdownLink)
	}
}
