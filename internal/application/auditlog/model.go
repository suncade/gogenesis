package auditlog

import "github.com/suncade/gogenesis/internal/domain/entity"

// LogEntry single audit log display
type LogEntry struct {
	ID             int64  `json:"id"`
	OperatorUUID   string `json:"operator_uuid"`
	OperatorName   string `json:"operator_name"`
	Action         string `json:"action"`
	ResourceType   string `json:"resource_type"`
	ResourceID     string `json:"resource_id"`
	HTTPMethod     string `json:"http_method"`
	RequestPath    string `json:"request_path"`
	ResponseStatus string `json:"response_status"`
	ResponseCode   int32  `json:"response_code"`
	ErrorMessage   string `json:"error_message"`
	IPAddress      string `json:"ip_address"`
	UserAgent      string `json:"user_agent"`
	DurationMs     int64  `json:"duration_ms"`
	CreatedAt      int64  `json:"created_at"` // Unix seconds
}

func fromEntity(e entity.AuditLog) LogEntry {
	return LogEntry{
		ID:             e.ID,
		OperatorUUID:   e.OperatorUUID,
		OperatorName:   e.OperatorName,
		Action:         e.Action,
		ResourceType:   e.ResourceType,
		ResourceID:     e.ResourceID,
		HTTPMethod:     e.HTTPMethod,
		RequestPath:    e.RequestPath,
		ResponseStatus: e.ResponseStatus,
		ResponseCode:   e.ResponseCode,
		ErrorMessage:   e.ErrorMessage,
		IPAddress:      e.IPAddress,
		UserAgent:      e.UserAgent,
		DurationMs:     e.DurationMs,
		CreatedAt:      e.CreatedAt.Unix(),
	}
}

const ExportMaxLimit = 50000
