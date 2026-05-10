package action

import (
	"context"
	"log/slog"
	"net/http"
	"smart-pc-yandex-skill/internal/domain/yandex"
	"smart-pc-yandex-skill/internal/http-server/middlewares/auth"
	yaReqID "smart-pc-yandex-skill/internal/http-server/middlewares/ya-req-id"

	"github.com/MaxRomanov007/smart-pc-go-lib/logger/sl"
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

func New(log *slog.Logger, executor CommandExecutor) http.HandlerFunc {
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
			devices[i].ID = device.ID

			log := log.With(slog.String("device_id", device.ID))
			capabilities := make([]yandex.DeviceCapability, len(device.Capabilities))
			for j, capability := range device.Capabilities {
				capabilities[j].Type = capability.Type
				capabilities[j].State.Instance = capability.State.Instance

				log := log.With(slog.String("instance", capability.State.Instance))
				switch capability.State.Instance {
				case yandex.CapabilityInstanceOn:
					enabled, ok := capability.State.Value.(bool)
					if !ok {
						log.Warn(
							"capability state value is not bool",
						)
						capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
						capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
						capabilities[j].State.ActionResult.ErrorMessage = "value is not a boolean"
						continue
					}

					if enabled {
						if err := executor.PowerOnUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to power on user pc",
								sl.Err(err),
							)
							capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
							capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
							capabilities[j].State.ActionResult.ErrorMessage = "failed to power on user pc"
							continue
						}
					} else {
						if err := executor.PowerOffUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to power off user pc",
								sl.Err(err),
							)
							capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
							capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
							capabilities[j].State.ActionResult.ErrorMessage = "failed to power off user pc"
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
						capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
						capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
						capabilities[j].State.ActionResult.ErrorMessage = "value is not a number"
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
						capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
						capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
						capabilities[j].State.ActionResult.ErrorMessage = "failed to set user pc volume"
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
						capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
						capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
						capabilities[j].State.ActionResult.ErrorMessage = "failed to pause user pc"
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
						capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
						capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
						capabilities[j].State.ActionResult.ErrorMessage = "value is not a boolean"
						continue
					}

					if muted {
						if err := executor.MuteUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to mute user pc",
								sl.Err(err),
							)
							capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
							capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
							capabilities[j].State.ActionResult.ErrorMessage = "failed to mute user pc"
							continue
						}
					} else {
						if err := executor.UnmuteUserPc(r.Context(), uid, device.ID); err != nil {
							log.Error(
								"failed to unmute user pc",
								sl.Err(err),
							)
							capabilities[j].State.ActionResult.Status = yandex.ErrorStatusCode
							capabilities[j].State.ActionResult.ErrorCode = yandex.InternalErrorDeviceCode
							capabilities[j].State.ActionResult.ErrorMessage = "failed to unmute user pc"
							continue
						}
					}

					capabilities[j].State.ActionResult.Status = yandex.DoneStatusCode
					continue
				}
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
