// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package history

import (
	"database/sql"
	"time"
)

// Status is whether a removal email went out.
type Status string

const (
	StatusSent    Status = "sent"
	StatusFailed  Status = "failed"
	StatusPending Status = "pending"
	// StatusUnconfirmed: the whole letter went out but the server's answer
	// never arrived. It counts as sent for waits and the daily cap, but not as
	// proof of sending.
	StatusUnconfirmed Status = "unconfirmed"
)

// MayHaveGone reports whether the letter can be at the recipient, so it must
// not be sent again unasked.
func (s Status) MayHaveGone() bool { return s == StatusSent || s == StatusUnconfirmed }

// DefaultProfileID mirrors config.DefaultProfileID (importing config would
// make a cycle). Rows from before profiles existed belong to it.
const DefaultProfileID = "default"

// PipelineStatus is a request's stage between "email sent" and an outcome.
type PipelineStatus string

const (
	PipelineEmailSent PipelineStatus = "email_sent"
	// PipelineUnconfirmed is never stored: LatestRequests reports it for an
	// unconfirmed send still at the first stage, so it isn't counted as sent.
	PipelineUnconfirmed          PipelineStatus = "unconfirmed"
	PipelineAwaitingResponse     PipelineStatus = "awaiting_response"
	PipelineFormRequired         PipelineStatus = "form_required"
	PipelineFormFilled           PipelineStatus = "form_filled"
	PipelineAwaitingCaptcha      PipelineStatus = "awaiting_captcha"
	PipelineCaptchaSolved        PipelineStatus = "captcha_solved"
	PipelineAwaitingConfirmation PipelineStatus = "awaiting_confirmation"
	PipelineConfirmed            PipelineStatus = "confirmed"
	PipelineNoData               PipelineStatus = "no_data_held"
	PipelineFailed               PipelineStatus = "failed"
	PipelineRejected             PipelineStatus = "rejected"
)

// TaskType is the kind of work a pending task asks of a person.
type TaskType string

const (
	TaskCaptcha    TaskType = "captcha"
	TaskManualForm TaskType = "manual_form"
	TaskReview     TaskType = "review"
	TaskConfirm    TaskType = "confirm"
)

// Record is one removal request sent (or tried) to a broker.
type Record struct {
	ID             int64
	ProfileID      string
	BrokerID       string
	BrokerName     string
	Email          string
	Template       string
	Status         Status
	MessageID      string
	Error          string
	SentAt         time.Time
	CreatedAt      time.Time
	PipelineStatus PipelineStatus // where the request stands now
	PipelineActor  string         // "human", "mcp:<client>", or empty when automatic
	SentMethod     string         // "smtp" when Delistd sent it, "manual" when the user did
	Minimal        bool           // the letter carried only name, email and country (options.minimal_details at send time)
}

// Stage is PipelineStatus for counting and listing: a request that never went
// out is failed, although it is stored with the stage a sent one starts at.
func (r Record) Stage() PipelineStatus {
	if r.Status == StatusFailed && r.PipelineStatus == PipelineEmailSent {
		return PipelineFailed
	}
	return r.PipelineStatus
}

type BrokerResponse struct {
	ID           int64
	ProfileID    string
	BrokerID     string
	BrokerName   string
	ResponseType string // form_required, confirmation_required, success, no_data_held, rejected, pending, bounced or unknown
	EmailFrom    string
	EmailSubject string
	MessageID    string // the reply's own Message-ID header
	EmailBody    string // kept so a reply can be classified again
	FormURL      string // the opt-out form the reply points at, if any
	ConfirmURL   string // the confirmation link in the reply, if any
	Confidence   float64
	NeedsReview  bool
	Unverified   bool   // arrived with no passing DMARC/DKIM and outside our thread; stays under review
	HeldReason   string // Held*: why an Unverified reply's sender was not vouched for; empty when unknown
	Reviewed     bool   // a person marked it reviewed: its status was applied, and a rescan leaves it alone
	AsksAdID     bool   // the broker's own text asks for a mobile advertising ID
	IDLetterSent bool   // the letter declining a document went out; set by GetActionItems
	AsksIDDoc    bool   // the broker's own text asks for an identity document
	ReceivedAt   time.Time
	ProcessedAt  time.Time
	CreatedAt    time.Time
}

// PendingTask is something a person has to do: solve a CAPTCHA, fill a form,
// look at a reply.
type PendingTask struct {
	ID             int64
	ProfileID      string
	BrokerID       string
	BrokerName     string
	TaskType       TaskType
	FormURL        string
	ScreenshotPath string
	BrowserState   string // JSON profile data for the helper page
	Notes          string
	Status         string // pending, completed or skipped
	CreatedAt      time.Time
	OpenedAt       sql.NullTime // when the helper page was first opened
	CompletedAt    sql.NullTime
	// Actor is "human", or "mcp:<client>" for work an agent recorded.
	Actor string
	// ReviewReason is set when an automated step needs a person to decide.
	ReviewReason string
}

// BrokerStatus summarises one broker's requests for a profile.
type BrokerStatus struct {
	BrokerID  string
	LastSent  time.Time
	Status    Status         // of the latest request
	Pipeline  PipelineStatus // reply stage of the latest request; empty on rows from before the pipeline existed
	TotalSent int            // number of requests, not only successful ones
	// FollowedUp is set when the latest request was a follow-up letter.
	FollowedUp bool `json:",omitempty"`
	// LastCheck is the person's newest listing check (CheckListed, ...), ""
	// when there is none.
	LastCheck   string    `json:",omitempty"`
	LastCheckAt time.Time `json:"-"`
}

// FormWithStatus is an opt-out form found in a reply and how far it has got.
type FormWithStatus struct {
	ResponseID     int64
	BrokerID       string
	BrokerName     string
	FormURL        string
	EmailSubject   string
	DetectedAt     time.Time
	Status         string // pending, filled, captcha, failed, skipped or resolved
	TaskID         int64  // the task working on it, if any
	PipelineStatus PipelineStatus
}
