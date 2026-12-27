package page

import (
	"net/http"

	"github.com/mario-imperato/r3ng-store/store/cms/cms_commons"
	"go.mongodb.org/mongo-driver/v2/bson"
)
import "github.com/mario-imperato/r3ng-store/store/commons"

// @tpm-schematics:start-region("top-file-section")

const (
	EntityType           = "page"
	CollectionId         = "page"
	SequenceId           = "page"
	SequenceFormat       = "PG%013d"
	semLogPackageContext = "page::"

	FormResponseOK = http.StatusOK
)

// @tpm-schematics:end-region("top-file-section")

type Page struct {
	OId      bson.ObjectID         `json:"_id,omitempty" bson:"_id,omitempty" yaml:"_id,omitempty"`
	Bid      string                `json:"_bid,omitempty" bson:"_bid,omitempty" yaml:"_bid,omitempty"`
	Et       string                `json:"_et,omitempty" bson:"_et,omitempty" yaml:"_et,omitempty"`
	Domain   string                `json:"domain,omitempty" bson:"domain,omitempty" yaml:"domain,omitempty"`
	Site     string                `json:"site,omitempty" bson:"site,omitempty" yaml:"site,omitempty"`
	SysTitle string                `json:"sys_title,omitempty" bson:"sys_title,omitempty" yaml:"sys_title,omitempty"`
	Link     commons.Href          `json:"link" bson:"link" yaml:"link"`
	Content  []cms_commons.Content `json:"content,omitempty" bson:"content,omitempty" yaml:"content,omitempty"`
	Pictures commons.FileRefs      `json:"pictures,omitempty" bson:"pictures,omitempty" yaml:"pictures,omitempty"`
	SysInfo  commons.SysInfo       `json:"sys_info" bson:"sys_info" yaml:"sys_info"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Page) IsZero() bool {
	return s.OId == bson.NilObjectID && s.Bid == "" && s.Et == "" && s.Domain == "" && s.Site == "" && s.SysTitle == "" && s.Link.IsZero() && len(s.Content) == 0 && len(s.Pictures) == 0 && s.SysInfo.IsZero()
}

type QueryResult struct {
	Records int    `json:"records,omitempty" bson:"records,omitempty" yaml:"records,omitempty"`
	Data    []Page `json:"data,omitempty" bson:"data,omitempty" yaml:"data,omitempty"`
}

type FormResponseError struct {
	Field string `json:"field,omitempty" bson:"field,omitempty" yaml:"field,omitempty"`
	Error string `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
}

type FormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	Document    *Page               `json:"document,omitempty" bson:"document,omitempty" yaml:"document,omitempty"`
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
