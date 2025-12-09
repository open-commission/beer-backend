// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"beer/internal/base"
	"beer/internal/logic"
	"beer/internal/svc"
	"beer/internal/types"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func ManageUserBalanceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ManageUserBalanceRequest
		if err := httpx.Parse(r, &req); err != nil {
			base.Fail(w, err.Error())
			return
		}

		l := logic.NewManageUserBalanceLogic(r.Context(), svcCtx)
		resp, err := l.ManageUserBalance(&req)
		if err != nil {
			base.Fail(w, err.Error())
		} else {
			base.Success(w, resp)
		}
	}
}
