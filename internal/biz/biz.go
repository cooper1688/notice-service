package biz

import (
	"github.com/google/wire"
	"notice-service/internal/biz/outer"
)

// ProviderSet is biz providers.
var ProviderSet = wire.NewSet(NewGreeterUsecase, NewNoticeUsecase, outer.ProviderSet)
