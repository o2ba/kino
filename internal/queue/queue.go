package queue

import (
	"context"
	"fmt"

	cloudtasks "cloud.google.com/go/cloudtasks/apiv2"
	"cloud.google.com/go/cloudtasks/apiv2/cloudtaskspb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/o2ba/kino/internal/webhook"
)

type Queue struct {
	client       *cloudtasks.Client
	name         string
	job          string
	invokerEmail string
}

func New(ctx context.Context, name, job, invokerEmail string) (*Queue, error) {
	client, err := cloudtasks.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("create Cloud Tasks client: %w", err)
	}
	return &Queue{client: client, name: name, job: job, invokerEmail: invokerEmail}, nil
}

func (q *Queue) Enqueue(ctx context.Context, r webhook.ReviewRequest) error {
	task, err := NewTask(q.name, q.job, q.invokerEmail, r)
	if err != nil {
		return err
	}
	_, err = q.client.CreateTask(ctx, &cloudtaskspb.CreateTaskRequest{Parent: q.name, Task: task})
	if status.Code(err) == codes.AlreadyExists {
		return nil
	}
	return err
}

func (q *Queue) Close() error {
	return q.client.Close()
}
