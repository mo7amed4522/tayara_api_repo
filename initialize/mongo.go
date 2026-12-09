package initialize

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/initialize/internal"
	"github.com/mo7amed4522/tayara_api/utils"
	"github.com/pkg/errors"
	"github.com/qiniu/qmgo"
	"github.com/qiniu/qmgo/options"
	"go.mongodb.org/mongo-driver/bson"
	option "go.mongodb.org/mongo-driver/mongo/options"
)

var Mongo = new(mongo)

type (
	mongo struct{}
	Index struct {
		V                  any      `bson:"v"`                  // Index version
		Ns                 any      `bson:"ns"`                 // Namespace (database.collection)
		Key                []bson.E `bson:"key"`                // Index key fields
		Name               string   `bson:"name"`               // Index name
		ExpireAfterSeconds *int32   `bson:"expireAfterSeconds"` // TTL index expiration time in seconds
	}
)

func (m *mongo) Indexes(ctx context.Context) error {
	if err := m.removeInvalidPaymentEventTTLIndexes(ctx); err != nil {
		return err
	}

	// table name: index list column: "table name": [][]string{{"index1", "index2"}}
	indexMap := map[string][][]string{
		"payment_events": {{"type"}, {"payment_id", "at"}},
		"payment_states": {{"_id"}},
	}
	for collection, indexes := range indexMap {
		err := m.CreateIndexes(ctx, collection, indexes)
		if err != nil {
			return err
		}
	}

	paymentEvents := global.GVA_MONGO.Database.Collection("payment_events")
	if err := paymentEvents.CreateOneIndex(ctx, options.IndexModel{
		Key:          []string{"payment_id"},
		IndexOptions: option.Index().SetName("payment_id_1"),
	}); err != nil {
		return errors.Wrap(err, "failed to create payment_events payment_id index")
	}
	if err := paymentEvents.CreateOneIndex(ctx, options.IndexModel{
		Key:          []string{"at"},
		IndexOptions: option.Index().SetExpireAfterSeconds(86400).SetName("at_ttl"),
	}); err != nil {
		return errors.Wrap(err, "failed to create payment_events at TTL index")
	}
	return nil
}

func (m *mongo) Initialization() error {
	var opts []options.ClientOptions
	if global.GVA_CONFIG.Mongo.IsZap {
		opts = internal.Mongo.GetClientOptions()
	}
	ctx := context.Background()
	client, err := qmgo.Open(ctx, &qmgo.Config{
		Uri:              global.GVA_CONFIG.Mongo.Uri(),
		Coll:             global.GVA_CONFIG.Mongo.Coll,
		Database:         global.GVA_CONFIG.Mongo.Database,
		MinPoolSize:      &global.GVA_CONFIG.Mongo.MinPoolSize,
		MaxPoolSize:      &global.GVA_CONFIG.Mongo.MaxPoolSize,
		SocketTimeoutMS:  &global.GVA_CONFIG.Mongo.SocketTimeoutMs,
		ConnectTimeoutMS: &global.GVA_CONFIG.Mongo.ConnectTimeoutMs,
		Auth: &qmgo.Credential{
			Username:   global.GVA_CONFIG.Mongo.Username,
			Password:   global.GVA_CONFIG.Mongo.Password,
			AuthSource: global.GVA_CONFIG.Mongo.AuthSource,
		},
	}, opts...)
	if err != nil {
		return errors.Wrap(err, "failed to connect to mongodb database!")
	}
	global.GVA_MONGO = client
	err = m.Indexes(ctx)
	if err != nil {
		return err
	}
	return nil
}

func (m *mongo) removeInvalidPaymentEventTTLIndexes(ctx context.Context) error {
	collection, err := global.GVA_MONGO.Database.Collection("payment_events").CloneCollection()
	if err != nil {
		return errors.Wrap(err, "failed to get payment_events collection")
	}
	list, err := collection.Indexes().List(ctx)
	if err != nil {
		return errors.Wrap(err, "failed to list payment_events indexes")
	}
	var indexes []Index
	if err := list.All(ctx, &indexes); err != nil {
		return errors.Wrap(err, "failed to read payment_events indexes")
	}

	for _, index := range indexes {
		if index.ExpireAfterSeconds == nil {
			continue
		}
		if index.Name == "at_ttl" &&
			len(index.Key) == 1 &&
			index.Key[0].Key == "at" &&
			*index.ExpireAfterSeconds == 86400 {
			continue
		}
		if _, err := collection.Indexes().DropOne(ctx, index.Name); err != nil {
			return errors.Wrapf(err, "failed to drop invalid TTL index [%s]", index.Name)
		}
	}
	return nil
}

func (m *mongo) CreateIndexes(ctx context.Context, name string, indexes [][]string) error {
	collection, err := global.GVA_MONGO.Database.Collection(name).CloneCollection()
	if err != nil {
		return errors.Wrapf(err, "failed to get table object for [%s]!", name)
	}
	list, err := collection.Indexes().List(ctx)
	if err != nil {
		return errors.Wrapf(err, "failed to get index object for [%s]!", name)
	}
	var entities []Index
	err = list.All(ctx, &entities)
	if err != nil {
		return errors.Wrapf(err, "failed to get index list for [%s]!", name)
	}
	length := len(indexes)
	indexMap1 := make(map[string][]string, length)
	for i := 0; i < length; i++ {
		sort.Strings(indexes[i]) // sort the index key, when using bson.M to search, bson will automatically sort the key alphabetically
		length1 := len(indexes[i])
		keys := make([]string, 0, length1)
		for j := 0; j < length1; j++ {
			if indexes[i][j][0] == '-' {
				keys = append(keys, indexes[i][j], "-1")
				continue
			}
			keys = append(keys, indexes[i][j], "1")
		}
		key := strings.Join(keys, "_")
		_, o1 := indexMap1[key]
		if o1 {
			return errors.Errorf("index [%s] duplicated!", key)
		}
		indexMap1[key] = indexes[i]
	}
	length = len(entities)
	indexMap2 := make(map[string]map[string]string, length)
	for i := 0; i < length; i++ {
		v1, o1 := indexMap2[entities[i].Name]
		if !o1 {
			keyLength := len(entities[i].Key)
			v1 = make(map[string]string, keyLength)
			for j := 0; j < keyLength; j++ {
				v2, o2 := v1[entities[i].Key[j].Key]
				if !o2 {
					v1 = make(map[string]string)
				}
				v2 = entities[i].Key[j].Key
				v1[entities[i].Key[j].Key] = v2
				indexMap2[entities[i].Name] = v1
			}
		}
	}
	for k1, v1 := range indexMap1 {
		_, o2 := indexMap2[k1]
		if o2 {
			continue
		} // index exists
		if len(fmt.Sprintf("%s.%s.$%s", collection.Name(), name, v1)) > 127 {
			err = global.GVA_MONGO.Database.Collection(name).CreateOneIndex(ctx, options.IndexModel{
				Key:          v1,
				IndexOptions: option.Index().SetName(utils.MD5V([]byte(k1))),
			})
			if err != nil {
				return errors.Wrapf(err, "failed to create index [%s]!", k1)
			}
			return nil
		}
		err = global.GVA_MONGO.Database.Collection(name).CreateOneIndex(ctx, options.IndexModel{
			Key: v1,
		})
		if err != nil {
			return errors.Wrapf(err, "failed to create index [%s]!", k1)
		}
	}
	return nil
}
