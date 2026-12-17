package cmd

import (
	"fmt"
	"net/url"
	"sort"

	"github.com/drakeaharper/gerrit-cli/internal/config"
	"github.com/drakeaharper/gerrit-cli/internal/gerrit"
)

// JSON views: field names here are a public contract, listed in docs/json.md.

type accountView struct {
	AccountID int    `json:"account_id,omitempty"`
	Name      string `json:"name,omitempty"`
	Username  string `json:"username,omitempty"`
	Email     string `json:"email,omitempty"`
}

func toAccountView(a gerrit.Account) accountView {
	return accountView{AccountID: a.AccountID, Name: a.Name, Username: a.Username, Email: a.Email}
}

type labelView struct {
	Value int  `json:"value"`
	Min   int  `json:"min"`
	Max   int  `json:"max"`
	Voted bool `json:"voted"`
}

type changeView struct {
	Number          int                  `json:"number"`
	ID              string               `json:"id,omitempty"`
	ChangeID        string               `json:"change_id,omitempty"`
	Project         string               `json:"project"`
	Branch          string               `json:"branch"`
	Topic           string               `json:"topic,omitempty"`
	Subject         string               `json:"subject"`
	Status          string               `json:"status"`
	Owner           accountView          `json:"owner"`
	Created         string               `json:"created,omitempty"`
	Updated         string               `json:"updated,omitempty"`
	URL             string               `json:"url"`
	PatchSet        int                  `json:"patch_set,omitempty"`
	CurrentRevision string               `json:"current_revision,omitempty"`
	Mergeable       *bool                `json:"mergeable,omitempty"`
	Labels          map[string]labelView `json:"labels,omitempty"`
	Reviewable      *bool                `json:"reviewable,omitempty"`
	BlockedBy       []string             `json:"blocked_by,omitempty"`
}

func changeURL(cfg *config.Config, c gerrit.Change) string {
	return fmt.Sprintf("%s/c/%s/+/%d", cfg.BaseURL(), url.PathEscape(c.Project), c.ChangeNumber())
}

func labelSummary(c gerrit.Change) map[string]labelView {
	if len(c.Labels) == 0 {
		return nil
	}
	out := map[string]labelView{}
	for name := range c.Labels {
		lv := labelView{}
		if data, ok := c.Labels[name].(map[string]any); ok {
			if all, ok := data["all"].([]any); ok {
				for _, v := range all {
					vote, ok := v.(map[string]any)
					if !ok {
						continue
					}
					score, ok := vote["value"].(float64)
					if !ok {
						continue
					}
					lv.Min = min(lv.Min, int(score))
					lv.Max = max(lv.Max, int(score))
					lv.Voted = lv.Voted || score != 0
				}
			}
			if !lv.Voted {
				if _, ok := data["rejected"]; ok {
					lv = labelView{Min: -1, Max: -1, Voted: true}
				} else if _, ok := data["approved"]; ok {
					lv = labelView{Min: 1, Max: 1, Voted: true}
				}
			}
		}
		lv.Value = lv.Max
		if lv.Min < 0 {
			lv.Value = lv.Min
		}
		out[name] = lv
	}
	return out
}

func toChangeView(cfg *config.Config, c gerrit.Change, rules *reviewRules) changeView {
	v := changeView{
		Number:          c.ChangeNumber(),
		ID:              c.ID,
		ChangeID:        c.ChangeID,
		Project:         c.Project,
		Branch:          c.Branch,
		Topic:           c.Topic,
		Subject:         c.Subject,
		Status:          c.Status,
		Owner:           toAccountView(c.Owner),
		Created:         c.Created,
		Updated:         c.UpdatedTime(),
		URL:             changeURL(cfg, c),
		PatchSet:        c.CurrentPatchSetNumber(),
		CurrentRevision: c.CurrentRevision,
		Mergeable:       c.Mergeable,
		Labels:          labelSummary(c),
	}
	if rules != nil {
		reasons := blockReasons(c, *rules)
		ok := len(reasons) == 0
		v.Reviewable, v.BlockedBy = &ok, reasons
	}
	return v
}

func printChanges(cfg *config.Config, changes []gerrit.Change, rules *reviewRules) error {
	views := make([]changeView, 0, len(changes))
	for _, c := range changes {
		views = append(views, toChangeView(cfg, c, rules))
	}
	return printJSON(views)
}

// blockReasons lists why a change is not reviewable; empty means reviewable.
func blockReasons(change gerrit.Change, rules reviewRules) []string {
	var reasons []string
	if rules.blockMergeConflict {
		if known, mergeable := change.MergeableState(); known && !mergeable {
			reasons = append(reasons, "merge_conflict")
		}
	}
	labels := make([]string, 0, len(rules.blockingLabels))
	for label := range rules.blockingLabels {
		labels = append(labels, label)
	}
	sort.Strings(labels)
	for _, label := range labels {
		if hasVote, min := getLabelMinScore(change, label); hasVote && min <= rules.blockingLabels[label] {
			reasons = append(reasons, fmt.Sprintf("%s=%d", label, min))
		}
	}
	return reasons
}

type commentView struct {
	ID         string      `json:"id"`
	PatchSet   int         `json:"patch_set,omitempty"`
	Line       int         `json:"line,omitempty"`
	Author     accountView `json:"author"`
	Message    string      `json:"message"`
	Updated    string      `json:"updated,omitempty"`
	Unresolved bool        `json:"unresolved"`
	InReplyTo  string      `json:"in_reply_to,omitempty"`
}

type threadView struct {
	Index    int           `json:"index"`
	File     string        `json:"file"`
	Line     int           `json:"line,omitempty"`
	PatchSet int           `json:"patch_set,omitempty"`
	Resolved bool          `json:"resolved"`
	Comments []commentView `json:"comments"`
}

func toThreadViews(threads [][]Comment) []threadView {
	out := make([]threadView, 0, len(threads))
	for _, thread := range threads {
		if len(thread) == 0 {
			continue
		}
		root := thread[0]
		tv := threadView{Index: root.ThreadIndex, File: root.File, Line: root.Line, PatchSet: root.PatchSet, Resolved: !root.Unresolved}
		for _, c := range thread {
			tv.Comments = append(tv.Comments, commentView{
				ID: c.ID, PatchSet: c.PatchSet, Line: c.Line,
				Author:  accountView{AccountID: c.AuthorID, Name: c.Author, Email: c.AuthorEmail},
				Message: c.Message, Updated: c.Updated, Unresolved: c.RawUnresolved, InReplyTo: c.InReplyTo,
			})
		}
		out = append(out, tv)
	}
	return out
}
