package mobile

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"fyne.io/tools/cmd/fyne/internal/metadata"
)

// TestIOSInfoPlistCapabilities checks the independent Face ID and microphone declarations.
func TestIOSInfoPlistCapabilities(t *testing.T) {
	for _, tt := range []struct {
		name           string
		toml           string
		wantFaceID     string
		wantMicrophone string
	}{
		{
			name: "disabled",
			toml: "[Capabilities]\nBiometrics = false\nFaceIDUsage = \"Unused\"",
		},
		{
			name:       "default Face ID",
			toml:       "[Capabilities]\nBiometrics = true",
			wantFaceID: "Paw &amp; Co uses Face ID to authenticate you",
		},
		{
			name:           "custom Face ID and default microphone",
			toml:           "[Capabilities]\nBiometrics = true\nFaceIDUsage = \"Unlock vaults & protect credentials\"\nMicrophone = true",
			wantFaceID:     "Unlock vaults &amp; protect credentials",
			wantMicrophone: "Paw &amp; Co uses the microphone to capture audio",
		},
		{
			name:           "custom microphone only",
			toml:           "[Capabilities]\nMicrophone = true\nMicrophoneUsage = \"Record notes & reminders\"",
			wantMicrophone: "Record notes &amp; reminders",
		},
	} {
		config, err := metadata.Load(strings.NewReader(tt.toml))
		require.NoError(t, err, tt.name)
		appName := "Paw & Co"
		var plist bytes.Buffer
		require.NoError(t, infoplistTmpl.Execute(&plist, infoplistTmplData{
			Name: appName,

			Biometrics:  config.Capabilities.Biometrics,
			FaceIDUsage: config.Capabilities.FaceIDUsageText(appName),

			Microphone:      config.Capabilities.Microphone,
			MicrophoneUsage: config.Capabilities.MicrophoneUsageText(appName),
		}), tt.name)
		if tt.wantFaceID != "" {
			require.Contains(t, plist.String(), "<key>NSFaceIDUsageDescription</key>\n  <string>"+tt.wantFaceID+"</string>", tt.name)
		} else {
			require.NotContains(t, plist.String(), "<key>NSFaceIDUsageDescription</key>", tt.name)
		}
		if tt.wantMicrophone != "" {
			require.Contains(t, plist.String(), "<key>NSMicrophoneUsageDescription</key>\n  <string>"+tt.wantMicrophone+"</string>", tt.name)
		} else {
			require.NotContains(t, plist.String(), "<key>NSMicrophoneUsageDescription</key>", tt.name)
		}
	}
}
