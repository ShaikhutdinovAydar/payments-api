package kafka

import (
	"errors"

	"github.com/IBM/sarama"
	"go.uber.org/zap"
)

type Producer struct {
	producer sarama.SyncProducer
	logger   *zap.SugaredLogger
}

func NewProducer(brokers []string, cfg *sarama.Config, logger *zap.SugaredLogger) (*Producer, error) {
	p, err := sarama.NewSyncProducer(brokers, cfg)
	if err != nil {
		return nil, err
	}

	return &Producer{
		producer: p,
		logger:   logger,
	}, nil
}

func (p *Producer) SendRaw(topic string, payload []byte) error {
	if topic == "" {
		return errors.New("kafka topic is empty")
	}
	if len(payload) == 0 {
		return errors.New("kafka payload is empty")
	}

	p.logger.Infow("kafka send attempt",
		"topic", topic,
		"size", len(payload),
	)

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(payload),
	}

	partition, offset, err := p.producer.SendMessage(msg)
	if err != nil {
		p.logger.Errorw("kafka send failed",
			"topic", topic,
			"error", err,
		)
		return err
	}

	p.logger.Infow("kafka message sent",
		"topic", topic,
		"partition", partition,
		"offset", offset,
	)

	return nil
}

func (p *Producer) Close() error {
	return p.producer.Close()
}