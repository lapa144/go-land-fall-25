//go:build !solution

package worker

import (
	"context"
	"net/http"

	"gitlab.com/slon/shad-go/BHW-02-Distbuild/distbuild/pkg/api"
	"gitlab.com/slon/shad-go/BHW-02-Distbuild/distbuild/pkg/artifact"
	"gitlab.com/slon/shad-go/BHW-02-Distbuild/distbuild/pkg/filecache"
	"go.uber.org/zap"
)

type Worker struct{}

func New(
	workerID api.WorkerID,
	coordinatorEndpoint string,
	log *zap.Logger,
	fileCache *filecache.Cache,
	artifacts *artifact.Cache,
) *Worker {
	panic("implement me")
}

func (w *Worker) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	panic("implement me")
}

func (w *Worker) Run(ctx context.Context) error {
	panic("implement me")
}
