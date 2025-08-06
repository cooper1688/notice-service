package server

import (
	consul "github.com/go-kratos/kratos/contrib/registry/consul/v2"
	"github.com/google/wire"
	"github.com/hashicorp/consul/api"
	"notice-service/internal/conf"
)

// ProviderSet is server providers.
var ProviderSet = wire.NewSet(NewConsul, NewGRPCServer, NewHTTPServer)

func NewConsul(discovery *conf.Discovery) *consul.Registry {
	// new consul client
	config := api.DefaultConfig()
	config.Address = discovery.Consul.Address
	//config.WaitTime = time.
	client, err := api.NewClient(config)
	if err != nil {
		panic(err)
	}
	// new reg with consul client
	return consul.New(client, consul.WithHealthCheck(true))
}
