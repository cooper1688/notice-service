package outer

import (
	"context"
	"github.com/go-kratos/kratos/contrib/registry/consul/v2"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/google/wire"
)
import "notice-service/api/notice_user/v1"

var ProviderSet = wire.NewSet(NewNoticeUserClient)

type NoticeUserClient struct {
	registry *consul.Registry
}

func NewNoticeUserClient(registry *consul.Registry) v1.NoticeUserClient {
	endpoint := "discovery:///notice-user"
	conn, err := grpc.DialInsecure(context.Background(),
		grpc.WithEndpoint(endpoint),
		grpc.WithDiscovery(registry),
		grpc.WithHealthCheck(true),
		grpc.WithMiddleware(
			recovery.Recovery(),
		),
		grpc.WithMiddleware(
			tracing.Client(),
		))

	if err != nil {
		panic(err)
	}
	return v1.NewNoticeUserClient(conn)
}
