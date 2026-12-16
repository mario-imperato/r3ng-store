package commons

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// @tpm-schematics:start-region("top-file-section")

const (
	StatusFieldName    = "%s.status"
	ValidFromFieldName = "%s.valid_from"
	ValidToFieldName   = "%s.valid_to"

	SysInfoStatusDisabled     = "disabled"
	SysInfoStatusEnabled      = "enabled"
	SysInfoStatusRangeEnabled = "range-enabled"
)

// @tpm-schematics:end-region("top-file-section")

type SysInfo struct {
	Status     string        `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	CreatedAt  bson.DateTime `json:"created_at,omitempty" bson:"created_at,omitempty" yaml:"created_at,omitempty"`
	ModifiedAt bson.DateTime `json:"modified_at,omitempty" bson:"modified_at,omitempty" yaml:"modified_at,omitempty"`
	ValidFrom  string        `json:"valid_from,omitempty" bson:"valid_from,omitempty" yaml:"valid_from,omitempty"`
	ValidTo    string        `json:"valid_to,omitempty" bson:"valid_to,omitempty" yaml:"valid_to,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s SysInfo) IsZero() bool {
	return s.Status == "" && s.CreatedAt == 0 && s.ModifiedAt == 0 && s.ValidFrom == "" && s.ValidTo == ""
}

// @tpm-schematics:start-region("bottom-file-section")

// AndSysInfoEnabled filters for documents that are currently enabled: either <sysInfoFieldName>.status
// is "enabled", or <sysInfoFieldName>.status is "range-enabled" and the current date (yyyy-mm-dd) is
// in the [<sysInfoFieldName>.valid_from, <sysInfoFieldName>.valid_to) interval.
//
// It emits a top-level "$or" key, so don't call it twice on the same Criteria, and don't pair
// it with another method that also emits a top-level "$or": the duplicate keys would clobber
// each other. To OR it with other conditions, put them on separate Filter.Or() criteria.
func AndSysInfoEnabled(sysInfoFieldName string) bson.E {
	now := time.Now().Format("2006-01-02")
	return bson.E{Key: "$or", Value: bson.A{
		bson.D{{fmt.Sprintf(StatusFieldName, sysInfoFieldName), SysInfoStatusEnabled}},
		bson.D{
			{fmt.Sprintf(StatusFieldName, sysInfoFieldName), SysInfoStatusRangeEnabled},
			{fmt.Sprintf(ValidFromFieldName, sysInfoFieldName), bson.D{{"$lte", now}}},
			{fmt.Sprintf(ValidToFieldName, sysInfoFieldName), bson.D{{"$gt", now}}},
		},
	}}
}

// @tpm-schematics:end-region("bottom-file-section")
