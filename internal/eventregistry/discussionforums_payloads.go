package eventregistry

import "time"

type ForumPostCreatedEvent struct {
	Type      string    `json:"type"` // post|comment|reaction
	ForumID   string    `json:"forum_id,omitempty"`
	ThreadID  string    `json:"thread_id,omitempty"`
	PostID    string    `json:"post_id,omitempty"`
	ActorID   string    `json:"actor_id"`
	Kind      string    `json:"kind,omitempty"` // for reactions
	Timestamp time.Time `json:"timestamp"`
}
type ForumPostReactedEvent struct {
	Type      string    `json:"type"` // post|comment|reaction
	ForumID   string    `json:"forum_id,omitempty"`
	ThreadID  string    `json:"thread_id,omitempty"`
	PostID    string    `json:"post_id,omitempty"`
	ActorID   string    `json:"actor_id"`
	Kind      string    `json:"kind,omitempty"` // for reactions
	Timestamp time.Time `json:"timestamp"`
}
type ForumPostCommented struct {
	Type      string    `json:"type"` // post|comment|reaction
	ForumID   string    `json:"forum_id,omitempty"`
	ThreadID  string    `json:"thread_id,omitempty"`
	PostID    string    `json:"post_id,omitempty"`
	ActorID   string    `json:"actor_id"`
	Kind      string    `json:"kind,omitempty"` // for reactions
	Timestamp time.Time `json:"timestamp"`
}
