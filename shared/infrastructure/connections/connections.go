package connections

import (
	"boilerplate-go/shared/config"
	"boilerplate-go/shared/infrastructure/database/mongodb"
	"boilerplate-go/shared/infrastructure/database/mysql"
	"boilerplate-go/shared/infrastructure/logger"
	"boilerplate-go/shared/infrastructure/messaging/amqpclient"
	"context"
)

type Connections struct {
	ShipmentMongoDB  *mongodb.MongoDB
	IncentiveMySqlDb *mysql.Mysql
	Amqp             *amqpclient.AMQPManager
}

func NewConnections(ctx context.Context, cfg *config.Config, log logger.Logger) (*Connections, error) {
	mongoClient, err := mongodb.NewMongoDB(cfg, log)
	if err != nil {
		log.Error(ctx, "Connection MongoDb", err)
		return nil, err
	}
	log.Info(ctx, "Connection", log.Any("MongoDb", "Success"))

	amqpClient := amqpclient.NewAMQPManager(log, cfg)

	mySqlClient := mysql.NewMySQL(cfg, log)

	return &Connections{
		ShipmentMongoDB:  mongoClient,
		IncentiveMySqlDb: mySqlClient,
		Amqp:             amqpClient,
	}, nil
}

func (c *Connections) Close(ctx context.Context, log logger.Logger) {
	if c.ShipmentMongoDB != nil {
		if err := c.ShipmentMongoDB.Client.Disconnect(ctx); err != nil {
			log.Error(ctx, "Failed to disconnect from MongoDB: %v", err)
		}
	}
}
