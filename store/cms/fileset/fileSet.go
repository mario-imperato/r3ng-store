package fileset

import (
	"errors"

	"go.mongodb.org/mongo-driver/v2/bson"
)
import "github.com/mario-imperato/r3ng-store/store/commons"

// @tpm-schematics:start-region("top-file-section")
const (
	semLogPackageContext = "file::"
	CollectionId         = "file"

	StatusReady       = "ready"
	StatusToBeDeleted = "to-be-deleted"
)

// @tpm-schematics:end-region("top-file-section")

type FileSet struct {
	OId      bson.ObjectID      `json:"_id,omitempty" bson:"_id,omitempty" yaml:"_id,omitempty"`
	Caption  string             `json:"caption,omitempty" bson:"caption,omitempty" yaml:"caption,omitempty"`
	Role     string             `json:"role,omitempty" bson:"role,omitempty" yaml:"role,omitempty"`
	Metadata bson.M             `json:"metadata,omitempty" bson:"metadata,omitempty" yaml:"metadata,omitempty"`
	Variants []commons.FileInfo `json:"variants,omitempty" bson:"variants,omitempty" yaml:"variants,omitempty"`
	SysInfo  commons.SysInfo    `json:"sys_info,omitempty" bson:"sys_info,omitempty" yaml:"sys_info,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s FileSet) IsZero() bool {
	return s.OId == bson.NilObjectID && s.Caption == "" && s.Role == "" && len(s.Metadata) == 0 && len(s.Variants) == 0 && s.SysInfo.IsZero()
}

type QueryResult struct {
	Records int       `json:"records,omitempty" bson:"records,omitempty" yaml:"records,omitempty"`
	Data    []FileSet `json:"data,omitempty" bson:"data,omitempty" yaml:"data,omitempty"`
}

type FormResponseError struct {
	Field string `json:"field,omitempty" bson:"field,omitempty" yaml:"field,omitempty"`
	Error string `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
}

type FormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	Document    *FileSet            `json:"document,omitempty" bson:"document,omitempty" yaml:"document,omitempty"`
}

// @tpm-schematics:start-region("bottom-file-section")

func (s FileSet) PrimaryVariant() (commons.FileRef, error) {

	if len(s.Variants) == 0 {
		return commons.FileRef{}, errors.New("no variants found")
	}

	return commons.FileRef{
		Caption:     s.Caption,
		Info:        "",
		Ct:          s.Variants[0].Ct,
		Wd:          s.Variants[0].Wd,
		Ht:          s.Variants[0].Ht,
		Url:         s.Variants[0].Url,
		Role:        s.Variants[0].Role,
		FileSetId:   s.Variants[0].FileSetId,
		NumVariants: int32(len(s.Variants)),
	}, nil

}

// @tpm-schematics:end-region("bottom-file-section")
