package mqtt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"smart-pc-yandex-skill/internal/domain/state"
	"time"

	mqttMessage "github.com/MaxRomanov007/smart-pc-go-lib/domain/models/mqtt-message"
)

type Status struct {
	Status string `json:"status"`
}

func (c *Connection) GetUserPcState(ctx context.Context, uid, pcID string) (state.PcState, error) {
	const op = "mqtt.queries.GetUserPcState"

	enabled, err := c.GetUserPcEnabled(ctx, uid, pcID)
	if err != nil {
		return state.PcState{}, fmt.Errorf("%s: failed to get enabled state: %w", op, err)
	}

	if !enabled {
		return state.PcState{
			Enabled: false,
			Volume:  new(state.VolumeState),
		}, nil
	}

	stateData, err := c.FetchRetained(ctx, c.userPcTopic(uid, pcID, "state"))
	if err != nil {
		return state.PcState{}, fmt.Errorf("%s: failed to fetch state: %w", op, err)
	}

	var pcStateMessage mqttMessage.Message[state.PcState]
	if err := json.Unmarshal(stateData, &pcStateMessage); err != nil {
		return state.PcState{}, fmt.Errorf("%s: failed to unmarshal state: %w", op, err)
	}

	pcState := pcStateMessage.Data
	pcState.Enabled = enabled

	return pcState, nil
}

func (c *Connection) GetUserPcEnabled(ctx context.Context, uid, pcID string) (bool, error) {
	const op = "mqtt.queries.GetUserPcEnabled"

	tCtx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()

	statusData, err := c.FetchRetained(tCtx, c.userPcTopic(uid, pcID, "status"))
	if errors.Is(err, context.DeadlineExceeded) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("%s: failed to fetch status: %w", op, err)
	}

	var statusMessage mqttMessage.Message[Status]
	if err := json.Unmarshal(statusData, &statusMessage); err != nil {
		return false, fmt.Errorf("%s: failed to unmarshal status: %w", op, err)
	}

	return statusMessage.Data.Status == "online", nil
}
