// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"
	"net/http"
	"path/filepath"
	"user/pkg"

	"api/internal/svc"
	"api/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadVideoLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadVideoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadVideoLogic {
	return &UploadVideoLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UploadVideoLogic) UploadVideo(req *http.Request) (resp *types.Response, err error) {
	// todo: add your logic here and delete this line
	_, m, err := req.FormFile("file")
	if err != nil {
		return &types.Response{
			Data: nil,
			Msg:  err.Error(),
			Code: 400,
		}, nil
	}
	if m.Size > 150*1024*1024 {
		return &types.Response{
			Data: nil,
			Msg:  "文件大小不能超过150M",
			Code: 400,
		}, nil
	}
	ext := filepath.Ext(m.Filename)

	if ext != ".mp4" {
		return &types.Response{
			Data: nil,
			Msg:  "文件类型只能为.MP4",
			Code: 400,
		}, nil
	}

	upload, err := pkg.Upload(m)
	if err != nil {
		return &types.Response{
			Data: nil,
			Msg:  err.Error(),
			Code: 400,
		}, nil
	}
	return &types.Response{
		Data: upload,
		Msg:  "success",
		Code: 200,
	}, nil
}
