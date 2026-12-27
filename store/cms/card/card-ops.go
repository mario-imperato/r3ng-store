package card

import (
	"context"

	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DeleteLinkCard(ctx context.Context, aCollection *mongo.Collection, domain, site, bid string) (int, error) {
	const SemLogContext = semLogPackageContext + "delete-link-card"

	f := Filter{}
	f.Or().AndDomainEqTo(domain).AndSiteEqTo(site).AndEtEqTo(EntityType).AndBidEqTo(LinkCardBidOfCard(bid))
	opts := options.DeleteOne()
	r, err := aCollection.DeleteOne(ctx, f.Build(), opts)
	if err != nil {
		return -1, err
	}

	return int(r.DeletedCount), nil
}

func RenewLinkCard(ctx context.Context, aCollection *mongo.Collection, crd *Card) (Card, error) {
	const SemLogContext = semLogPackageContext + "renew-link-card"

	lnkCrd := crd.LinkCard()
	f := Filter{}
	f.Or().AndDomainEqTo(crd.Domain).AndSiteEqTo(crd.Site).AndEtEqTo(EntityType).AndBidEqTo(LinkCardBidOfCard(crd.Bid))
	opts := options.Replace().SetUpsert(true)
	r, err := aCollection.ReplaceOne(ctx, f.Build(), lnkCrd, opts)
	if err != nil {
		log.Error().Err(err).Msg(SemLogContext)
		return lnkCrd, err
	}

	if r.UpsertedID != nil {
		lnkCrd.OId = r.UpsertedID.(bson.ObjectID)
	}

	return lnkCrd, nil
}
