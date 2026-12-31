package fileset

import (
	"context"
	"errors"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/util"
	"github.com/mario-imperato/r3ng-store/store/commons"
	"github.com/rs/zerolog/log"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func MarkSysinfoStatus(coll *mongo.Collection, id bson.ObjectID, st string) error {
	const semLogContext = semLogPackageContext + "mark-as-deleteable"

	filter := Filter{}
	filter.Or().AndOIdEqTo(id)
	fd := filter.Build()

	upd := GetUpdateDocumentFromOptions(UpdateWithStatus(st))
	ud := upd.Build()
	log.Trace().Str("filter", util.MustToExtendedJsonString(fd, false, false)).Str("update", util.MustToExtendedJsonString(ud, false, false))

	ures, err := coll.UpdateOne(context.Background(), fd, ud)
	if err != nil {
		return err
	}

	if ures.MatchedCount != 1 {
		err = errors.New("failed to mark as-deleted: multiple rows matched")
		return err
	}

	return nil
}

func MarkStatusFilesetIn(coll *mongo.Collection, fileRefs commons.FileRefs, st string) error {
	const semLogContext = semLogPackageContext + "mark-files-status"

	fsids := fileRefs.DistinctFileSetIds()
	for _, fsid := range fsids {
		oid, err := bson.ObjectIDFromHex(fsid)
		if err == nil {
			err = MarkSysinfoStatus(coll, oid, st)
			if err != nil {
				log.Error().Err(err).Msg(semLogContext)
				return err
			}
		} else {
			log.Error().Err(err).Msg(semLogContext)
		}
	}

	log.Info().Int("num-dels", len(fsids)).Msg(semLogContext)
	return nil
}
