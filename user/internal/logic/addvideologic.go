package logic

import (
	"context"
	"errors"
	"user/configs"
	"user/model"

	"user/internal/svc"
	"user/users"

	"github.com/zeromicro/go-zero/core/logx"
)

type AddVideoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddVideoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddVideoLogic {
	return &AddVideoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *AddVideoLogic) AddVideo(in *users.AddVideoRequest) (*users.AddVideoResponse, error) {
	// todo: add your logic here and delete this line

	video := model.Video{
		//Model:   gorm.Model{},
		Title:   in.Title,
		Url:     in.Url,
		Content: in.Content,
		Types:   in.Types,
		Status:  in.Status,
	}

	err := video.AddVideo(configs.DB)
	if err != nil {
		return nil, errors.New("视频发布失败")
	}
	return &users.AddVideoResponse{
		Success: true,
	}, nil
}
