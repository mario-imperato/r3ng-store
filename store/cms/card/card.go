package card

import (
	"fmt"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)
import "github.com/mario-imperato/r3ng-store/store/commons"
import "github.com/mario-imperato/r3ng-store/store/cms_commons"

// @tpm-schematics:start-region("top-file-section")

const (
	EntityType           = "card"
	CollectionId         = "card"
	SequenceId           = "card"
	SequenceFormat       = "CRD%012d"
	semLogPackageContext = "card::"

	ProfileCarousel     = "carousel"
	ProfileGeneral      = "general"
	ProfileLinkCard     = "link-card"
	ProfileVideo        = "video"
	ProfileOrganization = "organization"
	FormResponseOK      = http.StatusOK
)

// @tpm-schematics:end-region("top-file-section")

type Card struct {
	OId          bson.ObjectID         `json:"_id,omitempty" bson:"_id,omitempty" yaml:"_id,omitempty"`
	Bid          string                `json:"_bid,omitempty" bson:"_bid,omitempty" yaml:"_bid,omitempty"`
	Et           string                `json:"_et,omitempty" bson:"_et,omitempty" yaml:"_et,omitempty"`
	Domain       string                `json:"domain,omitempty" bson:"domain,omitempty" yaml:"domain,omitempty"`
	Site         string                `json:"site,omitempty" bson:"site,omitempty" yaml:"site,omitempty"`
	SysTitle     string                `json:"sys_title,omitempty" bson:"sys_title,omitempty" yaml:"sys_title,omitempty"`
	Tag          string                `json:"tag,omitempty" bson:"tag,omitempty" yaml:"tag,omitempty"`
	Profile      string                `json:"profile,omitempty" bson:"profile,omitempty" yaml:"profile,omitempty"`
	RefDate      string                `json:"ref_date,omitempty" bson:"ref_date,omitempty" yaml:"ref_date,omitempty"`
	WithLinkCard bool                  `json:"with_link_card,omitempty" bson:"with_link_card,omitempty" yaml:"with_link_card,omitempty"`
	Groups       []string              `json:"groups,omitempty" bson:"groups,omitempty" yaml:"groups,omitempty"`
	Link         commons.Href          `json:"link" bson:"link,omitempty" yaml:"link,omitempty"`
	Content      []cms_commons.Content `json:"content,omitempty" bson:"content,omitempty" yaml:"content,omitempty"`
	Attachments  commons.FileRefs      `json:"attachments,omitempty" bson:"attachments,omitempty" yaml:"attachments,omitempty"`
	Pictures     commons.FileRefs      `json:"pictures,omitempty" bson:"pictures,omitempty" yaml:"pictures,omitempty"`
	Gallery      commons.FileRefs      `json:"gallery,omitempty" bson:"gallery,omitempty" yaml:"gallery,omitempty"`
	SeeAlso      []commons.Href        `json:"see_also,omitempty" bson:"see_also,omitempty" yaml:"see_also,omitempty"`
	YtVideos     []string              `json:"yt_videos,omitempty" bson:"yt_videos,omitempty" yaml:"yt_videos,omitempty"`
	OrgInfo      commons.OrgInfo       `json:"org_info" bson:"org_info,omitempty" yaml:"org_info,omitempty"`
	SysInfo      commons.SysInfo       `json:"sys_info" bson:"sys_info,omitempty" yaml:"sys_info,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s Card) IsZero() bool {
	return s.OId == bson.NilObjectID && s.Bid == "" && s.Et == "" && s.Domain == "" && s.Site == "" && s.SysTitle == "" && s.Tag == "" && s.Profile == "" && s.RefDate == "" && !s.WithLinkCard && len(s.Groups) == 0 && s.Link.IsZero() && len(s.Content) == 0 && len(s.Attachments) == 0 && len(s.Pictures) == 0 && len(s.Gallery) == 0 && len(s.SeeAlso) == 0 && len(s.YtVideos) == 0 && s.OrgInfo.IsZero() && s.SysInfo.IsZero()
}

type QueryResult struct {
	Records int    `json:"records,omitempty" bson:"records,omitempty" yaml:"records,omitempty"`
	Data    []Card `json:"data,omitempty" bson:"data,omitempty" yaml:"data,omitempty"`
}

type FormResponseError struct {
	Field string `json:"field,omitempty" bson:"field,omitempty" yaml:"field,omitempty"`
	Error string `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
}

type FormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	Document    *Card               `json:"document,omitempty" bson:"document,omitempty" yaml:"document,omitempty"`
}

// @tpm-schematics:start-region("bottom-file-section")
type SeeAlsoFormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	SeeAlso     []commons.Href      `json:"see_also,omitempty" bson:"see_also,omitempty" yaml:"see_also,omitempty"`
}

type AttachmentsFormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	Attachments []commons.FileRef   `json:"attachments,omitempty" bson:"attachments,omitempty" yaml:"attachments,omitempty"`
}

type YtVideosFormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	YtVideos    []string            `json:"yt_videos,omitempty" bson:"yt_videos,omitempty" yaml:"yt_videos,omitempty"`
}

type ContactsFormResponse struct {
	Status      int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message     string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	Contacts    []commons.Contact   `json:"contacts,omitempty" bson:"contacts,omitempty" yaml:"contacts,omitempty"`
}

type PointsOfInterestFormResponse struct {
	Status           int                 `json:"status,omitempty" bson:"status,omitempty" yaml:"status,omitempty"`
	Message          string              `json:"message,omitempty" bson:"message,omitempty" yaml:"message,omitempty"`
	FieldErrors      []FormResponseError `json:"fieldErrors,omitempty" bson:"fieldErrors,omitempty" yaml:"fieldErrors,omitempty"`
	PointsOfInterest []commons.Poi       `json:"points_of_interest,omitempty" bson:"points_of_interest,omitempty" yaml:"points_of_interest,omitempty"`
}

func LinkCardBidOfCard(bid string) string {
	return fmt.Sprintf("link-%s", bid)
}

func (s Card) LinkCard() Card {

	var ct cms_commons.Content
	if len(s.Content) == 0 {
		ct = cms_commons.Content{
			Lang:  "it",
			Title: s.SysTitle,
			// SubTitle: "",
			Excerpt: "Not Provided",
			// Text:     "",
		}
	} else {
		ct = cms_commons.Content{
			Lang:     "it",
			Title:    s.Content[0].Title,
			SubTitle: s.Content[0].SubTitle,
			Excerpt:  s.Content[0].Excerpt,
			// Text:     "",
		}
	}

	return Card{
		Bid:          LinkCardBidOfCard(s.Bid),
		Et:           EntityType,
		Domain:       s.Domain,
		Site:         s.Site,
		SysTitle:     s.SysTitle,
		Tag:          s.Tag,
		Profile:      ProfileLinkCard,
		RefDate:      s.RefDate,
		WithLinkCard: false,
		Groups:       nil,
		Link:         s.Link,
		Content:      []cms_commons.Content{ct},
		Attachments:  nil,
		Pictures:     nil,
		Gallery:      nil,
		SeeAlso:      nil,
		YtVideos:     nil,
		SysInfo: commons.SysInfo{
			Status:     "enabled",
			CreatedAt:  bson.NewDateTimeFromTime(time.Now()),
			ModifiedAt: 0,
			// ValidFrom:  "",
			// ValidTo:    "",
		},
	}
}

func NewCard(domain, site, bid string, profile, title string) *Card {
	return &Card{
		Bid:          bid,
		Et:           EntityType,
		Domain:       domain,
		Site:         site,
		SysTitle:     title,
		Tag:          "",
		Profile:      profile,
		RefDate:      "",
		WithLinkCard: false,
		Groups:       nil,
		Link: commons.Href{
			Mode: commons.HrefModeNone,
		},
		Content: []cms_commons.Content{
			{
				Lang:  "it",
				Title: title,
			},
		},
		OrgInfo: commons.OrgInfo{},
		SysInfo: commons.SysInfo{
			Status:    "disabled",
			CreatedAt: bson.NewDateTimeFromTime(time.Now()),
		},
	}
}

// @tpm-schematics:end-region("bottom-file-section")
