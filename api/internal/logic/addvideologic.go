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

type AddVideoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAddVideoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddVideoLogic {
	return &AddVideoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *AddVideoLogic) AddVideo(req *types.AddVideoRequest) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line

	data, err := l.svcCtx.UserRpc.AddVideo(l.ctx, &users.AddVideoRequest{
		Title:   req.Title,
		Url:     req.Url,
		Content: req.Content,
		Types:   req.Types,
		Status:  req.Status,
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
