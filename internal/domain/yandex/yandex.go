package yandex

type Response struct {
	RequestID string         `json:"request_id"`
	Payload   DevicesPayload `json:"payload"`
}

type DevicesPayload struct {
	UserID  string   `json:"user_id"`
	Devices []Device `json:"devices"`
}

type Device struct {
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	StatusInfo   DeviceStatusInfo   `json:"status_info"`
	Description  string             `json:"description"`
	Room         string             `json:"room"`
	Type         string             `json:"type"`
	CustomData   any                `json:"custom_data"`
	Capabilities []DeviceCapability `json:"capabilities"`
	Properties   []DeviceProperty   `json:"properties"`
	DeviceInfo   DeviceInfo         `json:"device_info"`
}

type DeviceStatusInfo struct {
	Reportable bool `json:"reportable"`
}

type DeviceInfo struct {
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	HWVersion    string `json:"hw_version"`
	SWVersion    string `json:"sw_version"`
}

type DeviceCapability struct {
	Type        string         `json:"type"`
	Retrievable bool           `json:"retrievable"`
	Reportable  bool           `json:"reportable"`
	Parameters  map[string]any `json:"parameters"`
}

type DeviceProperty struct {
	Type        string         `json:"type"`
	Retrievable bool           `json:"retrievable"`
	Reportable  bool           `json:"reportable"`
	Parameters  map[string]any `json:"parameters"`
}
