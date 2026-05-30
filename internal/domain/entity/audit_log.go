package entity

import "time"

// AuditLog is the system operation audit log
type AuditLog struct {
	ID int64 `gorm:"primaryKey"`

	// operator
	OperatorUUID   string `gorm:"column:operator_uuid;size:36;index:idx_audit_operator_created"`
	OperatorName   string `gorm:"column:operator_name;size:100"`  // redundant, for query display
	OperatorSource string `gorm:"column:operator_source;size:32"` // e.g. "jwt", "system"

	// operation function
	Action       string `gorm:"column:action;size:256;index:idx_audit_action_created"` // gRPC FullMethod or function identifier
	ResourceType string `gorm:"column:resource_type;size:64;index"`                    // resource type: user, role, order, etc.
	ResourceID   string `gorm:"column:resource_id;size:64"`                            // resource ID (optional)

	// request and response
	HTTPMethod      string `gorm:"column:http_method;size:16"`
	RequestPath     string `gorm:"column:request_path;size:512"`
	RequestBodySnap string `gorm:"column:request_body_snapshot;type:text"` // request summary after desensitization, length limit
	ResponseStatus  string `gorm:"column:response_status;size:32"`         // OK, INVALID_ARGUMENT, etc.
	ResponseCode    int32  `gorm:"column:response_code"`                   // gRPC code number
	ErrorMessage    string `gorm:"column:error_message;type:text"`         // error message (if any)

	// client and environment
	IPAddress string `gorm:"column:ip_address;size:64"`
	UserAgent string `gorm:"column:user_agent;size:512"`

	// duration (milliseconds, optional)
	DurationMs int64 `gorm:"column:duration_ms"`

	CreatedAt time.Time `gorm:"column:created_at;index:idx_audit_operator_created;index:idx_audit_action_created;index:idx_audit_created_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }
