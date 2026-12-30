package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/fluxer-hub/fluxer-gta-6/internal/channels"
)

func main() {
	manifestPath := flag.String("manifest", "configs/gta6_channels.json", "Path to Fluxer hub channel manifest")
	gpuFilter := flag.String("gpu", "all", "Filter channels by GPU vendor (nvidia, amd, intel-arc, all)")
	flag.Parse()

	hub, err := channels.LoadManifest(*manifestPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "manifest error: %v
", err)
		os.Exit(1)
	}

	matched := hub.FilterByGPU(*gpuFilter)
	fmt.Printf("Fluxer Hub: %s (%s) | Matched Channels: %d
", hub.HubName, hub.Instance, len(matched))
	for _, ch := range matched {
		fmt.Printf("  #%-22s track=%-10s tag=%-12s gpus=[%s] sha256=%s...
",
			ch.ChannelName, ch.RunnerTrack, ch.BuildTag, strings.Join(ch.GPUVendors, ","), ch.SHA256[:12])
	}
}
