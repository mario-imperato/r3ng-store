package commons

// @tpm-schematics:start-region("top-file-section")
import (
	"errors"

	"github.com/rs/zerolog/log"
)

type FileRefs []FileRef

// @tpm-schematics:end-region("top-file-section")

type FileRef struct {
	Caption     string `json:"caption,omitempty" bson:"caption,omitempty" yaml:"caption,omitempty"`
	Info        string `json:"info,omitempty" bson:"info,omitempty" yaml:"info,omitempty"`
	Ct          string `json:"ct,omitempty" bson:"ct,omitempty" yaml:"ct,omitempty"`
	Wd          int32  `json:"wd,omitempty" bson:"wd,omitempty" yaml:"wd,omitempty"`
	Ht          int32  `json:"ht,omitempty" bson:"ht,omitempty" yaml:"ht,omitempty"`
	Url         string `json:"url,omitempty" bson:"url,omitempty" yaml:"url,omitempty"`
	Role        string `json:"role,omitempty" bson:"role,omitempty" yaml:"role,omitempty"`
	FileSetId   string `json:"file_set_id,omitempty" bson:"file_set_id,omitempty" yaml:"file_set_id,omitempty"`
	NumVariants int32  `json:"num_variants,omitempty" bson:"num_variants,omitempty" yaml:"num_variants,omitempty"`

	// @tpm-schematics:start-region("struct-section")
	// @tpm-schematics:end-region("struct-section")
}

func (s FileRef) IsZero() bool {
	return s.Caption == "" && s.Info == "" && s.Ct == "" && s.Wd == 0 && s.Ht == 0 && s.Url == "" && s.Role == "" && s.FileSetId == "" && s.NumVariants == 0
}

// @tpm-schematics:start-region("bottom-file-section")

func (refs FileRefs) DistinctFileSetIds() []string {

	var ids []string
	for _, ref := range refs {
		if ref.FileSetId == "" {
			continue
		}

		var present bool
		if len(ids) > 0 {
			for _, id := range ids {
				if id == ref.FileSetId {
					present = true
				}
			}
		}

		if !present {
			ids = append(ids, ref.FileSetId)
		}
	}

	return ids
}

func (refs FileRefs) FileSetIdOfPrimaryVariant() string {

	for _, ref := range refs {
		if ref.FileSetId != "" && ref.Role == FileInfoPrimaryVariant {
			return ref.FileSetId
		}
	}

	return ""
}

func (refs FileRefs) FileSetIdByRole(role string) string {

	for _, ref := range refs {
		if ref.FileSetId != "" && ref.Role == role {
			return ref.FileSetId
		}
	}

	return ""
}

func (refs FileRefs) RemoveFileRefsByFilesetId(id string) (int, FileRefs) {
	const semLogContext = "commons-file-refs::remove-fileset-id-from-list"

	var ids FileRefs
	var deletions int
	for _, ref := range refs {
		if ref.FileSetId == "" {
			err := errors.New("reference missing file-set-id")
			log.Error().Err(err).Msg(semLogContext)
			continue
		}

		if ref.FileSetId != id {
			ids = append(ids, ref)
		} else {
			deletions++
		}
	}

	return deletions, ids
}

func (refs FileRefs) AddVariantsForRoleFromFileset(role string, sourceFileSetId string, variants []FileInfo) (string, FileRefs) {
	r2 := refs
	fileSetId := refs.FileSetIdByRole(role)
	if fileSetId != "" {
		_, r2 = r2.RemoveFileRefsByFilesetId(fileSetId)
	}

	r2 = r2.AddVariantsFromFileset(sourceFileSetId, variants)
	return fileSetId, r2
}

func (refs FileRefs) AddVariantsFromFileset(fileSetId string, other []FileInfo) FileRefs {
	const semLogContext = "commons-file-refs::add-to-list"

	if len(other) == 0 {
		return refs
	}

	var ids FileRefs
	for _, oref := range other {
		if oref.Role == "" {
			err := errors.New("reference missing role")
			log.Error().Err(err).Msg(semLogContext)
			continue
		}

		var present bool
		for _, ref := range refs {
			if ref.Role == "" {
				err := errors.New("reference missing role")
				log.Error().Err(err).Msg(semLogContext)
				continue
			}

			if ref.Role == oref.Role {
				present = true
			}
		}

		if !present {
			ids = append(ids, FileRef{
				Caption:     oref.Role,
				Info:        "",
				Ct:          oref.Ct,
				Url:         oref.Url,
				Role:        oref.Role,
				FileSetId:   fileSetId,
				NumVariants: 0,
				Wd:          oref.Wd,
				Ht:          oref.Ht,
			})
		}
	}

	ids = append(ids, refs...)
	return ids
}

// @tpm-schematics:end-region("bottom-file-section")
