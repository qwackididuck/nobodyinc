package server

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/qwackididuck/nobodyinc/internal/hook"
	"github.com/qwackididuck/nobodyinc/internal/messaging"
	"github.com/qwackididuck/nobodyinc/internal/org"
)

// askUserQuestionTool is Claude Code's built-in tool that asks the person at
// the terminal a multiple-choice question. In the Nobody level nobody is
// there to answer it (docs/automation.md): the question would stay open in
// the agent's terminal, which is the opposite of what the mode is for.
const askUserQuestionTool = "AskUserQuestion"

// askUserInput is the part of AskUserQuestion's input we read.
type askUserInput struct {
	Questions []struct {
		Header      string `json:"header"`
		Question    string `json:"question"`
		MultiSelect bool   `json:"multiSelect"` //nolint:tagliatelle // Claude Code's own field name
		Options     []struct {
			Label       string `json:"label"`
			Description string `json:"description"`
		} `json:"options"`
	} `json:"questions"`
}

// redirectAskUser handles an AskUserQuestion permission request in the Nobody
// level: it refuses the tool and files the same question to the human as a
// query, which the director decides like any other (nobodyOffice.route). The
// refusal tells the agent what happens next. It returns false when the
// request is not one this applies to.
func (s *server) redirectAskUser(ctx context.Context, address string, ev hook.Event) (*hook.Response, bool) {
	if ev.ToolName != askUserQuestionTool || s.Automation == nil || !s.Automation.DirectorDecides() {
		return nil, false
	}

	var in askUserInput
	if err := json.Unmarshal(ev.ToolInput, &in); err != nil || len(in.Questions) == 0 {
		return hook.PermissionResponse(false, askUserRefusal, nil), true
	}

	subject, body := describeQuestions(in)

	q, err := s.Messages.Send(ctx, messaging.Draft{
		From: address, To: org.HumanAddress, Act: messaging.ActQuery, Priority: messaging.Normal,
		Subject: subject, Body: body,
	})
	if err != nil {
		s.Logger.Warn("file an AskUserQuestion as a query", "agent", address, "err", err)

		return hook.PermissionResponse(false, askUserRefusal, nil), true
	}

	s.Logger.Info("AskUserQuestion handed to the director", "agent", address, "message", q.ID)

	if god := s.Org.Current().God; god != nil && god.Name == address {
		return hook.PermissionResponse(false, fmt.Sprintf(
			"Nobody mode is on: the human is away and you decide in their place. Do not ask them. "+
				"Pick the option you judge best (the most reversible one when unsure), call decision_log with "+
				"message_id %q, your decision, rationale and impact, then carry on with it.", q.ID), nil), true
	}

	return hook.PermissionResponse(false, fmt.Sprintf(
		"Nobody mode is on: the human is away, so AskUserQuestion is not available. Your question was sent "+
			"to the director as message %s, who will decide in the human's place and answer you. Carry on with "+
			"what does not depend on it, or end your turn: the answer will reach you.", q.ID), nil), true
}

// askUserRefusal is the refusal when the question could not be handed over.
const askUserRefusal = "Nobody mode is on: the human is away, so AskUserQuestion is not available. " +
	"Send your question with send_message (act query) to the human: the director decides in their place."

// describeQuestions renders the questions and their options as the subject
// and the body of a message.
func describeQuestions(in askUserInput) (string, string) {
	var b strings.Builder

	for i, q := range in.Questions {
		if i > 0 {
			b.WriteString("\n")
		}

		fmt.Fprintf(&b, "%s\n", q.Question)

		if q.MultiSelect {
			b.WriteString("(several options may be chosen)\n")
		}

		for _, o := range q.Options {
			fmt.Fprintf(&b, "- %s", o.Label)

			if o.Description != "" {
				fmt.Fprintf(&b, ": %s", o.Description)
			}

			b.WriteString("\n")
		}
	}

	subject := in.Questions[0].Question
	if len(in.Questions) > 1 {
		subject = fmt.Sprintf("%s (+%d more)", subject, len(in.Questions)-1)
	}

	return subject, b.String()
}
