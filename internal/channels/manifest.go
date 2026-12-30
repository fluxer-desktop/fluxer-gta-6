package channels

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type BuildChannel struct {
	ChannelName string   `json:"channel_name"`
	RunnerTrack string   `json:"runner_track"`
	BuildTag    string   `json:"build_tag"`
	GPUVendors  []string `json:"gpu_vendors"`
	SHA256      string   `json:"sha256"`
}

type HubManifest struct {
	Instance string         `json:"instance"`
	HubName  string         `json:"hub_name"`
	Channels []BuildChannel `json:"channels"`
}

func LoadManifest(path string) (*HubManifest, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m HubManifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	for _, ch := range m.Channels {
		if len(ch.SHA256) != 64 {
			return nil, fmt.Errorf("channel %s: expected 64-char sha256 digest", ch.ChannelName)
		}
		if _, err := hex.DecodeString(ch.SHA256); err != nil {
			return nil, fmt.Errorf("channel %s: invalid hex digest", ch.ChannelName)
		}
	}
	return &m, nil
}

func (m *HubManifest) FilterByGPU(gpu string) []BuildChannel {
	target := strings.ToLower(strings.TrimSpace(gpu))
	if target == "" || target == "all" {
		return m.Channels
	}
	var out []BuildChannel
	for _, ch := range m.Channels {
		for _, v := range ch.GPUVendors {
			if strings.ToLower(v) == target {
				out = append(out, ch)
				break
			}
		}
	}
	return out
}
