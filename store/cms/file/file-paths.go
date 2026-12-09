package file

// This file contains the paths to the field in the generated entity.
// A path is a string with all the identifiers from the root document to the single leaves.
// In case of maps and arrays place holder for the key (%s) or the index %d have been provided.

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

const (
	OIdFieldName                   = "_id"
	DescrFieldName                 = "descr"
	RoleFieldName                  = "role"
	BidRefFieldName                = "bid_ref"
	BidRef_BidFieldName            = "bid_ref.bid"
	BidRef_EtFieldName             = "bid_ref.et"
	BidRef_TextFieldName           = "bid_ref.text"
	MetadataFieldName              = "metadata"
	InfoFieldName                  = "info"
	Info_CtFieldName               = "info.ct"
	Info_WdFieldName               = "info.wd"
	Info_HtFieldName               = "info.ht"
	Info_BucketKeyFieldName        = "info.bucket_key"
	Info_BucketKey_BucketFieldName = "info.bucket_key.bucket"
	Info_BucketKey_KeyFieldName    = "info.bucket_key.key"
	Info_BucketKey_CTypeFieldName  = "info.bucket_key.c_type"
	Info_BucketKey_ATypeFieldName  = "info.bucket_key.a_type"
	Info_UrlFieldName              = "info.url"
	Info_RoleFieldName             = "info.role"
	Info_FileIdFieldName           = "info.file_id"
	SysInfoFieldName               = "sys_info"
	SysInfo_StatusFieldName        = "sys_info.status"
	SysInfo_CreatedAtFieldName     = "sys_info.created_at"
	SysInfo_ModifiedAtFieldName    = "sys_info.modified_at"
)

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
