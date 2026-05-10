package mqtt

import (
	"context"
	"encoding/json"
	"fmt"

	commandMessage "github.com/MaxRomanov007/smart-pc-go-lib/domain/models/command-message"
	"github.com/eclipse/paho.golang/paho"
)

const (
	WakerCommandType = "waker-command"
	PcCommandType    = "command"
)

const (
	PowerOnCommand   = "power-on"
	PowerOffCommand  = "power-off"
	SetVolumeCommand = "set-volume"
	PlayPauseCommand = "play-pause"
	MuteCommand      = "mute"
	UnmuteCommand    = "unmute"
)

func (c *Connection) PowerOnUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.PowerOnUserPc"

	message := commandMessage.Message{
		Type: WakerCommandType,
		Data: commandMessage.Data{
			Command: PowerOnCommand,
		},
	}
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("%s: failed to marshal message: %w", op, err)
	}

	if _, err := c.cm.Publish(ctx, &paho.Publish{
		QoS:     1,
		Topic:   c.userPcTopic(uid, pcID, "command"),
		Payload: data,
	}); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) PowerOffUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.PowerOffUserPc"

	message := commandMessage.Message{
		Type: PcCommandType,
		Data: commandMessage.Data{
			Command: PowerOffCommand,
		},
	}
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("%s: failed to marshal message: %w", op, err)
	}

	if _, err := c.cm.Publish(ctx, &paho.Publish{
		QoS:     1,
		Topic:   c.userPcTopic(uid, pcID, "command"),
		Payload: data,
	}); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) SetUserPcVolume(ctx context.Context, uid, pcID string, volume int) error {
	const op = "mqtt.commands.SetUserPcVolume"

	parameter, err := json.Marshal(struct {
		Volume int `json:"volume"`
	}{
		Volume: volume,
	})
	if err != nil {
		return fmt.Errorf("%s: failed to marshal parameter: %w", op, err)
	}

	message := commandMessage.Message{
		Type: PcCommandType,
		Data: commandMessage.Data{
			Command:   SetVolumeCommand,
			Parameter: parameter,
		},
	}
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("%s: failed to marshal message: %w", op, err)
	}

	if _, err := c.cm.Publish(ctx, &paho.Publish{
		QoS:     1,
		Topic:   c.userPcTopic(uid, pcID, "command"),
		Payload: data,
	}); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) PauseUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.PauseUserPc"

	message := commandMessage.Message{
		Type: PcCommandType,
		Data: commandMessage.Data{
			Command: PlayPauseCommand,
		},
	}
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("%s: failed to marshal message: %w", op, err)
	}

	if _, err := c.cm.Publish(ctx, &paho.Publish{
		QoS:     1,
		Topic:   c.userPcTopic(uid, pcID, "command"),
		Payload: data,
	}); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) MuteUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.MuteUserPc"

	message := commandMessage.Message{
		Type: PcCommandType,
		Data: commandMessage.Data{
			Command: MuteCommand,
		},
	}
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("%s: failed to marshal message: %w", op, err)
	}

	if _, err := c.cm.Publish(ctx, &paho.Publish{
		QoS:     1,
		Topic:   c.userPcTopic(uid, pcID, "command"),
		Payload: data,
	}); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) UnmuteUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.UnmuteUserPc"

	message := commandMessage.Message{
		Type: PcCommandType,
		Data: commandMessage.Data{
			Command: UnmuteCommand,
		},
	}
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("%s: failed to marshal message: %w", op, err)
	}

	if _, err := c.cm.Publish(ctx, &paho.Publish{
		QoS:     1,
		Topic:   c.userPcTopic(uid, pcID, "command"),
		Payload: data,
	}); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}
