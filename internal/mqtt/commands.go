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

	if err := c.publishCommand(ctx, uid, pcID, WakerCommandType, PowerOnCommand, nil); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) PowerOffUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.PowerOffUserPc"

	if err := c.publishCommand(ctx, uid, pcID, PcCommandType, PowerOffCommand, nil); err != nil {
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

	if err := c.publishCommand(
		ctx,
		uid,
		pcID,
		PcCommandType,
		SetVolumeCommand,
		parameter,
	); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) PauseUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.PauseUserPc"

	if err := c.publishCommand(ctx, uid, pcID, PcCommandType, PlayPauseCommand, nil); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) MuteUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.MuteUserPc"

	if err := c.publishCommand(ctx, uid, pcID, PcCommandType, MuteCommand, nil); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) UnmuteUserPc(ctx context.Context, uid, pcID string) error {
	const op = "mqtt.commands.UnmuteUserPc"

	if err := c.publishCommand(ctx, uid, pcID, PcCommandType, UnmuteCommand, nil); err != nil {
		return fmt.Errorf("%s: failed to send command: %w", op, err)
	}

	return nil
}

func (c *Connection) publishCommand(
	ctx context.Context,
	uid, pcID, messageType, command string,
	parameter []byte,
) error {
	const op = "mqtt.commands.publishCommand"

	message := commandMessage.Message{
		Type: messageType,
		Data: commandMessage.Data{
			Command:   command,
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
