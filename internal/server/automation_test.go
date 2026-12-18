package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/qwackididuck/nobodyinc/internal/automation"
	"github.com/qwackididuck/nobodyinc/internal/messaging"
	"github.com/qwackididuck/nobodyinc/internal/org"
	"github.com/qwackididuck/nobodyinc/internal/runtime"
)

const permissionEvent = `{"hook_event_name":"PermissionRequest","tool_name":"Bash","tool_input":{"command":"go test ./..."}}`

func TestAutomationLevelAPI(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantLevel  string
	}{
		{"on", `{"level":"auto"}`, http.StatusOK, "auto"},
		{"nobody", `{"level":"nobody"}`, http.StatusOK, "nobody"},
		{"off", `{"level":"off"}`, http.StatusOK, "off"},
		{"unknown level", `{"level":"yolo"}`, http.StatusBadRequest, "off"},
		{"unknown field", `{"level":"auto","x":1}`, http.StatusBadRequest, "off"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			env := newTestEnv(t)

			if rec := env.do(t, http.MethodPut, "/api/automation", tt.body); rec.Code != tt.wantStatus {
				t.Fatalf("PUT status = %d (%s)", rec.Code, rec.Body)
			}

			var got automationState
			decode(t, env.do(t, http.MethodGet, "/api/automation", ""), &got)

			if string(got.Level) != tt.wantLevel {
				t.Fatalf("level = %q, want %q", got.Level, tt.wantLevel)
			}
		})
	}
}

// With the mode on, a permission request is allowed at once and never queued.
func TestAutomaticModeAllowsPermissionRequests(t *testing.T) {
	t.Parallel()

	env := newTestEnv(t)
	env.do(t, http.MethodPut, "/api/automation", `{"level":"auto"}`)

	var decision hookDecision
	decode(t, env.do(t, http.MethodPost, "/internal/agents/dev1@dev/hook", permissionEvent), &decision)

	if got := decision.Response.HookSpecificOutput.Decision.Behavior; got != "allow" {
		t.Fatalf("behavior = %q, want allow", got)
	}

	if n := len(env.approvals.Pending()); n != 0 {
		t.Fatalf("%d requests queued, want none", n)
	}
}

// Requests already waiting when the mode is switched on are allowed too.
func TestAutomaticModeAnswersWaitingRequests(t *testing.T) {
	t.Parallel()

	env := newTestEnv(t)

	answer := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		answer <- env.do(t, http.MethodPost, "/internal/agents/dev1@dev/hook", permissionEvent)
	}()

	waitForApproval(t, env)

	if rec := env.do(t, http.MethodPut, "/api/automation", `{"level":"auto"}`); rec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d (%s)", rec.Code, rec.Body)
	}

	var decision hookDecision
	decode(t, <-answer, &decision)

	if got := decision.Response.HookSpecificOutput.Decision.Behavior; got != "allow" {
		t.Fatalf("behavior = %q, want allow", got)
	}
}

// Nobody mode allows permission requests like Auto does.
func TestNobodyModeAllowsPermissionRequests(t *testing.T) {
	t.Parallel()

	env := newTestEnv(t)
	env.do(t, http.MethodPut, "/api/automation", `{"level":"nobody"}`)

	var decision hookDecision
	decode(t, env.do(t, http.MethodPost, "/internal/agents/dev1@dev/hook", permissionEvent), &decision)

	if got := decision.Response.HookSpecificOutput.Decision.Behavior; got != "allow" {
		t.Fatalf("behavior = %q, want allow", got)
	}
}

func TestDecisionsAPI(t *testing.T) {
	t.Parallel()

	env := newTestEnv(t)

	for _, id := range []string{"m1", "m2"} {
		_, err := env.store.InsertDecision(t.Context(), automation.Decision{
			AskedBy: "dev1@dev", Message: id, Question: "Q", Decision: "D", Rationale: "R",
			Impact: automation.ImpactHigh, DecidedAt: time.Now(),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	var list []automation.Decision

	decode(t, env.do(t, http.MethodGet, "/api/decisions", ""), &list)

	if len(list) != 2 || list[0].Seen {
		t.Fatalf("decisions = %+v", list)
	}

	if rec := env.do(t, http.MethodPost, "/api/decisions/seen", `{"ids":[1]}`); rec.Code != http.StatusNoContent {
		t.Fatalf("seen status = %d (%s)", rec.Code, rec.Body)
	}

	decode(t, env.do(t, http.MethodGet, "/api/decisions", ""), &list)

	if list[0].Seen || !list[1].Seen {
		t.Fatalf("only decision 1 should be seen: %+v", list)
	}

	env.do(t, http.MethodPost, "/api/decisions/seen", `{}`)
	decode(t, env.do(t, http.MethodGet, "/api/decisions", ""), &list)

	if !list[0].Seen {
		t.Fatal("an empty list of IDs acknowledges every decision")
	}
}

// An agent whose request the automatic mode allows at once never waited for
// anyone: it must not show as awaiting approval (the "!" above its desk).
func TestAutomaticModeDoesNotLeaveTheAgentAwaitingApproval(t *testing.T) {
	t.Parallel()

	env := newTestEnv(t)
	env.do(t, http.MethodPut, "/api/automation", `{"level":"auto"}`)
	env.do(t, http.MethodPost, "/internal/agents/dev1@dev/hook", permissionEvent)

	if got := env.statuses.Get("dev1@dev"); got != runtime.StatusWorking {
		t.Fatalf("status = %q, want working", got)
	}
}

const askUserEvent = `{"hook_event_name":"PermissionRequest","tool_name":"AskUserQuestion","tool_input":{"questions":[` +
	`{"question":"Which database?","header":"DB","multiSelect":false,"options":[` +
	`{"label":"SQLite","description":"embedded"},{"label":"Postgres","description":"server"}]}]}}`

// In Nobody mode AskUserQuestion is refused and the question becomes a query
// to the human, which the director decides.
func TestNobodyModeRedirectsAskUserQuestion(t *testing.T) {
	t.Parallel()

	env := newTestEnv(t)
	env.do(t, http.MethodPut, "/api/automation", `{"level":"nobody"}`)

	var decision hookDecision
	decode(t, env.do(t, http.MethodPost, "/internal/agents/dev1@dev/hook", askUserEvent), &decision)

	if got := decision.Response.HookSpecificOutput.Decision.Behavior; got != "deny" {
		t.Fatalf("behavior = %q, want deny", got)
	}

	msgs, err := env.store.PendingMessages(context.Background(), org.HumanAddress, messaging.Normal)
	if err != nil || len(msgs) != 1 {
		t.Fatalf("messages to the human = %v, %v; want the redirected question", msgs, err)
	}

	m := msgs[0]
	if m.From != "dev1@dev" || m.Act != messaging.ActQuery || m.Subject != "Which database?" ||
		!strings.Contains(m.Body, "Postgres: server") {
		t.Fatalf("redirected question = %+v", m)
	}

	if got := env.statuses.Get("dev1@dev"); got != runtime.StatusWorking {
		t.Fatalf("status = %q, want working", got)
	}
}

// Outside the Nobody level the tool goes through the usual path (allowed by
// the auto level).
func TestAutoModeLeavesAskUserQuestionAlone(t *testing.T) {
	t.Parallel()

	env := newTestEnv(t)
	env.do(t, http.MethodPut, "/api/automation", `{"level":"auto"}`)

	var decision hookDecision
	decode(t, env.do(t, http.MethodPost, "/internal/agents/dev1@dev/hook", askUserEvent), &decision)

	if got := decision.Response.HookSpecificOutput.Decision.Behavior; got != "allow" {
		t.Fatalf("behavior = %q, want allow", got)
	}
}
