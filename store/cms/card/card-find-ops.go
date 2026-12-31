package card

import (
	"context"
	"errors"
	"time"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/util"
	"github.com/mario-imperato/r3ng-store/store"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// @tpm-schematics:start-region("top-file-section")

// @tpm-schematics:end-region("top-file-section")

// FindByPk The bool returns true if the card has been found but is inherited from the domain. It is set only if the site passed is != rest.UnassignedTargetSite: that is we are working on non domain cards and have found
// a domain card.
// @tpm-schematics:start-region("find-by-pk-signature-section")
func FindByPk(collection *mongo.Collection, domain, site, bid string, mustFind bool, includeDomain bool, findOptions *options.FindOneOptionsBuilder) (*Card, bool, error) {
	// @tpm-schematics:end-region("find-by-pk-signature-section")
	const semLogContext = "card::find-by-pk"
	// @tpm-schematics:start-region("log-event-section")
	evtTraceLog := log.Trace()
	evtErrLog := log.Error()
	// @tpm-schematics:end-region("log-event-section")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	f := Filter{}
	// @tpm-schematics:start-region("filter-section")
	// customize the filtering
	f.Or().AndEtEqTo(EntityType).AndDomainEqTo(domain).AndSiteEqTo(site).AndBidEqTo(bid)
	if site != store.UnassignedTargetSite && includeDomain {
		f.Or().AndEtEqTo(EntityType).AndDomainEqTo(domain).AndSiteEqTo(store.UnassignedTargetSite).AndBidEqTo(bid)
	}
	// @tpm-schematics:end-region("filter-section")
	fd := f.Build()
	evtTraceLog = evtTraceLog.Str("filter", util.MustToExtendedJsonString(fd, false, false))

	fo := options.Find().SetLimit(2)
	cur, err := collection.Find(ctx, fd, fo)
	if err != nil {
		evtErrLog.Err(err).Msg(semLogContext)
		return nil, false, err
	}

	var domainCard Card
	for cur.Next(context.Background()) {
		dto := Card{}
		err = cur.Decode(&dto)
		if err != nil {
			return nil, false, err
		}

		if dto.Site == site {
			return &dto, false, nil
		}

		domainCard = dto
	}

	if cur.Err() != nil {
		return nil, false, cur.Err()
	}

	if domainCard.Bid == "" {
		if mustFind {
			err = errors.New("document not found")
			evtErrLog.Err(err).Msg(semLogContext)
			return nil, false, err
		}

		evtTraceLog.Msg(semLogContext + " document not found but allowed")
		return nil, false, nil
	} else {
		evtTraceLog.Msg(semLogContext + " document found")
	}

	return &domainCard, true, nil
}

func FindFirst(collection *mongo.Collection, f *Filter, findOptions *options.FindOptionsBuilder) (*Card, error) {
	const semLogContext = "card::find-first"
	fd := f.Build()
	log.Trace().Str("filter", util.MustToExtendedJsonString(fd, false, false)).Msg(semLogContext)

	cur, err := collection.Find(context.Background(), fd, findOptions)
	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return nil, err
	}

	if cur.Next(context.Background()) {
		dto := Card{}
		err = cur.Decode(&dto)
		if err != nil {
			return nil, err
		}

		return &dto, nil
	}

	return nil, nil
}

func Find(collection *mongo.Collection, f *Filter, withCount bool, findOptions *options.FindOptionsBuilder) (QueryResult, error) {
	const semLogContext = "card::find"
	fd := f.Build()
	evtTraceLog := log.Trace().Str("filter", util.MustToExtendedJsonString(fd, false, false))
	evtErrLog := log.Error().Str("filter", util.MustToExtendedJsonString(fd, false, false))
	evtTraceLog.Msg(semLogContext)

	qr := QueryResult{}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if withCount {
		countDocsOptions := options.Count()
		nr, err := collection.CountDocuments(ctx, fd, countDocsOptions)
		if err != nil {
			evtErrLog.Err(err).Msg(semLogContext)
			return qr, err
		}

		qr.Records = int(nr)
	}

	cur, err := collection.Find(ctx, fd, findOptions)
	if err != nil {
		evtErrLog.Err(err).Msg(semLogContext)
		return qr, err
	}

	for cur.Next(context.Background()) {
		dto := Card{}
		err = cur.Decode(&dto)
		if err != nil {
			return qr, err
		}

		qr.Data = append(qr.Data, dto)
	}

	if cur.Err() != nil {
		return qr, cur.Err()
	}

	return qr, nil
}

// @tpm-schematics:start-region("bottom-file-section")
// @tpm-schematics:end-region("bottom-file-section")
