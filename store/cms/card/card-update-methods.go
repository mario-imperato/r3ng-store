package card

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/mario-imperato/r3ng-store/store/cms_commons"
	"github.com/mario-imperato/r3ng-store/store/commons"
)

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

func UpdateMethodsGoInfo() string {
	i := fmt.Sprintf("tpm_morphia query filter support generated for %s package on %s", "author", time.Now().String())
	return i
}

type UnsetMode int64

const (
	UnSpecified     UnsetMode = 0
	KeepCurrent               = 1
	UnsetData                 = 2
	SetData2Default           = 3
)

type UnsetOption func(uopt *UnsetOptions)

type UnsetOptions struct {
	DefaultMode  UnsetMode
	OId          UnsetMode
	Bid          UnsetMode
	Et           UnsetMode
	Domain       UnsetMode
	Site         UnsetMode
	SysTitle     UnsetMode
	Tag          UnsetMode
	Profile      UnsetMode
	RefDate      UnsetMode
	WithLinkCard UnsetMode
	Groups       UnsetMode
	Link         UnsetMode
	Content      UnsetMode
	Attachments  UnsetMode
	Pictures     UnsetMode
	Gallery      UnsetMode
	SeeAlso      UnsetMode
	YtVideos     UnsetMode
	OrgInfo      UnsetMode
	SysInfo      UnsetMode
}

func (uo *UnsetOptions) ResolveUnsetMode(um UnsetMode) UnsetMode {
	if um == UnSpecified {
		um = uo.DefaultMode
	}

	return um
}

func WithDefaultUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.DefaultMode = m
	}
}
func WithOIdUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.OId = m
	}
}
func WithBidUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Bid = m
	}
}
func WithEtUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Et = m
	}
}
func WithDomainUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Domain = m
	}
}
func WithSiteUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Site = m
	}
}
func WithSysTitleUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.SysTitle = m
	}
}
func WithTagUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Tag = m
	}
}
func WithProfileUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Profile = m
	}
}
func WithRefDateUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.RefDate = m
	}
}
func WithWithLinkCardUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.WithLinkCard = m
	}
}
func WithGroupsUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Groups = m
	}
}
func WithLinkUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Link = m
	}
}
func WithContentUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Content = m
	}
}
func WithAttachmentsUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Attachments = m
	}
}
func WithPicturesUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Pictures = m
	}
}
func WithGalleryUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Gallery = m
	}
}
func WithSeeAlsoUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.SeeAlso = m
	}
}
func WithYtVideosUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.YtVideos = m
	}
}
func WithOrgInfoUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.OrgInfo = m
	}
}
func WithSysInfoUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.SysInfo = m
	}
}

type UpdateOption func(ud *UpdateDocument)
type UpdateOptions []UpdateOption

// GetUpdateDocumentFromOptions convenience method to create an update document from single updates instead of a whole object
func GetUpdateDocumentFromOptions(opts ...UpdateOption) UpdateDocument {
	ud := UpdateDocument{}
	for _, o := range opts {
		o(&ud)
	}

	return ud
}

// GetUpdateDocument
// Convenience method to create an Update Document from the values of the top fields of the object. The convenience is in the handling
// the unset because if I pass an empty struct to the update it generates an empty object anyway in the db. Handling the unset eliminates
// the issue and delete an existing value without creating an empty struct.
func GetUpdateDocument(obj *Card, opts ...UnsetOption) UpdateDocument {

	uo := &UnsetOptions{DefaultMode: KeepCurrent}
	for _, o := range opts {
		o(uo)
	}

	ud := UpdateDocument{}
	ud.setOrUnset_bid(obj.Bid, uo.ResolveUnsetMode(uo.Bid))
	ud.setOrUnset_et(obj.Et, uo.ResolveUnsetMode(uo.Et))
	ud.setOrUnsetDomain(obj.Domain, uo.ResolveUnsetMode(uo.Domain))
	ud.setOrUnsetSite(obj.Site, uo.ResolveUnsetMode(uo.Site))
	ud.setOrUnsetSys_title(obj.SysTitle, uo.ResolveUnsetMode(uo.SysTitle))
	ud.setOrUnsetTag(obj.Tag, uo.ResolveUnsetMode(uo.Tag))
	ud.setOrUnsetProfile(obj.Profile, uo.ResolveUnsetMode(uo.Profile))
	ud.setOrUnsetRef_date(obj.RefDate, uo.ResolveUnsetMode(uo.RefDate))
	ud.setOrUnsetWith_link_card(obj.WithLinkCard, uo.ResolveUnsetMode(uo.WithLinkCard))
	ud.setOrUnsetGroups(obj.Groups, uo.ResolveUnsetMode(uo.Groups))
	ud.setOrUnsetLink(&obj.Link, uo.ResolveUnsetMode(uo.Link))
	ud.setOrUnsetContent(obj.Content, uo.ResolveUnsetMode(uo.Content))
	ud.setOrUnsetAttachments(obj.Attachments, uo.ResolveUnsetMode(uo.Attachments))
	ud.setOrUnsetPictures(obj.Pictures, uo.ResolveUnsetMode(uo.Pictures))
	ud.setOrUnsetGallery(obj.Gallery, uo.ResolveUnsetMode(uo.Gallery))
	ud.setOrUnsetSee_also(obj.SeeAlso, uo.ResolveUnsetMode(uo.SeeAlso))
	ud.setOrUnsetYt_videos(obj.YtVideos, uo.ResolveUnsetMode(uo.YtVideos))
	ud.setOrUnsetOrg_info(&obj.OrgInfo, uo.ResolveUnsetMode(uo.OrgInfo))
	ud.setOrUnsetSys_info(&obj.SysInfo, uo.ResolveUnsetMode(uo.SysInfo))

	return ud
}

// SetOId No Remarks
func (ud *UpdateDocument) SetOId(p bson.ObjectID) *UpdateDocument {
	mName := fmt.Sprintf(OIdFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetOId No Remarks
func (ud *UpdateDocument) UnsetOId() *UpdateDocument {
	mName := fmt.Sprintf(OIdFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetOId No Remarks
func (ud *UpdateDocument) setOrUnsetOId(p bson.ObjectID, um UnsetMode) {
	if !p.IsZero() {
		ud.SetOId(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetOId()
		case SetData2Default:
			ud.UnsetOId()
		}
	}
}

// @tpm-schematics:start-region("o-id-field-update-section")
// @tpm-schematics:end-region("o-id-field-update-section")

// Set_bid No Remarks
func (ud *UpdateDocument) Set_bid(p string) *UpdateDocument {
	mName := fmt.Sprintf(BidFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// Unset_bid No Remarks
func (ud *UpdateDocument) Unset_bid() *UpdateDocument {
	mName := fmt.Sprintf(BidFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnset_bid No Remarks
func (ud *UpdateDocument) setOrUnset_bid(p string, um UnsetMode) {
	if p != "" {
		ud.Set_bid(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.Unset_bid()
		case SetData2Default:
			ud.Unset_bid()
		}
	}
}

func UpdateWith_bid(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.Set_bid(p)
		} else {
			ud.Unset_bid()
		}
	}
}

// @tpm-schematics:start-region("-bid-field-update-section")
// @tpm-schematics:end-region("-bid-field-update-section")

// Set_et No Remarks
func (ud *UpdateDocument) Set_et(p string) *UpdateDocument {
	mName := fmt.Sprintf(EtFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// Unset_et No Remarks
func (ud *UpdateDocument) Unset_et() *UpdateDocument {
	mName := fmt.Sprintf(EtFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnset_et No Remarks
func (ud *UpdateDocument) setOrUnset_et(p string, um UnsetMode) {
	if p != "" {
		ud.Set_et(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.Unset_et()
		case SetData2Default:
			ud.Unset_et()
		}
	}
}

func UpdateWith_et(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.Set_et(p)
		} else {
			ud.Unset_et()
		}
	}
}

// @tpm-schematics:start-region("-et-field-update-section")
// @tpm-schematics:end-region("-et-field-update-section")

// SetDomain No Remarks
func (ud *UpdateDocument) SetDomain(p string) *UpdateDocument {
	mName := fmt.Sprintf(DomainFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetDomain No Remarks
func (ud *UpdateDocument) UnsetDomain() *UpdateDocument {
	mName := fmt.Sprintf(DomainFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetDomain No Remarks
func (ud *UpdateDocument) setOrUnsetDomain(p string, um UnsetMode) {
	if p != "" {
		ud.SetDomain(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetDomain()
		case SetData2Default:
			ud.UnsetDomain()
		}
	}
}

func UpdateWithDomain(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetDomain(p)
		} else {
			ud.UnsetDomain()
		}
	}
}

// @tpm-schematics:start-region("domain-field-update-section")
// @tpm-schematics:end-region("domain-field-update-section")

// SetSite No Remarks
func (ud *UpdateDocument) SetSite(p string) *UpdateDocument {
	mName := fmt.Sprintf(SiteFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetSite No Remarks
func (ud *UpdateDocument) UnsetSite() *UpdateDocument {
	mName := fmt.Sprintf(SiteFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetSite No Remarks
func (ud *UpdateDocument) setOrUnsetSite(p string, um UnsetMode) {
	if p != "" {
		ud.SetSite(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetSite()
		case SetData2Default:
			ud.UnsetSite()
		}
	}
}

func UpdateWithSite(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetSite(p)
		} else {
			ud.UnsetSite()
		}
	}
}

// @tpm-schematics:start-region("site-field-update-section")
// @tpm-schematics:end-region("site-field-update-section")

// SetSys_title No Remarks
func (ud *UpdateDocument) SetSys_title(p string) *UpdateDocument {
	mName := fmt.Sprintf(SysTitleFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetSys_title No Remarks
func (ud *UpdateDocument) UnsetSys_title() *UpdateDocument {
	mName := fmt.Sprintf(SysTitleFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetSys_title No Remarks
func (ud *UpdateDocument) setOrUnsetSys_title(p string, um UnsetMode) {
	if p != "" {
		ud.SetSys_title(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetSys_title()
		case SetData2Default:
			ud.UnsetSys_title()
		}
	}
}

func UpdateWithSys_title(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetSys_title(p)
		} else {
			ud.UnsetSys_title()
		}
	}
}

// @tpm-schematics:start-region("sys-title-field-update-section")
// @tpm-schematics:end-region("sys-title-field-update-section")

// SetTag No Remarks
func (ud *UpdateDocument) SetTag(p string) *UpdateDocument {
	mName := fmt.Sprintf(TagFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetTag No Remarks
func (ud *UpdateDocument) UnsetTag() *UpdateDocument {
	mName := fmt.Sprintf(TagFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetTag No Remarks
func (ud *UpdateDocument) setOrUnsetTag(p string, um UnsetMode) {
	if p != "" {
		ud.SetTag(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetTag()
		case SetData2Default:
			ud.UnsetTag()
		}
	}
}

func UpdateWithTag(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetTag(p)
		} else {
			ud.UnsetTag()
		}
	}
}

// @tpm-schematics:start-region("tag-field-update-section")
// @tpm-schematics:end-region("tag-field-update-section")

// SetProfile No Remarks
func (ud *UpdateDocument) SetProfile(p string) *UpdateDocument {
	mName := fmt.Sprintf(ProfileFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetProfile No Remarks
func (ud *UpdateDocument) UnsetProfile() *UpdateDocument {
	mName := fmt.Sprintf(ProfileFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetProfile No Remarks
func (ud *UpdateDocument) setOrUnsetProfile(p string, um UnsetMode) {
	if p != "" {
		ud.SetProfile(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetProfile()
		case SetData2Default:
			ud.UnsetProfile()
		}
	}
}

func UpdateWithProfile(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetProfile(p)
		} else {
			ud.UnsetProfile()
		}
	}
}

// @tpm-schematics:start-region("profile-field-update-section")
// @tpm-schematics:end-region("profile-field-update-section")

// SetRef_date No Remarks
func (ud *UpdateDocument) SetRef_date(p string) *UpdateDocument {
	mName := fmt.Sprintf(RefDateFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetRef_date No Remarks
func (ud *UpdateDocument) UnsetRef_date() *UpdateDocument {
	mName := fmt.Sprintf(RefDateFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetRef_date No Remarks
func (ud *UpdateDocument) setOrUnsetRef_date(p string, um UnsetMode) {
	if p != "" {
		ud.SetRef_date(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetRef_date()
		case SetData2Default:
			ud.UnsetRef_date()
		}
	}
}

func UpdateWithRef_date(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetRef_date(p)
		} else {
			ud.UnsetRef_date()
		}
	}
}

// @tpm-schematics:start-region("ref-date-field-update-section")
// @tpm-schematics:end-region("ref-date-field-update-section")

// SetWith_link_card No Remarks
func (ud *UpdateDocument) SetWith_link_card(p bool) *UpdateDocument {
	mName := fmt.Sprintf(WithLinkCardFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetWith_link_card No Remarks
func (ud *UpdateDocument) UnsetWith_link_card() *UpdateDocument {
	mName := fmt.Sprintf(WithLinkCardFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetWith_link_card No Remarks
func (ud *UpdateDocument) setOrUnsetWith_link_card(p bool, um UnsetMode) {
	if p {
		ud.SetWith_link_card(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetWith_link_card()
		case SetData2Default:
			ud.UnsetWith_link_card()
		}
	}
}

func UpdateWithWith_link_card(p bool) UpdateOption {
	return func(ud *UpdateDocument) {
		if p {
			ud.SetWith_link_card(p)
		} else {
			ud.UnsetWith_link_card()
		}
	}
}

// @tpm-schematics:start-region("with-link-card-field-update-section")
// @tpm-schematics:end-region("with-link-card-field-update-section")

// SetGroups No Remarks
func (ud *UpdateDocument) SetGroups(p []string) *UpdateDocument {
	mName := fmt.Sprintf(GroupsFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetGroups No Remarks
func (ud *UpdateDocument) UnsetGroups() *UpdateDocument {
	mName := fmt.Sprintf(GroupsFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetGroups No Remarks - here2
func (ud *UpdateDocument) setOrUnsetGroups(p []string, um UnsetMode) {
	if len(p) > 0 {
		ud.SetGroups(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetGroups()
		case SetData2Default:
			ud.UnsetGroups()
		}
	}
}

func UpdateWithGroups(p []string) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetGroups(p)
		} else {
			ud.UnsetGroups()
		}
	}
}

// @tpm-schematics:start-region("groups-field-update-section")
// @tpm-schematics:end-region("groups-field-update-section")

// SetLink No Remarks
func (ud *UpdateDocument) SetLink(p *commons.Href) *UpdateDocument {
	mName := fmt.Sprintf(LinkFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetLink No Remarks
func (ud *UpdateDocument) UnsetLink() *UpdateDocument {
	mName := fmt.Sprintf(LinkFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetLink No Remarks - here2
func (ud *UpdateDocument) setOrUnsetLink(p *commons.Href, um UnsetMode) {
	if p != nil && !p.IsZero() {
		ud.SetLink(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetLink()
		case SetData2Default:
			ud.UnsetLink()
		}
	}
}

func UpdateWithLink(p *commons.Href) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != nil && !p.IsZero() {
			ud.SetLink(p)
		} else {
			ud.UnsetLink()
		}
	}
}

// @tpm-schematics:start-region("link-field-update-section")
// @tpm-schematics:end-region("link-field-update-section")

// SetContent No Remarks
func (ud *UpdateDocument) SetContent(p []cms_commons.Content) *UpdateDocument {
	mName := fmt.Sprintf(ContentFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetContent No Remarks
func (ud *UpdateDocument) UnsetContent() *UpdateDocument {
	mName := fmt.Sprintf(ContentFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetContent No Remarks - here2
func (ud *UpdateDocument) setOrUnsetContent(p []cms_commons.Content, um UnsetMode) {
	if len(p) > 0 {
		ud.SetContent(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetContent()
		case SetData2Default:
			ud.UnsetContent()
		}
	}
}

func UpdateWithContent(p []cms_commons.Content) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetContent(p)
		} else {
			ud.UnsetContent()
		}
	}
}

// @tpm-schematics:start-region("content-field-update-section")
// @tpm-schematics:end-region("content-field-update-section")

// SetAttachments No Remarks
func (ud *UpdateDocument) SetAttachments(p []commons.FileRef) *UpdateDocument {
	mName := fmt.Sprintf(AttachmentsFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetAttachments No Remarks
func (ud *UpdateDocument) UnsetAttachments() *UpdateDocument {
	mName := fmt.Sprintf(AttachmentsFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetAttachments No Remarks - here2
func (ud *UpdateDocument) setOrUnsetAttachments(p []commons.FileRef, um UnsetMode) {
	if len(p) > 0 {
		ud.SetAttachments(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetAttachments()
		case SetData2Default:
			ud.UnsetAttachments()
		}
	}
}

func UpdateWithAttachments(p []commons.FileRef) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetAttachments(p)
		} else {
			ud.UnsetAttachments()
		}
	}
}

// @tpm-schematics:start-region("attachments-field-update-section")
// @tpm-schematics:end-region("attachments-field-update-section")

// SetPictures No Remarks
func (ud *UpdateDocument) SetPictures(p []commons.FileRef) *UpdateDocument {
	mName := fmt.Sprintf(PicturesFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetPictures No Remarks
func (ud *UpdateDocument) UnsetPictures() *UpdateDocument {
	mName := fmt.Sprintf(PicturesFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetPictures No Remarks - here2
func (ud *UpdateDocument) setOrUnsetPictures(p []commons.FileRef, um UnsetMode) {
	if len(p) > 0 {
		ud.SetPictures(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetPictures()
		case SetData2Default:
			ud.UnsetPictures()
		}
	}
}

func UpdateWithPictures(p []commons.FileRef) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetPictures(p)
		} else {
			ud.UnsetPictures()
		}
	}
}

// @tpm-schematics:start-region("pictures-field-update-section")
// @tpm-schematics:end-region("pictures-field-update-section")

// SetGallery No Remarks
func (ud *UpdateDocument) SetGallery(p []commons.FileRef) *UpdateDocument {
	mName := fmt.Sprintf(GalleryFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetGallery No Remarks
func (ud *UpdateDocument) UnsetGallery() *UpdateDocument {
	mName := fmt.Sprintf(GalleryFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetGallery No Remarks - here2
func (ud *UpdateDocument) setOrUnsetGallery(p []commons.FileRef, um UnsetMode) {
	if len(p) > 0 {
		ud.SetGallery(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetGallery()
		case SetData2Default:
			ud.UnsetGallery()
		}
	}
}

func UpdateWithGallery(p []commons.FileRef) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetGallery(p)
		} else {
			ud.UnsetGallery()
		}
	}
}

// @tpm-schematics:start-region("gallery-field-update-section")
// @tpm-schematics:end-region("gallery-field-update-section")

// SetSee_also No Remarks
func (ud *UpdateDocument) SetSee_also(p []commons.Href) *UpdateDocument {
	mName := fmt.Sprintf(SeeAlsoFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetSee_also No Remarks
func (ud *UpdateDocument) UnsetSee_also() *UpdateDocument {
	mName := fmt.Sprintf(SeeAlsoFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetSee_also No Remarks - here2
func (ud *UpdateDocument) setOrUnsetSee_also(p []commons.Href, um UnsetMode) {
	if len(p) > 0 {
		ud.SetSee_also(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetSee_also()
		case SetData2Default:
			ud.UnsetSee_also()
		}
	}
}

func UpdateWithSee_also(p []commons.Href) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetSee_also(p)
		} else {
			ud.UnsetSee_also()
		}
	}
}

// @tpm-schematics:start-region("see-also-field-update-section")
// @tpm-schematics:end-region("see-also-field-update-section")

// SetYt_videos No Remarks
func (ud *UpdateDocument) SetYt_videos(p []string) *UpdateDocument {
	mName := fmt.Sprintf(YtVideosFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetYt_videos No Remarks
func (ud *UpdateDocument) UnsetYt_videos() *UpdateDocument {
	mName := fmt.Sprintf(YtVideosFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetYt_videos No Remarks - here2
func (ud *UpdateDocument) setOrUnsetYt_videos(p []string, um UnsetMode) {
	if len(p) > 0 {
		ud.SetYt_videos(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetYt_videos()
		case SetData2Default:
			ud.UnsetYt_videos()
		}
	}
}

func UpdateWithYt_videos(p []string) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetYt_videos(p)
		} else {
			ud.UnsetYt_videos()
		}
	}
}

// @tpm-schematics:start-region("yt-videos-field-update-section")
// @tpm-schematics:end-region("yt-videos-field-update-section")

// SetOrg_info No Remarks
func (ud *UpdateDocument) SetOrg_info(p *commons.OrgInfo) *UpdateDocument {
	mName := fmt.Sprintf(OrgInfoFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetOrg_info No Remarks
func (ud *UpdateDocument) UnsetOrg_info() *UpdateDocument {
	mName := fmt.Sprintf(OrgInfoFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetOrg_info No Remarks - here2
func (ud *UpdateDocument) setOrUnsetOrg_info(p *commons.OrgInfo, um UnsetMode) {
	if p != nil && !p.IsZero() {
		ud.SetOrg_info(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetOrg_info()
		case SetData2Default:
			ud.UnsetOrg_info()
		}
	}
}

func UpdateWithOrg_info(p *commons.OrgInfo) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != nil && !p.IsZero() {
			ud.SetOrg_info(p)
		} else {
			ud.UnsetOrg_info()
		}
	}
}

// @tpm-schematics:start-region("org-info-field-update-section")
// @tpm-schematics:end-region("org-info-field-update-section")

// SetSys_info No Remarks
func (ud *UpdateDocument) SetSys_info(p *commons.SysInfo) *UpdateDocument {
	mName := fmt.Sprintf(SysInfoFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetSys_info No Remarks
func (ud *UpdateDocument) UnsetSys_info() *UpdateDocument {
	mName := fmt.Sprintf(SysInfoFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetSys_info No Remarks - here2
func (ud *UpdateDocument) setOrUnsetSys_info(p *commons.SysInfo, um UnsetMode) {
	if p != nil && !p.IsZero() {
		ud.SetSys_info(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetSys_info()
		case SetData2Default:
			ud.UnsetSys_info()
		}
	}
}

func UpdateWithSys_info(p *commons.SysInfo) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != nil && !p.IsZero() {
			ud.SetSys_info(p)
		} else {
			ud.UnsetSys_info()
		}
	}
}

// @tpm-schematics:start-region("sys-info-field-update-section")

func UpdateWithSysinfoStatus(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			mName := fmt.Sprintf(SysInfo_StatusFieldName)
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		}
	}
}

func UpdateWithModifiedAtNow() UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(SysInfo_ModifiedAtFieldName)
		ud.Set().Add(func() bson.E {
			return bson.E{Key: mName, Value: bson.NewDateTimeFromTime(time.Now())}
		})
	}
}

func UpdateWithSysinfoValidFrom(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(SysInfo_ValidFromFieldName)
		if p != "" {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

func UpdateWithSysinfoValidTo(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(SysInfo_ValidToFieldName)
		if p != "" {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

// @tpm-schematics:end-region("sys-info-field-update-section")

// @tpm-schematics:start-region("bottom-file-section")

// UpdateWithOrgInfoName No Remarks
func UpdateWithOrgInfoName(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(OrgInfo_NameFieldName)
		if p != "" {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

func UpdateWithOrgInfoInfo(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(OrgInfo_InfoFieldName)
		if p != "" {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

func UpdateWithOrgInfoCopyright(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(OrgInfo_CopyrightFieldName)
		if p != "" {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

func UpdateWithOrgInfoPennant(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(OrgInfo_PennantFieldName)
		if p != "" {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

func UpdateWithOrgInfoContacts(p []commons.Contact) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(OrgInfo_ContactsFieldName)
		if len(p) > 0 {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

func UpdateWithOrgInfoPointsOfInterest(p []commons.Poi) UpdateOption {
	return func(ud *UpdateDocument) {
		mName := fmt.Sprintf(OrgInfo_PointsOfInterestFieldName)
		if len(p) > 0 {
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		} else {
			ud.Unset().Add(func() bson.E {
				return bson.E{Key: mName, Value: ""}
			})
		}
	}
}

// @tpm-schematics:end-region("bottom-file-section")
