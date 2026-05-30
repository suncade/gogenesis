package audit_log

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/suncade/gogenesis/api/proto/audit_log"
	auditlogApplication "github.com/suncade/gogenesis/internal/application/auditlog"
	"github.com/suncade/gogenesis/internal/pkg/authctx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toProtoEntry(e auditlogApplication.LogEntry) *audit_log.AuditLogEntry {
	return &audit_log.AuditLogEntry{
		Id:             e.ID,
		OperatorUuid:   e.OperatorUUID,
		OperatorName:   e.OperatorName,
		Action:         e.Action,
		ResourceType:   e.ResourceType,
		ResourceId:     e.ResourceID,
		HttpMethod:     e.HTTPMethod,
		RequestPath:    e.RequestPath,
		ResponseStatus: e.ResponseStatus,
		ResponseCode:   e.ResponseCode,
		ErrorMessage:   e.ErrorMessage,
		IpAddress:      e.IPAddress,
		UserAgent:      e.UserAgent,
		DurationMs:     e.DurationMs,
		CreatedAt:      e.CreatedAt,
	}
}

func (h *handler) ListAuditLogs(ctx context.Context, req *audit_log.ListAuditLogsRequest) (*audit_log.ListAuditLogsResponse, error) {
	userUUID, ok := authctx.UserID(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "not authenticated")
	}
	canSeeAll := authctx.HasRole(ctx, "admin") || authctx.HasRole(ctx, "audit")

	page := int(req.GetPage())
	if page <= 0 {
		page = 1
	}
	pageSize := int(req.GetPageSize())
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	filter := auditlogApplication.ListFilter{
		OperatorUUID:     req.GetOperatorUuid(),
		OperatorUsername: req.GetOperatorUsername(),
		Action:           req.GetAction(),
	}
	if req.GetTimeFrom() > 0 {
		filter.TimeFrom = time.Unix(req.GetTimeFrom(), 0).UTC()
	}
	if req.GetTimeTo() > 0 {
		filter.TimeTo = time.Unix(req.GetTimeTo(), 0).UTC()
	}

	result, err := h.auditLogUsecase.List(ctx, filter, page, pageSize, canSeeAll, userUUID)
	if err != nil {
		return nil, status.Error(codes.Internal, fmt.Sprintf("list audit logs: %v", err))
	}

	items := make([]*audit_log.AuditLogEntry, len(result.Items))
	for i := range result.Items {
		items[i] = toProtoEntry(result.Items[i])
	}
	return &audit_log.ListAuditLogsResponse{
		Items:    items,
		Total:    result.Total,
		Page:     int32(result.Page),
		PageSize: int32(result.Size),
	}, nil
}

func (h *handler) ExportAuditLogs(ctx context.Context, req *audit_log.ExportAuditLogsRequest) (*audit_log.ExportAuditLogsResponse, error) {
	userUUID, ok := authctx.UserID(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "not authenticated")
	}
	canExport := authctx.HasRole(ctx, "admin") || authctx.HasRole(ctx, "audit")
	if !canExport {
		return nil, status.Error(codes.PermissionDenied, "only admin or audit role can export logs")
	}

	limit := int(req.GetLimit())
	if limit <= 0 || limit > auditlogApplication.ExportMaxLimit {
		limit = auditlogApplication.ExportMaxLimit
	}

	filter := auditlogApplication.ListFilter{
		OperatorUUID:     req.GetOperatorUuid(),
		OperatorUsername: req.GetOperatorUsername(),
		Action:           req.GetAction(),
	}
	if req.GetTimeFrom() > 0 {
		filter.TimeFrom = time.Unix(req.GetTimeFrom(), 0).UTC()
	}
	if req.GetTimeTo() > 0 {
		filter.TimeTo = time.Unix(req.GetTimeTo(), 0).UTC()
	}

	list, err := h.auditLogUsecase.Export(ctx, filter, limit, true, userUUID)
	if err != nil {
		if errors.Is(err, auditlogApplication.ErrExportPermissionDenied) {
			return nil, status.Error(codes.PermissionDenied, err.Error())
		}
		return nil, status.Error(codes.Internal, fmt.Sprintf("export audit logs: %v", err))
	}

	items := make([]*audit_log.AuditLogEntry, len(list))
	for i := range list {
		items[i] = toProtoEntry(list[i])
	}
	return &audit_log.ExportAuditLogsResponse{Items: items}, nil
}
