package amqpclient

import (
	"boilerplate-go/shared/config"
	"boilerplate-go/shared/infrastructure/logger"
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type AMQPManager struct {
	config   *config.Config
	log      logger.Logger
	conn     *amqp091.Connection
	connLock sync.Mutex
}

func NewAMQPManager(log logger.Logger, cfg *config.Config) *AMQPManager {
	manager := &AMQPManager{
		config: cfg,
		log:    log,
	}
	manager.connect()
	go manager.reconnectLoop()
	return manager
}

func (m *AMQPManager) connect() error {
	m.connLock.Lock()
	defer m.connLock.Unlock()

	if m.conn != nil {
		return nil
	}
	m.log.Debug(context.TODO(), "Connecting to RabbitMQ...", m.log.Any("conn", m.conn))

	conn, err := amqp091.Dial(fmt.Sprintf("amqp://%s:%s@%s:%d/",
		m.config.MessageBroker.RabbitMQ.Username,
		m.config.MessageBroker.RabbitMQ.Password,
		m.config.MessageBroker.RabbitMQ.Address,
		m.config.MessageBroker.RabbitMQ.Port))
	if err != nil {
		m.log.Error(context.TODO(), "Failed to connect to RabbitMQ", err)
		return err
	}

	m.conn = conn
	return nil
}

func (m *AMQPManager) reconnectLoop() {
	for {
		reason, ok := <-m.conn.NotifyClose(make(chan *amqp091.Error))
		if !ok {
			break
		}
		m.log.Info(context.TODO(), "AMQP connection closed", m.log.Any("reason", reason))
		m.conn = nil
		for {
			err := m.connect()
			if err == nil {
				m.log.Info(context.TODO(), "AMQP reconnected")
				break
			}
			time.Sleep(5 * time.Second)
		}
	}
}

func (m *AMQPManager) GetChannel() (*amqp091.Channel, error) {
	if m.conn == nil {
		if err := m.connect(); err != nil {
			return nil, err
		}
	}

	ch, err := m.conn.Channel()
	if err != nil {
		return nil, err
	}

	err = ch.ExchangeDeclare(
		m.config.MessageBroker.Config.ExchangeName,
		m.config.MessageBroker.Config.ExchangeType,
		m.config.MessageBroker.Config.Durable,
		m.config.MessageBroker.Config.AutoDelete,
		m.config.MessageBroker.Config.Internal,
		m.config.MessageBroker.Config.NoWait,
		nil,
	)
	if err != nil {
		m.log.Error(context.TODO(), "Failed to declare exchange", err)
		ch.Close()
		return nil, err
	}

	return ch, nil
}

func (m *AMQPManager) Close() {
	if m.conn != nil {
		m.conn.Close()
	}
}
