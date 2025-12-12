//go:build !solution

package api

import (
	"context"

	"gitlab.com/slon/shad-go/BHW-02-Distbuild/distbuild/pkg/build"
	"go.uber.org/zap"
)

type BuildClient struct{}

func NewBuildClient(l *zap.Logger, endpoint string) *BuildClient {
	panic("implement me")
}

func (c *BuildClient) StartBuild(
	ctx context.Context,
	request *BuildRequest,
) (*BuildStarted, StatusReader, error) {
	panic("implement me")
}

func (c *BuildClient) SignalBuild(
	ctx context.Context,
	buildID build.ID,
	signal *SignalRequest,
) (*SignalResponse, error) {
	panic("implement me")
}
