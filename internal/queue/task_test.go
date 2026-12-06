package queue

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/o2ba/kino/internal/webhook"
)

func TestNewTask(t *testing.T) {
	const (
		queueName = "projects/p/locations/us-east4/queues/kino-reviews"
		job       = "projects/p/locations/us-east4/jobs/kino-review"
		invoker   = "kino-invoker@p.iam.gserviceaccount.com"
	)
	r := webhook.ReviewRequest{DeliveryID: "d-1", InstallationID: 7, Repository: "o/r", PullRequest: 3, HeadSHA: "abc", Team: "kino", RequestedBy: "octocat"}

	task, err := NewTask(queueName, job, invoker, r)
	if err != nil {
		t.Fatal(err)
	}

	if task.GetName() != queueName+"/tasks/d-1" {
		t.Errorf("name = %q", task.GetName())
	}
	http := task.GetHttpRequest()
	if http.GetUrl() != "https://run.googleapis.com/v2/"+job+":run" {
		t.Errorf("url = %q", http.GetUrl())
	}
	if got := http.GetOauthToken().GetServiceAccountEmail(); got != invoker {
		t.Errorf("service account = %q", got)
	}

	var body runJobRequest
	if err := json.Unmarshal(http.GetBody(), &body); err != nil {
		t.Fatal(err)
	}
	override := body.Overrides.ContainerOverrides[0]
	if len(override.Args) != 1 || override.Args[0] != "review" || override.Env[0].Name != ReviewRequestEnv {
		t.Fatalf("override = %+v", override)
	}
	var got webhook.ReviewRequest
	if err := json.Unmarshal([]byte(override.Env[0].Value), &got); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, r) {
		t.Errorf("review request = %+v, want %+v", got, r)
	}
}
