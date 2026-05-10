package state

type PcState struct {
	Enabled       bool               `json:"enabled"`
	CPUPercent    float64            `json:"cpuPercent"`
	VirtualMemory VirtualMemoryState `json:"virtualMemory"`
	Volume        *VolumeState       `json:"volume,omitempty"`
}

type VirtualMemoryState struct {
	Total     uint64 `json:"total"`
	Available uint64 `json:"available"`
}

type VolumeState struct {
	Current *int  `json:"current,omitempty"`
	Muted   *bool `json:"muted,omitempty"`
}
