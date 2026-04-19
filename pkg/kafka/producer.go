package kafka

import (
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
	p.logger.Infow("kafka send attempt",
		"topic", topic,
		"size", len(payload),
	)

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.ByteEncoder(payload),
	}

	_, _, err := p.producer.SendMessage(msg)
	if err != nil {
		p.logger.Errorw("kafka send failed",
			"topic", topic,
			"error", err,
		)
		return err
	}

	p.logger.Infow("kafka message sent",
		"topic", topic,
	)

	return nil
}

func (p *Producer) Close() error {
	return p.producer.Close()
}
