// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"user/users"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoMessageListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVideoMessageListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoMessageListLogic {
	return &VideoMessageListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VideoMessageListLogic) VideoMessageList(req *types.VideoMessageListRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	data, err := l.svcCtx.UserRpc.VideoMessageList(l.ctx, &users.VideoMessageListRequest{
		Page: req.Page,
		Size: req.Size,
	})
	if err != nil {
		return &types.Response{
			Data: nil,
			Msg:  err.Error(),
			Code: 400,
		}, nil
	}

	return &types.Response{
		Data: data,
		Msg:  "success",
		Code: 200,
	}, nil
}
