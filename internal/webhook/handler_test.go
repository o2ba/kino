package webhook

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

var testSecret = []byte("test-secret")

const testTeam = "kino"

func serve(t *testing.T, dispatch Dispatch, event string, body []byte, signature string) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/webhook", NewHandler(testSecret, testTeam, dispatch).Receive)

	req := httptest.NewRequest(http.MethodPost, "/webhook", bytes.NewReader(body))
	req.Header.Set("X-GitHub-Event", event)
	req.Header.Set("X-GitHub-Delivery", "delivery-1")
	req.Header.Set("X-Hub-Signature-256", signature)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestReceiveDispatchesTeamReviewRequest(t *testing.T) {
	body := readFixture(t, "review_requested_team.json")
	var got []ReviewRequest
	dispatch := func(_ context.Context, r ReviewRequest) error {
		got = append(got, r)
		return nil
	}

	w := serve(t, dispatch, "pull_request", body, sign(testSecret, body))

	if w.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusAccepted)
	}
	if len(got) != 1 || got[0].Team != "kino" || got[0].DeliveryID != "delivery-1" {
		t.Errorf("dispatched %+v", got)
	}
}

func TestReceiveResponses(t *testing.T) {
	team := readFixture(t, "review_requested_team.json")
	user := readFixture(t, "review_requested_user.json")
	ping := []byte(`{"zen":"Keep it logically awesome."}`)
	otherTeam := bytes.Replace(team, []byte(`"kino"`), []byte(`"design"`), 1)
	garbled := []byte(`{"action":"review_requested"`)
	plainComment := []byte(`{"action":"created","issue":{"number":1,"pull_request":{}},"comment":{"id":1,"body":"nice","author_association":"OWNER"}}`)

	tests := []struct {
		name      string
		event     string
		body      []byte
		signature string
		dispatch  error
		want      int
	}{
		{"bad signature", "pull_request", team, sign([]byte("wrong"), team), nil, http.StatusUnauthorized},
		{"no signature", "pull_request", team, "", nil, http.StatusUnauthorized},
		{"other event", "ping", ping, sign(testSecret, ping), nil, http.StatusNoContent},
		{"comment without command", "issue_comment", plainComment, sign(testSecret, plainComment), nil, http.StatusNoContent},
		{"person requested", "pull_request", user, sign(testSecret, user), nil, http.StatusNoContent},
		{"other team", "pull_request", otherTeam, sign(testSecret, otherTeam), nil, http.StatusNoContent},
		{"unreadable payload", "pull_request", garbled, sign(testSecret, garbled), nil, http.StatusBadRequest},
		{"dispatch fails", "pull_request", team, sign(testSecret, team), errors.New("queue down"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0
			dispatch := func(context.Context, ReviewRequest) error {
				calls++
				return tt.dispatch
			}
			w := serve(t, dispatch, tt.event, tt.body, tt.signature)
			if w.Code != tt.want {
				t.Errorf("status = %d, want %d", w.Code, tt.want)
			}
			if tt.want != http.StatusInternalServerError && calls != 0 {
				t.Errorf("dispatch called %d times", calls)
			}
		})
	}
}

func TestReceiveDispatchesCommand(t *testing.T) {
	body := []byte(`{"action":"created","issue":{"number":9,"pull_request":{"url":"u"}},"comment":{"id":55,"body":"/kino a11y","author_association":"MEMBER","user":{"login":"octocat"}},"repository":{"full_name":"o/r"},"installation":{"id":7}}`)
	var got []ReviewRequest
	dispatch := func(_ context.Context, r ReviewRequest) error {
		got = append(got, r)
		return nil
	}

	w := serve(t, dispatch, "issue_comment", body, sign(testSecret, body))

	if w.Code != http.StatusAccepted {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusAccepted)
	}
	if len(got) != 1 || got[0].CommentID != 55 || len(got[0].Subagents) != 1 || got[0].Subagents[0] != "a11y" {
		t.Errorf("dispatched %+v", got)
	}
}
