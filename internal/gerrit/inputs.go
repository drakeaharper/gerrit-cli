package gerrit

type CommentRange struct {
	StartLine      int `json:"start_line"`
	StartCharacter int `json:"start_character"`
	EndLine        int `json:"end_line"`
	EndCharacter   int `json:"end_character"`
}

type CommentInput struct {
	ID         string        `json:"id,omitempty"`
	Path       string        `json:"path,omitempty"`
	Side       string        `json:"side,omitempty"`
	Line       int           `json:"line,omitempty"`
	Range      *CommentRange `json:"range,omitempty"`
	InReplyTo  string        `json:"in_reply_to,omitempty"`
	Message    string        `json:"message,omitempty"`
	Unresolved *bool         `json:"unresolved,omitempty"`
}

type ReviewerInput struct {
	Reviewer string `json:"reviewer"`
	State    string `json:"state,omitempty"`
	Notify   string `json:"notify,omitempty"`
}

type AttentionSetInput struct {
	User   string `json:"user,omitempty"`
	Reason string `json:"reason"`
	Notify string `json:"notify,omitempty"`
}

type ReviewInput struct {
	Message                          string                    `json:"message,omitempty"`
	Tag                              string                    `json:"tag,omitempty"`
	Labels                           map[string]int            `json:"labels,omitempty"`
	Comments                         map[string][]CommentInput `json:"comments,omitempty"`
	Drafts                           string                    `json:"drafts,omitempty"`
	Notify                           string                    `json:"notify,omitempty"`
	OmitDuplicateComments            bool                      `json:"omit_duplicate_comments,omitempty"`
	Reviewers                        []ReviewerInput           `json:"reviewers,omitempty"`
	Ready                            bool                      `json:"ready,omitempty"`
	WorkInProgress                   bool                      `json:"work_in_progress,omitempty"`
	AddToAttentionSet                []AttentionSetInput       `json:"add_to_attention_set,omitempty"`
	RemoveFromAttentionSet           []AttentionSetInput       `json:"remove_from_attention_set,omitempty"`
	IgnoreAutomaticAttentionSetRules bool                      `json:"ignore_automatic_attention_set_rules,omitempty"`
}
