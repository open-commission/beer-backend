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

func ManageUserHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ManageUserRequest
		if err := httpx.Parse(r, &req); err != nil {
			base.Fail(w, err.Error())
			return
		}

		l := logic.NewManageUserLogic(r.Context(), svcCtx)
		resp, err := l.ManageUser(&req)
		if err != nil {
			base.Fail(w, err.Error())
		} else {
			base.Success(w, resp)
		}
	}
}
