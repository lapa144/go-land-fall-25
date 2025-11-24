//go:build !solution

package filecache

import (
	"context"

	"gitlab.com/slon/shad-go/BHW-02-Distbuild/distbuild/pkg/build"
	"go.uber.org/zap"
)

type Client struct{}

func NewClient(l *zap.Logger, endpoint string) *Client {
	panic("implement me")
}

func (c *Client) Upload(ctx context.Context, id build.ID, localPath string) error {
	panic("implement me")
}

func (c *Client) Download(ctx context.Context, localCache *Cache, id build.ID) error {
	panic("implement me")
}
