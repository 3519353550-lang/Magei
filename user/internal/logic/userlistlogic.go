package logic

import (
	"context"
	"user/configs"
	"user/model"

	"user/internal/svc"
	"user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type UserListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUserListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserListLogic {
	return &UserListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UserListLogic) UserList(in *users.UserListRequest) (*users.UserListResponse, error) {
	// todo: add your logic here and delete this line
	var user model.User
	var list []*users.UserList

	list = user.UserList(list, configs.DB, in)
	return &users.UserListResponse{
		List: list,
	}, nil
}
