package share

import (
	"strings"
	"testing"
	"time"

	"github.com/charlintosh/lazyado/internal/models"
)

func TestWorkItemOffersItsContentAsMarkdown(t *testing.T) {
	item := models.WorkItem{
		ID: 1060, Title: "Address form drops apartment number", Type: models.WorkItemTypeBug, WebURL: web + "/_workitems/edit/1060",
		DescriptionHTML:        "<p>Shoppers <b>lose</b> the apartment number.</p>",
		ReproStepsHTML:         "<ol><li>Open checkout</li><li>Enter an address with an apartment</li></ol>",
		AcceptanceCriteriaHTML: "<ul><li>The apartment number is kept</li></ul>",
	}
	target := WorkItem(item)
	got := texts(target)
	want := map[Kind]string{
		Body:       "Shoppers **lose** the apartment number.",
		ReproSteps: "1. Open checkout\n2. Enter an address with an apartment",
		Criteria:   "- The apartment number is kept",
	}
	for kind, text := range want {
		if got[kind] != text {
			t.Errorf("kind %d: got %q, want %q", kind, got[kind], text)
		}
	}
	if o, _ := target.Default(); o.Kind != Link {
		t.Errorf("Y must still copy the link, got %+v", o)
	}
	o, _ := target.Find(ReproSteps)
	if n := target.Notice(o); n != "Steps to reproduce copied for work item 1060" {
		t.Errorf("got notice %q", n)
	}
}

func TestWorkItemContentFallsBackToPlainTextAndSkipsEmptyFields(t *testing.T) {
	target := WorkItem(models.WorkItem{ID: 1043, Title: "Guest checkout", Description: "  Email only.  "})
	got := texts(target)
	if got[Body] != "Email only." {
		t.Errorf("got description %q", got[Body])
	}
	for _, kind := range []Kind{Criteria, ReproSteps} {
		if _, ok := target.Find(kind); ok {
			t.Errorf("kind %d must be left out when the field is empty", kind)
		}
	}
}

func TestCommentOffersItsTextAQuoteAndTheWorkItem(t *testing.T) {
	item := models.WorkItem{ID: 1060, Title: "Address form drops apartment number", Type: models.WorkItemTypeBug, WebURL: web + "/_workitems/edit/1060"}
	comment := models.Comment{
		ID: 9, Format: "markdown", Text: "Seen on staging too.\n\nThe cache is stale.",
		CreatedBy: "Ben Okafor", CreatedDate: time.Date(2026, 12, 3, 9, 0, 0, 0, time.UTC),
	}
	target := Comment(item, comment)
	got := texts(target)
	if got[Body] != "Seen on staging too.\n\nThe cache is stale." {
		t.Errorf("got text %q", got[Body])
	}
	wantQuote := "> **Ben Okafor** · Dec 3, 2026\n>\n> Seen on staging too.\n>\n> The cache is stale."
	if got[Quote] != wantQuote {
		t.Errorf("got quote %q, want %q", got[Quote], wantQuote)
	}
	if got[Link] != item.WebURL || got[Mention] != "#1060" {
		t.Errorf("the work item's link and mention must stay on offer, got %v", got)
	}
	if o, _ := target.Default(); o.Kind != Link {
		t.Errorf("Y must copy the work item link, got %+v", o)
	}
	if target.Options[0].Kind != Body {
		t.Errorf("the comment text must be the first row, got %+v", target.Options[0])
	}
	if !strings.HasPrefix(target.Subject, "Comment by Ben Okafor · Dec 3, 2026 · on Bug 1060") {
		t.Errorf("got subject %q", target.Subject)
	}
	if n := target.Notice(target.Options[0]); n != "Comment text copied for comment by Ben Okafor" {
		t.Errorf("got notice %q", n)
	}
}

func TestCommentFromHTMLIsCopiedAsMarkdown(t *testing.T) {
	comment := models.Comment{Text: "<div>Ship it <i>today</i></div>", CreatedBy: "Ben Okafor"}
	if got := texts(Comment(models.WorkItem{ID: 1}, comment))[Body]; got != "Ship it *today*" {
		t.Errorf("got %q", got)
	}
}
