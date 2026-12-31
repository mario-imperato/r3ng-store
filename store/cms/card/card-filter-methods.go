package card

import (
	"fmt"
	"time"

	"github.com/mario-imperato/r3ng-store/store/commons"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// @tpm-schematics:start-region("top-file-section")
// @tpm-schematics:end-region("top-file-section")

func FilterMethodsGoInfo() string {
	i := fmt.Sprintf("tpm_morphia query filter support generated for %s package on %s", "author", time.Now().String())
	return i
}

// to be able to succesfully call this method you have to define a text index on the collection. The $text operator has some additional fields that are not supported yet.
func (ca *Criteria) AndTextSearch(ssearch string) *Criteria {
	if ssearch == "" {
		return ca
	}

	c := func() bson.E {
		const TextOperator = "$text"
		return bson.E{Key: TextOperator, Value: bson.D{{Key: "$search", Value: ssearch}}}
	}
	*ca = append(*ca, c)
	return ca
}

/*
 * filter-object-id template: oId
 */

// AndOIdEqTo No Remarks
func (ca *Criteria) AndOIdEqTo(oId bson.ObjectID) *Criteria {

	if oId == bson.NilObjectID {
		return ca
	}

	mName := fmt.Sprintf(OIdFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: oId} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndOIdIn(p []bson.ObjectID) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(OIdFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("o-id-field-filter-section")
// @tpm-schematics:end-region("o-id-field-filter-section")

/*
 * filter-string template: _bid
 */

// AndBidEqTo No Remarks
func (ca *Criteria) AndBidEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(BidFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// AndBidIsNullOrUnset No Remarks
func (ca *Criteria) AndBidIsNullOrUnset() *Criteria {

	mName := fmt.Sprintf(BidFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: nil} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndBidIn(p []string) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(BidFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("-bid-field-filter-section")
// @tpm-schematics:end-region("-bid-field-filter-section")

/*
 * filter-string template: _et
 */

// AndEtEqTo No Remarks
func (ca *Criteria) AndEtEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(EtFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// AndEtIsNullOrUnset No Remarks
func (ca *Criteria) AndEtIsNullOrUnset() *Criteria {

	mName := fmt.Sprintf(EtFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: nil} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndEtIn(p []string) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(EtFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("-et-field-filter-section")
// @tpm-schematics:end-region("-et-field-filter-section")

/*
 * filter-string template: domain
 */

// AndDomainEqTo No Remarks
func (ca *Criteria) AndDomainEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(DomainFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// AndDomainIsNullOrUnset No Remarks
func (ca *Criteria) AndDomainIsNullOrUnset() *Criteria {

	mName := fmt.Sprintf(DomainFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: nil} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndDomainIn(p []string) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(DomainFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("domain-field-filter-section")
// @tpm-schematics:end-region("domain-field-filter-section")

/*
 * filter-string template: site
 */

// AndSiteEqTo No Remarks
func (ca *Criteria) AndSiteEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(SiteFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// AndSiteIsNullOrUnset No Remarks
func (ca *Criteria) AndSiteIsNullOrUnset() *Criteria {

	mName := fmt.Sprintf(SiteFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: nil} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndSiteIn(p []string) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(SiteFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("site-field-filter-section")
// @tpm-schematics:end-region("site-field-filter-section")

/*
 * filter-string template: sys_title
 */

// AndSysTitleEqTo No Remarks
func (ca *Criteria) AndSysTitleEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(SysTitleFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// AndSysTitleIsNullOrUnset No Remarks
func (ca *Criteria) AndSysTitleIsNullOrUnset() *Criteria {

	mName := fmt.Sprintf(SysTitleFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: nil} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndSysTitleIn(p []string) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(SysTitleFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("sys-title-field-filter-section")
// @tpm-schematics:end-region("sys-title-field-filter-section")

/*
 * filter-string template: profile
 */

// AndProfileEqTo No Remarks
func (ca *Criteria) AndProfileEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(ProfileFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// AndProfileIsNullOrUnset No Remarks
func (ca *Criteria) AndProfileIsNullOrUnset() *Criteria {

	mName := fmt.Sprintf(ProfileFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: nil} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndProfileIn(p []string) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(ProfileFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("profile-field-filter-section")

// AndProfileNotEqTo No Remarks
func (ca *Criteria) AndProfileNotEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(ProfileFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$ne", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:end-region("profile-field-filter-section")

/*
 * filter-string template: ref_date
 */

// AndRefDateEqTo No Remarks
func (ca *Criteria) AndRefDateEqTo(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(RefDateFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// AndRefDateIsNullOrUnset No Remarks
func (ca *Criteria) AndRefDateIsNullOrUnset() *Criteria {

	mName := fmt.Sprintf(RefDateFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: nil} }
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndRefDateIn(p []string) *Criteria {

	if len(p) == 0 {
		return ca
	}

	mName := fmt.Sprintf(RefDateFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: bson.D{{"$in", p}}} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("ref-date-field-filter-section")
// @tpm-schematics:end-region("ref-date-field-filter-section")

/*
 * filter-bool template: with_link_card
 */

// AndWithLinkCardIs No Remarks
func (ca *Criteria) AndWithLinkCardIs(p bool) *Criteria {

	mName := fmt.Sprintf(WithLinkCardFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:start-region("with-link-card-field-filter-section")
// @tpm-schematics:end-region("with-link-card-field-filter-section")

// @tpm-schematics:start-region("bottom-file-section")

// AndEnabled filters for documents that are currently enabled: either sys_info.status is
// "enabled", or sys_info.status is "range-enabled" and the current date (yyyy-mm-dd) is in
// the [valid_from, valid_to) interval.
//
// It emits a top-level "$or" key, so don't call it twice on the same Criteria, and don't pair
// it with another method that also emits a top-level "$or": the duplicate keys would clobber
// each other. To OR it with other conditions, put them on separate Filter.Or() criteria.
func (ca *Criteria) AndEnabled(enabled bool) *Criteria {
	if !enabled {
		return ca
	}

	c := func() bson.E {
		return commons.AndSysInfoEnabled(SysInfoFieldName)
	}
	*ca = append(*ca, c)
	return ca
}

func (ca *Criteria) AndGroupsContains(p string) *Criteria {

	if p == "" {
		return ca
	}

	mName := fmt.Sprintf(GroupsFieldName)
	c := func() bson.E { return bson.E{Key: mName, Value: p} }
	*ca = append(*ca, c)
	return ca
}

// @tpm-schematics:end-region("bottom-file-section")
