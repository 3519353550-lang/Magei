// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"api/internal/config"
	"api/internal/middleware"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"user/usersclient"
)

type ServiceContext struct {
	Config   config.Config
	AuthType rest.Middleware
	UserRpc  usersclient.Users
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:   c,
		AuthType: middleware.NewAuthTypeMiddleware().Handle,
		UserRpc:  usersclient.NewUsers(zrpc.MustNewClient(c.UserRpc)),
	}
}
