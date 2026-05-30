package audit_log

import (
	"github.com/suncade/gogenesis/api/proto/audit_log"
	auditlogApplication "github.com/suncade/gogenesis/internal/application/auditlog"
)

type handler struct {
	audit_log.UnimplementedAuditLogServiceServer
	auditLogUsecase auditlogApplication.AuditLogUsecase
}

func NewHandler() *handler {
	return &handler{}
}

func (h *handler) SetAuditLogUsecase(u auditlogApplication.AuditLogUsecase) *handler {
	h.auditLogUsecase = u
	return h
}

func (h *handler) Validate() audit_log.AuditLogServiceServer {
	if h.auditLogUsecase == nil {
		panic("auditLogUsecase is nil")
	}
	return h
}
