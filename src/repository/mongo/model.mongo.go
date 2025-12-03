package mongodb

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type BaseDocument interface {
	SetInsertMeta()
}

type MongoCollections struct {
	Users *mongo.Collection
}

type BaseCollection struct {
	Oid       primitive.ObjectID `json:"_id,omitempty" bson:"_id,omitempty"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt *time.Time         `json:"updated_at,omitempty" bson:"updated_at"`
	DeleteAt  *time.Time         `json:"deleted_at,omitempty" bson:"deleted_at"`
}

func (b *BaseCollection) SetInsertMeta() {
	now := time.Now()
	b.Oid = primitive.NewObjectID()
	b.CreatedAt = now
}

func (b *BaseCollection) SetUpdateMeta() {
	now := time.Now()
	b.UpdatedAt = &now
}
func (b *BaseCollection) SetDeleteMeta() {
	now := time.Now()
	b.DeleteAt = &now
}
