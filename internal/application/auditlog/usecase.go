package auditlog

import (
	"context"
	"errors"
	"time"

	"github.com/suncade/gogenesis/internal/domain/entity"
	"github.com/suncade/gogenesis/internal/domain/repository"
)

// CreateInput writes one audit log (for interceptor or business layer)
type CreateInput struct {
	OperatorUUID    string
	OperatorName    string
	Action          string
	ResourceType    string
	ResourceID      string
	HTTPMethod      string
	RequestPath     string
	RequestBodySnap string // request summary after desensitization, length limit recommended to be less than 2KB
	ResponseStatus  string
	ResponseCode    int32
	ErrorMessage    string
	IPAddress       string
	UserAgent       string
	DurationMs      int64
}

// ListFilter filter for query
type ListFilter struct {
	OperatorUUID     string
	OperatorUsername string
	Action           string
	TimeFrom         time.Time
	TimeTo           time.Time
}

// ListResult pagination query result
type ListResult struct {
	Items []LogEntry
	Total int64
	Page  int
	Size  int
}

var ErrExportPermissionDenied = errors.New("audit: only admin or audit role can export logs")

type AuditLogUsecase interface {
	Create(ctx context.Context, in CreateInput) error
	List(ctx context.Context, filter ListFilter, page, pageSize int, canSeeAll bool, currentUserUUID string) (ListResult, error)
	Export(ctx context.Context, filter ListFilter, limit int, canExport bool, currentUserUUID string) ([]LogEntry, error)
}

type usecase struct {
	repo repository.AuditLog
}

func NewUsecase() *usecase {
	return &usecase{}
}

func (u *usecase) SetAuditLogRepository(r repository.AuditLog) *usecase {
	u.repo = r
	return u
}

func (u *usecase) Validate() AuditLogUsecase {
	if u.repo == nil {
		panic("auditlog usecase: missing repository")
	}
	return u
}

func (u *usecase) Create(ctx context.Context, in CreateInput) error {
	e := &entity.AuditLog{
		OperatorUUID:    in.OperatorUUID,
		OperatorName:    in.OperatorName,
		OperatorSource:  "jwt",
		Action:          in.Action,
		ResourceType:    in.ResourceType,
		ResourceID:      in.ResourceID,
		HTTPMethod:      in.HTTPMethod,
		RequestPath:     in.RequestPath,
		RequestBodySnap: truncateString(in.RequestBodySnap, 2048),
		ResponseStatus:  in.ResponseStatus,
		ResponseCode:    in.ResponseCode,
		ErrorMessage:    in.ErrorMessage,
		IPAddress:       in.IPAddress,
		UserAgent:       in.UserAgent,
		DurationMs:      in.DurationMs,
		CreatedAt:       time.Now().UTC(),
	}
	return u.repo.Create(ctx, e)
}

func truncateString(s string, maxLen int) string {
	if maxLen <= 0 || len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func (u *usecase) List(ctx context.Context, filter ListFilter, page, pageSize int, canSeeAll bool, currentUserUUID string) (ListResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	rf := repository.AuditLogFilter{
		Action:           filter.Action,
		TimeFrom:         filter.TimeFrom,
		TimeTo:           filter.TimeTo,
		OperatorUsername: filter.OperatorUsername,
	}
	if !canSeeAll {
		rf.OperatorUUID = currentUserUUID
	} else if filter.OperatorUUID != "" {
		rf.OperatorUUID = filter.OperatorUUID
	}

	list, total, err := u.repo.List(ctx, rf, page, pageSize)
	if err != nil {
		return ListResult{}, err
	}
	items := make([]LogEntry, len(list))
	for i := range list {
		items[i] = fromEntity(list[i])
	}
	return ListResult{Items: items, Total: total, Page: page, Size: pageSize}, nil
}

func (u *usecase) Export(ctx context.Context, filter ListFilter, limit int, canExport bool, currentUserUUID string) ([]LogEntry, error) {
	if !canExport {
		return nil, ErrExportPermissionDenied
	}
	if limit <= 0 || limit > ExportMaxLimit {
		limit = ExportMaxLimit
	}

	rf := repository.AuditLogFilter{
		Action:           filter.Action,
		TimeFrom:         filter.TimeFrom,
		TimeTo:           filter.TimeTo,
		OperatorUsername: filter.OperatorUsername,
	}
	if filter.OperatorUUID != "" {
		rf.OperatorUUID = filter.OperatorUUID
	}

	list, err := u.repo.ListForExport(ctx, rf, limit)
	if err != nil {
		return nil, err
	}
	out := make([]LogEntry, len(list))
	for i := range list {
		out[i] = fromEntity(list[i])
	}
	return out, nil
}
