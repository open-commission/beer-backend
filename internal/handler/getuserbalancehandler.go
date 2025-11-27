// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"beer/internal/logic"
	"beer/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetUserBalanceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewGetUserBalanceLogic(r.Context(), svcCtx)
		resp, err := l.GetUserBalance()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
