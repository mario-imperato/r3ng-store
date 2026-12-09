package file

import "go.mongodb.org/mongo-driver/v2/bson"
import "github.com/mario-imperato/r3ng-store/store/commons"

// @tpm-schematics:start-region("top-file-section")
const (
	semLogPackageContext = "file::"
	CollectionId         = "file"

	StatusReady       = "ready"
	StatusToBeDeleted = "to-be-deleted"
)

// @tpm-schematics:end-region("top-file-section")

type File struct {
	OId      bson.ObjectID       `json:"_id,omitempty" bson:"_id,omitempty" yaml:"_id,omitempty"`
	Descr    string              `json:"descr,omitempty" bson:"descr,omitempty" yaml:"descr,omitempty"`
	Role     string              `json:"role,omitempty" bson:"role,omitempty" yaml:"role,omitempty"`
	BidRef   commons.BidTextPair `json:"bid_ref,omitempty" bson:"bid_ref,omitempty" yaml:"bid_ref,omitempty"`
	Metadata bson.M              `json:"metadata,omitempty" bson:"metadata,omitempty" yaml:"metadata,omitempty"`
	Info     commons.FileInfo    `json:"info,omitempty" bson:"info,omitempty" yaml:"info,omitempty"`
	SysInfo  commons.SysInfo     `json:"sys_info,omitempty" bson:"sys_info,omitempty" yaml:"sys_info,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s File) IsZero() bool {
	return s.OId == bson.NilObjectID && s.Descr == "" && s.Role == "" && s.BidRef.IsZero() && len(s.Metadata) == 0 && s.Info.IsZero() && s.SysInfo.IsZero()
}

type QueryResult struct {
	Records int    `json:"records,omitempty" bson:"records,omitempty" yaml:"records,omitempty"`
	Data    []File `json:"data,omitempty" bson:"data,omitempty" yaml:"data,omitempty"`
}

type FormResponseError struct {
	Field string `json:"field,omitempty" bson:"field,omitempty" yaml:"field,omitempty"`
	Error string `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
}

type FormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	Document    *File               `json:"document,omitempty" bson:"document,omitempty" yaml:"document,omitempty"`
}

// @tpm-schematics:start-region("bottom-file-section")

func (s File) FileReference() commons.FileReference {

	fr := commons.FileReference{OId: s.OId}
	for _, v := range s.Vrnts {
		fr.SrcSet = append(fr.SrcSet, commons.FileVariant{
			Ct:   v.Ct,
			Wd:   v.Wd,
			Ht:   v.Ht,
			Bln:  v.Bln,
			Url:  v.Url,
			Role: v.Role,
		})
	}

	return fr
}

// @tpm-schematics:end-region("bottom-file-section")
