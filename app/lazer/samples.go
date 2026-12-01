package lazer

import (
	"context"
	"encoding/json"
	"time"
)

// ClassicTaikoSamples reads the Taiko fallback bank from the installed copy of lazer.
func ClassicTaikoSamples(install string) (map[string][]byte, error) {
	if install == "" {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	output, err := workerOutput(ctx, install, "--classic-taiko-samples")
	if err != nil {
		return nil, err
	}
	var samples map[string][]byte
	if err := json.Unmarshal(output, &samples); err != nil {
		return nil, err
	}
	return samples, nil
}
