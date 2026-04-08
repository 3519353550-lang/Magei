// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package middleware

import (
	"api/internal/types"
	"context"
	"github.com/zeromicro/go-zero/rest/httpx"
	"net/http"
	"user/pkg"
)

type AuthTypeMiddleware struct {
}

func NewAuthTypeMiddleware() *AuthTypeMiddleware {
	return &AuthTypeMiddleware{}
}

func (m *AuthTypeMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO generate middleware implement function, delete after code implementation

		token := r.Header.Get("token")
		if token == "" {
			httpx.OkJsonCtx(r.Context(), w, &types.Response{
				Data: nil,
				Msg:  "未登录",
				Code: 400,
			})
			return
		}

		parseToken, err := pkg.ParseToken(token)
		if err != nil {
			httpx.OkJsonCtx(r.Context(), w, &types.Response{
				Data: nil,
				Msg:  "解析token失败:" + err.Error(),
				Code: 400,
			})
			return
		}
		// Passthrough to next handler if nee
		cxt := context.WithValue(r.Context(), "userId", parseToken)

		next(w, r.WithContext(cxt))
	}
}
