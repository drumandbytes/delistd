// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package email

import (
	"context"
	"fmt"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/config"
	"github.com/drumandbytes/delistd/internal/history"
	"github.com/drumandbytes/delistd/internal/template"
)

// SendRemoval renders the removal request for b, sends it from `from`, and
// returns the history record for the attempt (sent, failed or unconfirmed) for
// the caller to store. A render failure returns an error and no record:
// nothing was attempted.
func SendRemoval(ctx context.Context, s *SMTPSender, eng *template.Engine, letter Letter, np config.NamedProfile, from string, b broker.Broker) (*history.Record, error) {
	minimal := eng.Minimal()
	rendered, err := letter.Render(eng, np.Profile, b)
	if err != nil {
		return nil, fmt.Errorf("failed to render template: %w", err)
	}
	result := s.Send(ctx, Message{To: b.Email, From: from, Subject: rendered.Subject, Body: rendered.Body})

	record := &history.Record{
		ProfileID:  np.ID,
		BrokerID:   b.ID,
		BrokerName: b.Name,
		Email:      b.Email,
		Template:   rendered.Template,
		SentAt:     time.Now(),
		Status:     history.StatusSent,
		MessageID:  result.MessageID,
		Minimal:    minimal,
	}
	if !result.Success {
		record.Status = history.StatusFailed
		if result.Uncertain {
			record.Status = history.StatusUnconfirmed
		}
		record.Error = "unknown error"
		if result.Error != nil {
			record.Error = result.Error.Error()
		}
	}
	return record, nil
}
