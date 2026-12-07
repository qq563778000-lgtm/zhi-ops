package app

import (
	"github.com/qq563778000-lgtm/zhi-ops/agent/utils/docker"
)

func Init() {
	go func() {
		_ = docker.CreateDefaultDockerNetwork()
	}()
}
