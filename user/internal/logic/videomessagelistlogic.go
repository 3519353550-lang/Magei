package logic

import (
	"context"
	"user/configs"
	"user/model"

	"user/internal/svc"
	"user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoMessageListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVideoMessageListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoMessageListLogic {
	return &VideoMessageListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VideoMessageListLogic) VideoMessageList(in *users.VideoMessageListRequest) (*users.VideoMessageListResponse, error) {
	// todo: add your logic here and delete this line
	var video model.Video
	var list []*users.VideoList

	list = video.VideoMessageList(list, in, configs.DB)
	return &users.VideoMessageListResponse{
		List: list,
	}, nil
}
