package mqtt

import (
	"context"
	"encoding/json"
	"fmt"
	"smart-pc-yandex-skill/internal/domain/state"

	mqttMessage "github.com/MaxRomanov007/smart-pc-go-lib/domain/models/mqtt-message"
)

type Status struct {
	Status string `json:"status"`
}

func (c *Connection) GetUserPcState(ctx context.Context, uid, pcID string) (state.PcState, error) {
	const op = "mqtt.queries.GetUserPcState"

	stateData, err := c.FetchRetained(ctx, c.userPcTopic(uid, pcID, "state"))
	if err != nil {
		return state.PcState{}, fmt.Errorf("%s: failed to fetch state: %w", op, err)
	}

	var pcStateMessage mqttMessage.Message[state.PcState]
	if err := json.Unmarshal(stateData, &pcStateMessage); err != nil {
		return state.PcState{}, fmt.Errorf("%s: failed to unmarshal state: %w", op, err)
	}

	statusData, err := c.FetchRetained(ctx, c.userPcTopic(uid, pcID, "status"))
	if err != nil {
		return state.PcState{}, fmt.Errorf("%s: failed to fetch status: %w", op, err)
	}

	var statusMessage mqttMessage.Message[Status]
	if err := json.Unmarshal(statusData, &statusMessage); err != nil {
		return state.PcState{}, fmt.Errorf("%s: failed to unmarshal status: %w", op, err)
	}

	pcState := pcStateMessage.Data
	pcState.Enabled = statusMessage.Data.Status == "online"

	return pcState, nil
}
