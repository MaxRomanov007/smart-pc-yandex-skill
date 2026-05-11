package yandex

type Response struct {
	RequestID string         `json:"request_id,omitempty"`
	Payload   DevicesPayload `json:"payload,omitempty"`
}

type DevicesPayload struct {
	UserID  string   `json:"user_id,omitempty"`
	Devices []Device `json:"devices,omitempty"`
}

const (
	DeviceTypeOther         = "devices.types.other"
	InternalErrorDeviceCode = "INTERNAL_ERROR"
	DeviceOffError          = "DEVICE_OFF"
)

type Device struct {
	ID           string             `json:"id,omitempty"`
	Name         string             `json:"name,omitempty"`
	StatusInfo   DeviceStatusInfo   `json:"status_info,omitempty"`
	Description  string             `json:"description,omitempty"`
	Room         string             `json:"room,omitempty"`
	Type         string             `json:"type,omitempty"`
	CustomData   CustomData         `json:"custom_data,omitempty"`
	Capabilities []DeviceCapability `json:"capabilities,omitempty"`
	Properties   []DeviceProperty   `json:"properties,omitempty"`
	DeviceInfo   DeviceInfo         `json:"device_info,omitempty"`
	ErrorCode    string             `json:"error_code,omitempty"`
	ErrorMessage string             `json:"error_message,omitempty"`
	ActionResult ActionResult       `json:"action_result,omitempty"`
}

type CustomData struct {
	CanPowerOn bool `json:"can_power_on,omitempty"`
}

type DeviceStatusInfo struct {
	Reportable bool `json:"reportable,omitempty"`
}

type DeviceInfo struct {
	Manufacturer string `json:"manufacturer,omitempty"`
	Model        string `json:"model,omitempty"`
	HWVersion    string `json:"hw_version,omitempty"`
	SWVersion    string `json:"sw_version,omitempty"`
}

const (
	DeviceCapabilityTypeOfOff  = "devices.capabilities.on_off"
	DeviceCapabilityTypeRange  = "devices.capabilities.range"
	DeviceCapabilityTypeToggle = "devices.capabilities.toggle"
)

type DeviceCapability struct {
	Type        string               `json:"type,omitempty"`
	Retrievable bool                 `json:"retrievable,omitempty"`
	Reportable  bool                 `json:"reportable,omitempty"`
	Parameters  CapabilityParameters `json:"parameters,omitempty"`
	State       CapabilityState      `json:"state,omitempty"`
}

const CapabilityUnitPercent = "unit.percent"
const (
	CapabilityInstanceVolume = "volume"
	CapabilityInstanceMute   = "mute"
	CapabilityInstancePause  = "pause"
	CapabilityInstanceOn     = "on"
)

type CapabilityParameters struct {
	Instance     string         `json:"instance,omitempty"`
	RandomAccess bool           `json:"random_access,omitempty"`
	Unit         string         `json:"unit,omitempty"`
	Split        bool           `json:"split,omitempty"`
	Range        RangeParameter `json:"range_parameter,omitempty"`
}

type RangeParameter struct {
	Min       int `json:"min,omitempty"`
	Max       int `json:"max,omitempty"`
	Precision int `json:"precision,omitempty"`
}

type CapabilityState struct {
	Instance     string       `json:"instance,omitempty"`
	Value        any          `json:"value,omitempty"`
	ActionResult ActionResult `json:"action_result,omitempty"`
}

const (
	DoneStatusCode  = "DONE"
	ErrorStatusCode = "ERROR"
)

type ActionResult struct {
	Status       string `json:"status"`
	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`
}

func (ar *ActionResult) Done() {
	ar.Status = DoneStatusCode
}

func (ar *ActionResult) InternalError(msg string) {
	ar.Status = ErrorStatusCode
	ar.ErrorCode = InternalErrorDeviceCode
	ar.ErrorMessage = msg
}

func (ar *ActionResult) DeviceOff() {
	ar.Status = ErrorStatusCode
	ar.ErrorCode = DeviceOffError
}

type DeviceProperty struct {
	Type        string         `json:"type,omitempty"`
	Retrievable bool           `json:"retrievable,omitempty"`
	Reportable  bool           `json:"reportable,omitempty"`
	Parameters  map[string]any `json:"parameters,omitempty"`
}
