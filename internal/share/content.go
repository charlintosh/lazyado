package share

import (
	"strconv"
	"strings"

	"github.com/charlintosh/lazyado/internal/components"
	"github.com/charlintosh/lazyado/internal/models"
)

const (
	quoteDateFormat = "Jan 2, 2006"
	ContentGroup    = "Content"
	CommentGroup    = "Comment"
)

func Comment(item models.WorkItem, c models.Comment) Target {
	text := strings.TrimSpace(components.CommentMarkdown(c))
	author := c.CreatedBy
	if author == "" {
		author = "Unknown"
	}
	id := strconv.Itoa(item.ID)
	subject := strings.Join(nonEmpty("Comment by "+author, commentDate(c), "on "+workItemKind(item)+" "+id), " · ")
	return newTarget("comment by "+author, subject).
		section(CommentGroup).
		add(Body, "Comment text", text).
		add(Quote, "Quote", quote(author, c, text)).
		section(workItemKind(item)+" "+id).
		add(Link, "Work item link", item.WebURL).
		add(ID, "Work item ID", id).
		add(Mention, "Mention", "#"+id).
		add(Markdown, "Markdown link", markdownLink(id+" "+item.Title, item.WebURL)).
		build()
}

func workItemKind(item models.WorkItem) string {
	if item.Type == "" {
		return "Work item"
	}
	return string(item.Type)
}

func richText(html, plain string) string {
	if html == "" {
		return strings.TrimSpace(plain)
	}
	return strings.TrimSpace(components.HTMLToMarkdown(html))
}

func commentDate(c models.Comment) string {
	if c.CreatedDate.IsZero() {
		return ""
	}
	return c.CreatedDate.Format(quoteDateFormat)
}

func nonEmpty(parts ...string) []string {
	out := parts[:0]
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func quote(author string, c models.Comment, text string) string {
	if text == "" {
		return ""
	}
	header := strings.Join(nonEmpty("**"+author+"**", commentDate(c)), " · ")
	lines := append([]string{header, ""}, strings.Split(text, "\n")...)
	for i, l := range lines {
		lines[i] = strings.TrimRight("> "+l, " ")
	}
	return strings.Join(lines, "\n")
}
