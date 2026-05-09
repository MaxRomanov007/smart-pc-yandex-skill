package devices

import (
	"log/slog"
	"net/http"
	"smart-pc-yandex-skill/internal/domain/yandex"
	"smart-pc-yandex-skill/internal/http-server/middlewares/auth"
	yaReqID "smart-pc-yandex-skill/internal/http-server/middlewares/ya-req-id"

	"github.com/MaxRomanov007/smart-pc-go-lib/domain/models"
	"github.com/MaxRomanov007/smart-pc-go-lib/logger/sl"
	"github.com/go-chi/render"
)

type PcsGetter interface {
	GetPcs(r *http.Request, uid string) ([]models.Pc, error)
}

func New(log *slog.Logger, getter PcsGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "http-server.handlers.pcs.id.get-pc"
		log := log.With(sl.Op(op), sl.ReqID(r))

		uid, _ := auth.GetUserInfo(r)
		reqID := yaReqID.FromRequest(r)

		pcs, err := getter.GetPcs(r, uid)
		if err != nil {
			log.Error("failed to get pcs", sl.Err(err))
			render.Status(r, http.StatusInternalServerError)
			return
		}

		devices := make([]yandex.Device, len(pcs))
		for i, pc := range pcs {
			capabilities := make([]yandex.DeviceCapability, 3, 4)
			capabilities[0] = yandex.DeviceCapability{
				Type:        "devices.capabilities.range",
				Retrievable: true,
				Parameters: map[string]any{
					"instance":      "volume",
					"random_access": true,
					"unit":          "unit.percent",
					"range": map[string]any{
						"min":       0,
						"max":       100,
						"precision": 1,
					},
				},
			}
			capabilities[1] = yandex.DeviceCapability{
				Type:        "devices.capabilities.toggle",
				Retrievable: true,
				Parameters: map[string]any{
					"instance": "mute",
				},
			}
			capabilities[2] = yandex.DeviceCapability{
				Type:        "devices.capabilities.toggle",
				Retrievable: true,
				Parameters: map[string]any{
					"instance": "pause",
				},
			}

			if pc.CanPowerOn {
				capabilities = append(capabilities, yandex.DeviceCapability{
					Type:        "devices.capabilities.on_off",
					Retrievable: true,
				})
			}

			devices[i] = yandex.Device{
				ID:           pc.ID.String(),
				Name:         pc.Name,
				StatusInfo:   yandex.DeviceStatusInfo{},
				Description:  pc.Description,
				Room:         "",
				Type:         "devices.types.other",
				CustomData:   nil,
				Capabilities: capabilities,
				Properties:   nil,
			}
		}

		render.JSON(w, r, yandex.Response{
			RequestID: reqID,
			Payload: yandex.DevicesPayload{
				UserID:  uid,
				Devices: devices,
			},
		})
	}
}
