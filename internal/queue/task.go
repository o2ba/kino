package queue

import (
	"encoding/json"
	"fmt"

	"cloud.google.com/go/cloudtasks/apiv2/cloudtaskspb"

	"github.com/o2ba/kino/internal/webhook"
)

const (
	cloudPlatformScope = "https://www.googleapis.com/auth/cloud-platform"
	ReviewRequestEnv   = "KINO_REVIEW_REQUEST"
)

type runJobRequest struct {
	Overrides overrides `json:"overrides"`
}

type overrides struct {
	ContainerOverrides []containerOverride `json:"containerOverrides"`
}

type containerOverride struct {
	Args []string `json:"args"`
	Env  []envVar `json:"env"`
}

type envVar struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// NewTask builds a task that starts one execution of job through the Cloud Run Admin API.
// It is named after the delivery, so a delivery GitHub sends twice is queued once.
func NewTask(queue, job, invokerEmail string, r webhook.ReviewRequest) (*cloudtaskspb.Task, error) {
	request, err := json.Marshal(r)
	if err != nil {
		return nil, fmt.Errorf("encode review request: %w", err)
	}
	body, err := json.Marshal(runJobRequest{Overrides: overrides{ContainerOverrides: []containerOverride{{
		Args: []string{"review"},
		Env:  []envVar{{Name: ReviewRequestEnv, Value: string(request)}},
	}}}})
	if err != nil {
		return nil, fmt.Errorf("encode run request: %w", err)
	}
	return &cloudtaskspb.Task{
		Name: queue + "/tasks/" + r.DeliveryID,
		MessageType: &cloudtaskspb.Task_HttpRequest{HttpRequest: &cloudtaskspb.HttpRequest{
			Url:        "https://run.googleapis.com/v2/" + job + ":run",
			HttpMethod: cloudtaskspb.HttpMethod_POST,
			Headers:    map[string]string{"Content-Type": "application/json"},
			Body:       body,
			AuthorizationHeader: &cloudtaskspb.HttpRequest_OauthToken{OauthToken: &cloudtaskspb.OAuthToken{
				ServiceAccountEmail: invokerEmail,
				Scope:               cloudPlatformScope,
			}},
		}},
	}, nil
}
