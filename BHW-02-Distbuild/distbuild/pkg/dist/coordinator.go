//go:build !solution

package dist

import (
	"net/http"
	"time"

	"gitlab.com/slon/shad-go/BHW-02-Distbuild/distbuild/pkg/filecache"
	"gitlab.com/slon/shad-go/BHW-02-Distbuild/distbuild/pkg/scheduler"
	"go.uber.org/zap"
)

type Coordinator struct{}

var defaultConfig = scheduler.Config{
	CacheTimeout: time.Millisecond * 10,
	DepsTimeout:  time.Millisecond * 100,
}

func NewCoordinator(
	log *zap.Logger,
	fileCache *filecache.Cache,
) *Coordinator {
	panic("implement me")
}

func (c *Coordinator) Stop() {}

func (c *Coordinator) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	panic("implement me")
}
