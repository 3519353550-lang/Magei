package logic

import (
	"context"
	"user/configs"
	"user/model"

	"user/internal/svc"
	"user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type VideoListLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVideoListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VideoListLogic {
	return &VideoListLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VideoListLogic) VideoList(in *users.VideoListRequest) (*users.VideoListResponse, error) {
	// todo: add your logic here and delete this line
	var video model.Video
	var list []*users.VideoList

	list = video.VideoList(list, in, configs.DB)

	return &users.VideoListResponse{
		List: list,
	}, nil
}
