package fileset

import (
	"context"
	"errors"

	"github.com/GPA-Gruppo-Progetti-Avanzati-SRL/tpm-mongo-common/util"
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
