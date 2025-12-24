// database/mongodb.go
package database

import (
	"context"
	"time"

	"dataManage/src/logger"
	"dataManage/src/model"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDBService MongoDB服务
type MongoDBService struct {
	client     *mongo.Client
	collection *mongo.Collection
	logger     *logger.Logger
}

func (m *MongoDBService) GetClient() *mongo.Client {
	return m.client
}

// NewMongoDBService 创建新的MongoDB服务
func NewMongoDBService(mongoURI, databaseName, collectionName string, logger *logger.Logger) (*MongoDBService, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, err
	}

	// 测试连接
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, err
	}

	collection := client.Database(databaseName).Collection(collectionName)

	service := &MongoDBService{
		client:     client,
		collection: collection,
		logger:     logger,
	}

	logger.Info("MongoDB连接建立成功")

	return service, nil
}

// CreateData 创建数据
func (m *MongoDBService) CreateData(data *model.DataModel) (*model.DataModel, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := m.collection.InsertOne(ctx, data)
	if err != nil {
		m.logger.Error("创建数据失败: " + err.Error())
		return nil, err
	}

	data.ID = result.InsertedID.(string)
	m.logger.Info("数据创建成功: " + data.ID)

	return data, nil
}

// GetData 获取数据
func (m *MongoDBService) GetData(id string) (*model.DataModel, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var result model.DataModel
	err := m.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			m.logger.Warn("数据不存在: " + id)
			return nil, model.ErrNotFound
		}
		m.logger.Error("获取数据失败: " + err.Error())
		return nil, err
	}

	m.logger.Info("数据获取成功: " + id)

	return &result, nil
}

// UpdateData 更新数据
func (m *MongoDBService) UpdateData(data *model.DataModel) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": data.ID}
	update := bson.M{"$set": data}

	result, err := m.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		m.logger.Error("更新数据失败: " + err.Error())
		return err
	}

	if result.MatchedCount == 0 {
		m.logger.Warn("尝试更新不存在的数据: " + data.ID)
		return model.ErrNotFound
	}

	m.logger.Info("数据更新成功: " + data.ID)

	return nil
}

// DeleteData 删除数据
func (m *MongoDBService) DeleteData(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := m.collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		m.logger.Error("删除数据失败: " + err.Error())
		return err
	}

	if result.DeletedCount == 0 {
		m.logger.Warn("尝试删除不存在的数据: " + id)
		return model.ErrNotFound
	}

	m.logger.Info("数据删除成功: " + id)

	return nil
}

// Close 关闭MongoDB连接
func (m *MongoDBService) Close() {
	if m.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		m.client.Disconnect(ctx)
		m.logger.Info("MongoDB连接已关闭")
	}
}
