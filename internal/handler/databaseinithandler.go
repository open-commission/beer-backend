// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"beer/internal/base"
	"beer/internal/logic"
	"beer/internal/svc"
)

func DatabaseInitHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewDatabaseInitLogic(r.Context(), svcCtx)
		resp, err := l.DatabaseInit()
		if err != nil {
			base.Fail(w, err.Error())
		} else {
			base.Success(w, resp)
		}
	}
}
