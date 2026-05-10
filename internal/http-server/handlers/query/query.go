package query

import (
	"context"
	"log/slog"
	"net/http"
	"smart-pc-yandex-skill/internal/domain/state"
	"smart-pc-yandex-skill/internal/domain/yandex"
	"smart-pc-yandex-skill/internal/http-server/middlewares/auth"
	yaReqID "smart-pc-yandex-skill/internal/http-server/middlewares/ya-req-id"

	"github.com/MaxRomanov007/smart-pc-go-lib/logger/sl"
	"github.com/go-chi/render"
)

type Request struct {
	Devices []struct {
		ID         string            `json:"id"`
		CustomData yandex.CustomData `json:"custom_data"`
	} `json:"devices"`
}

type StateGetter interface {
	GetUserPcState(ctx context.Context, uid, pcID string) (state.PcState, error)
}

func New(log *slog.Logger, getter StateGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "http-server.handlers.query"
		log := log.With(sl.Op(op), sl.ReqID(r))

		uid, _ := auth.GetUserInfo(r)

		var req Request
		if err := render.DecodeJSON(r.Body, &req); err != nil {
			log.Error("failed to decode json", sl.Err(err))
			render.Status(r, http.StatusInternalServerError)
			return
		}

		devices := make([]yandex.Device, len(req.Devices))
		for i, d := range req.Devices {
			devices[i].ID = d.ID

			pcState, err := getter.GetUserPcState(r.Context(), uid, d.ID)
			if err != nil {
				log.Error("failed to get state of pc", slog.String("id", d.ID), sl.Err(err))
				devices[i].ErrorCode = yandex.InternalErrorDeviceCode
				devices[i].ErrorMessage = "failed to get state of pc"
				continue
			}

			capabilities := make([]yandex.DeviceCapability, 2, 3)
			capabilities[0] = yandex.DeviceCapability{
				Type: yandex.DeviceCapabilityTypeRange,
				State: yandex.CapabilityState{
					Instance: yandex.CapabilityInstanceVolume,
					Value:    pcState.Volume.Current,
				},
			}
			capabilities[1] = yandex.DeviceCapability{
				Type: yandex.DeviceCapabilityTypeToggle,
				State: yandex.CapabilityState{
					Instance: yandex.CapabilityInstanceMute,
					Value:    pcState.Volume.Muted,
				},
			}

			if d.CustomData.CanPowerOn {
				capabilities = append(capabilities, yandex.DeviceCapability{
					Type: yandex.DeviceCapabilityTypeOfOff,
					State: yandex.CapabilityState{
						Instance: yandex.CapabilityInstanceOn,
						Value:    pcState.Enabled,
					},
				})
			}

			devices[i].Capabilities = capabilities
		}

		reqID := yaReqID.FromRequest(r)
		render.JSON(w, r, yandex.Response{
			RequestID: reqID,
			Payload: yandex.DevicesPayload{
				Devices: devices,
			},
		})
	}
}
