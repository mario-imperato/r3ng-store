package card

import (
	"context"
	"errors"
	"time"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/util"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func UpdateByPk(collection *mongo.Collection, domain, site, bid string, mustFind bool, updateOpts ...UpdateOption) (bool, error) {
	const semLogContext = semLogPackageContext + "update-by-pk"

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	f := Filter{}
	f.Or().AndEtEqTo(EntityType).AndDomainEqTo(domain).AndSiteEqTo(site).AndBidEqTo(bid)
	fd := f.Build()

	updateDoc := GetUpdateDocumentFromOptions(updateOpts...)
	ud := updateDoc.Build()
	log.Trace().Str("filter", util.MustToExtendedJsonString(fd, false, false)).Msg(semLogContext)
	resp, err := collection.UpdateOne(ctx, fd, ud, options.UpdateOne())
	if err == nil && resp.MatchedCount != 1 && mustFind {
		err = errors.New("not found")
		log.Error().Err(err).Interface("resp", resp).Msg(semLogContext)
	}

	if err != nil {
		log.Error().Err(err).Msg(semLogContext)
		return false, err
	}

	return true, nil
}
