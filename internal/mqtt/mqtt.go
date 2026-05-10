package mqtt

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"smart-pc-yandex-skill/internal/config"
	topicRouter "smart-pc-yandex-skill/internal/lib/mqtt/topic-router"

	"github.com/MaxRomanov007/smart-pc-go-lib/logger/sl"
	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/paho"
)

type Connection struct {
	cm     *autopaho.ConnectionManager
	log    *slog.Logger
	router *topicRouter.TopicRouter
}

func New(
	ctx context.Context,
	log *slog.Logger,
	cfg config.MQTT,
) (*Connection, error) {
	const op = "mqtt.New"

	u, err := url.Parse(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to parse mqtt url: %w", op, err)
	}

	router := topicRouter.NewTopicRouter()

	cliCfg := autopaho.ClientConfig{
		ServerUrls:                    []*url.URL{u},
		KeepAlive:                     cfg.KeepAlive,
		CleanStartOnInitialConnection: false,
		SessionExpiryInterval:         cfg.SessionExpiryInterval,
		ReconnectBackoff:              autopaho.NewConstantBackoff(cfg.ReconnectInterval),
		OnConnectionUp: func(cm *autopaho.ConnectionManager, connAck *paho.Connack) {
			log.Info("mqtt connection up")

			if len(router.Topics()) == 0 {
				return
			}

			subs := make([]paho.SubscribeOptions, 0)
			for _, topic := range router.Topics() {
				subs = append(subs, paho.SubscribeOptions{Topic: topic, QoS: 1})
			}
			if _, err := cm.Subscribe(ctx, &paho.Subscribe{Subscriptions: subs}); err != nil {
				log.Error("failed to subscribe to topics", sl.Err(err))
			}
		},
		OnConnectError: func(err error) {
			log.Error("failed to connect to mqtt server", sl.Err(err))
		},
		ClientConfig: paho.ClientConfig{
			ClientID: cfg.ClientID,
			Router:   router,
			OnClientError: func(err error) {
				log.Error("mqtt client error", sl.Err(err))
			},
			OnServerDisconnect: func(d *paho.Disconnect) {
				log.Error("mqtt disconnected by server", slog.Int("reason", int(d.ReasonCode)))
			},
		},
	}

	cm, err := autopaho.NewConnection(ctx, cliCfg)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to create connection: %w", op, err)
	}

	return &Connection{cm: cm, log: log, router: router}, nil
}

func (c *Connection) Done() <-chan struct{} {
	return c.cm.Done()
}

func (c *Connection) FetchRetained(
	ctx context.Context,
	topic string,
) ([]byte, error) {
	const op = "mqtt.FetchRetained"

	resultCh := make(chan []byte, 1)

	handlerID := c.router.AddHandler(topic, func(pub *paho.Publish) {
		select {
		case resultCh <- pub.Payload:
		default:
		}
	})
	defer c.router.RemoveHandler(topic, handlerID)

	if _, err := c.cm.Subscribe(ctx, &paho.Subscribe{
		Subscriptions: []paho.SubscribeOptions{
			{Topic: topic, QoS: 1},
		},
	}); err != nil {
		return nil, fmt.Errorf("%s: subscribe: %w", op, err)
	}
	defer func() {
		if !c.router.HasHandlers(topic) {
			c.cm.Unsubscribe(ctx, &paho.Unsubscribe{Topics: []string{topic}})
		}
	}()

	select {
	case payload := <-resultCh:
		return payload, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("%s: %w", op, ctx.Err())
	}
}

func (c *Connection) userPcTopic(uid, pcID, topic string) string {
	return fmt.Sprintf("users/%s/pcs/%s/%s", uid, pcID, topic)
}
