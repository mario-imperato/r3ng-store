package fileset

import (
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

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
	DefaultMode UnsetMode
	OId         UnsetMode
	Caption     UnsetMode
	Role        UnsetMode
	Metadata    UnsetMode
	Variants    UnsetMode
	SysInfo     UnsetMode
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
func WithCaptionUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Caption = m
	}
}
func WithRoleUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Role = m
	}
}
func WithMetadataUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Metadata = m
	}
}
func WithVariantsUnsetMode(m UnsetMode) UnsetOption {
	return func(uopt *UnsetOptions) {
		uopt.Variants = m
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
func GetUpdateDocument(obj *FileSet, opts ...UnsetOption) UpdateDocument {

	uo := &UnsetOptions{DefaultMode: KeepCurrent}
	for _, o := range opts {
		o(uo)
	}

	ud := UpdateDocument{}
	ud.setOrUnsetCaption(obj.Caption, uo.ResolveUnsetMode(uo.Caption))
	ud.setOrUnsetRole(obj.Role, uo.ResolveUnsetMode(uo.Role))
	ud.setOrUnsetMetadata(obj.Metadata, uo.ResolveUnsetMode(uo.Metadata))
	ud.setOrUnsetVariants(obj.Variants, uo.ResolveUnsetMode(uo.Variants))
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

// SetCaption No Remarks
func (ud *UpdateDocument) SetCaption(p string) *UpdateDocument {
	mName := fmt.Sprintf(CaptionFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetCaption No Remarks
func (ud *UpdateDocument) UnsetCaption() *UpdateDocument {
	mName := fmt.Sprintf(CaptionFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetCaption No Remarks
func (ud *UpdateDocument) setOrUnsetCaption(p string, um UnsetMode) {
	if p != "" {
		ud.SetCaption(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetCaption()
		case SetData2Default:
			ud.UnsetCaption()
		}
	}
}

func UpdateWithCaption(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetCaption(p)
		} else {
			ud.UnsetCaption()
		}
	}
}

// @tpm-schematics:start-region("caption-field-update-section")
// @tpm-schematics:end-region("caption-field-update-section")

// SetRole No Remarks
func (ud *UpdateDocument) SetRole(p string) *UpdateDocument {
	mName := fmt.Sprintf(RoleFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetRole No Remarks
func (ud *UpdateDocument) UnsetRole() *UpdateDocument {
	mName := fmt.Sprintf(RoleFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetRole No Remarks
func (ud *UpdateDocument) setOrUnsetRole(p string, um UnsetMode) {
	if p != "" {
		ud.SetRole(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetRole()
		case SetData2Default:
			ud.UnsetRole()
		}
	}
}

func UpdateWithRole(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			ud.SetRole(p)
		} else {
			ud.UnsetRole()
		}
	}
}

// @tpm-schematics:start-region("role-field-update-section")
// @tpm-schematics:end-region("role-field-update-section")

// SetMetadata No Remarks
func (ud *UpdateDocument) SetMetadata(p bson.M) *UpdateDocument {
	mName := fmt.Sprintf(MetadataFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetMetadata No Remarks
func (ud *UpdateDocument) UnsetMetadata() *UpdateDocument {
	mName := fmt.Sprintf(MetadataFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetMetadata No Remarks
func (ud *UpdateDocument) setOrUnsetMetadata(p bson.M, um UnsetMode) {
	if len(p) != 0 {
		ud.SetMetadata(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetMetadata()
		case SetData2Default:
			ud.UnsetMetadata()
		}
	}
}

func UpdateWithMetadata(p bson.M) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) != 0 {
			ud.SetMetadata(p)
		} else {
			ud.UnsetMetadata()
		}
	}
}

// @tpm-schematics:start-region("metadata-field-update-section")
// @tpm-schematics:end-region("metadata-field-update-section")

// SetVariants No Remarks
func (ud *UpdateDocument) SetVariants(p []commons.FileInfo) *UpdateDocument {
	mName := fmt.Sprintf(VariantsFieldName)
	ud.Set().Add(func() bson.E {
		return bson.E{Key: mName, Value: p}
	})
	return ud
}

// UnsetVariants No Remarks
func (ud *UpdateDocument) UnsetVariants() *UpdateDocument {
	mName := fmt.Sprintf(VariantsFieldName)
	ud.Unset().Add(func() bson.E {
		return bson.E{Key: mName, Value: ""}
	})
	return ud
}

// setOrUnsetVariants No Remarks - here2
func (ud *UpdateDocument) setOrUnsetVariants(p []commons.FileInfo, um UnsetMode) {
	if len(p) > 0 {
		ud.SetVariants(p)
	} else {
		switch um {
		case KeepCurrent:
		case UnsetData:
			ud.UnsetVariants()
		case SetData2Default:
			ud.UnsetVariants()
		}
	}
}

func UpdateWithVariants(p []commons.FileInfo) UpdateOption {
	return func(ud *UpdateDocument) {
		if len(p) > 0 {
			ud.SetVariants(p)
		} else {
			ud.UnsetVariants()
		}
	}
}

// @tpm-schematics:start-region("variants-field-update-section")
// @tpm-schematics:end-region("variants-field-update-section")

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

func UpdateWithStatus(p string) UpdateOption {
	return func(ud *UpdateDocument) {
		if p != "" {
			mName := fmt.Sprintf(SysInfo_StatusFieldName)
			ud.Set().Add(func() bson.E {
				return bson.E{Key: mName, Value: p}
			})
		}
	}
}

// @tpm-schematics:end-region("sys-info-field-update-section")

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
