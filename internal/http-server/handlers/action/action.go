package action

import (
	"context"
	"log/slog"
	"net/http"
	"smart-pc-yandex-skill/internal/domain/yandex"
	"smart-pc-yandex-skill/internal/http-server/middlewares/auth"

	"github.com/MaxRomanov007/smart-pc-go-lib/logger/sl"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
)

type Request struct {
	Payload struct {
		Devices []yandex.Device `json:"devices"`
	} `json:"payload"`
}

type CommandExecutor interface {
	PowerOnUserPc(ctx context.Context, uid, pcID string) error
	PowerOffUserPc(ctx context.Context, uid, pcID string) error
	SetUserPcVolume(ctx context.Context, uid, pcID string, volume int) error
	PauseUserPc(ctx context.Context, uid, pcID string) error
	MuteUserPc(ctx context.Context, uid, pcID string) error
	UnmuteUserPc(ctx context.Context, uid, pcID string) error
}

type StatusChecker interface {
	GetUserPcEnabled(ctx context.Context, uid, pcID string) (bool, error)
}

func New(log *slog.Logger, executor CommandExecutor, checker StatusChecker) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "http-server.handlers.action"
		log := log.With(sl.Op(op), sl.ReqID(r))

		uid, _ := auth.GetUserInfo(r)

		var req Request
		if err := render.DecodeJSON(r.Body, &req); err != nil {
			log.Error("failed to decode json", sl.Err(err))
			render.Status(r, http.StatusInternalServerError)
			return
		}

		devices := make([]yandex.Device, len(req.Payload.Devices))
		for i, device := range req.Payload.Devices {
			log := log.With(slog.String("device_id", device.ID))
			devices[i].ID = device.ID

			deviceEnabled, err := checker.GetUserPcEnabled(r.Context(), uid, device.ID)
			if err != nil {
				log.Error("failed to get user pc enabled", sl.Err(err))
				(&devices[i].ActionResult).InternalError("failed to check if user pc is enabled")
				continue
			}

			capabilities := make([]yandex.DeviceCapability, len(device.Capabilities))
			for j, capability := range device.Capabilities {
				log := log.With(slog.String("instance", capability.State.Instance))
				capabilities[j].Type = capability.Type
				capabilities[j].State.Instance = capability.State.Instance

				ar := &capabilities[j].State.ActionResult

				if !deviceEnabled && capability.State.Instance != yandex.CapabilityInstanceOn {
					ar.DeviceOff()
					continue
				}

				switch capability.State.Instance {
				case yandex.CapabilityInstanceOn:
					enable, ok := capability.State.Value.(bool)
					if !ok {
						log.Warn(
							"capability state value is not bool",
						)
						ar.InternalError("value is not a boolean")
						continue
					}

					if enable {
						if err := executor.PowerOnUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to power on user pc",
								sl.Err(err),
							)
							ar.InternalError("failed to power on user pc")
							continue
						}
					} else {
						if !deviceEnabled {
							ar.DeviceOff()
							continue
						}
						if err := executor.PowerOffUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to power off user pc",
								sl.Err(err),
							)
							ar.InternalError("failed to power off user pc")
							continue
						}
					}

					capabilities[j].State.ActionResult.Status = yandex.DoneStatusCode
					continue
				case yandex.CapabilityInstanceVolume:
					volume, ok := capability.State.Value.(float64)
					if !ok {
						log.Warn(
							"capability state value is not number",
						)
						ar.InternalError("value is not a number")
						continue
					}

					if err := executor.SetUserPcVolume(
						r.Context(),
						uid,
						device.ID,
						int(volume),
					); err != nil {
						log.Error(
							"failed to set user pc volume",
							sl.Err(err),
						)
						ar.InternalError("failed to set user pc volume")
						continue
					}

					capabilities[j].State.ActionResult.Status = yandex.DoneStatusCode
					continue
				case yandex.CapabilityInstancePause:
					if err := executor.PauseUserPc(r.Context(), uid, device.ID); err != nil {
						log.Error(
							"failed to pause user pc",
							sl.Err(err),
						)
						ar.InternalError("failed to pause user pc")
						continue
					}

					capabilities[j].State.ActionResult.Status = yandex.DoneStatusCode
					continue
				case yandex.CapabilityInstanceMute:
					muted, ok := capability.State.Value.(bool)
					if !ok {
						log.Warn(
							"capability state value is not bool",
						)
						ar.InternalError("value is not a boolean")
						continue
					}

					if muted {
						if err := executor.MuteUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to mute user pc",
								sl.Err(err),
							)
							ar.InternalError("failed to mute user pc")
							continue
						}
					} else {
						if err := executor.UnmuteUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to unmute user pc",
								sl.Err(err),
							)
							ar.InternalError("failed to unmute user pc")
							continue
						}
					}

					ar.Done()
					continue
				}
			}

			devices[i].Capabilities = capabilities
		}

		render.JSON(w, r, yandex.Response{
			RequestID: middleware.GetReqID(r.Context()),
			Payload: yandex.DevicesPayload{
				Devices: devices,
			},
		})
	}
}
