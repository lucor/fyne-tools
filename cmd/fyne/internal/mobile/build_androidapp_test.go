package mobile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fyne.io/tools/cmd/fyne/internal/metadata"
)

// TestAndroidManifestCapabilities checks permission counts from FyneApp.toml through manifest generation.
func TestAndroidManifestCapabilities(t *testing.T) {
	dir := t.TempDir()
	for _, tt := range []struct {
		config     string
		biometrics int
		microphone int
	}{
		{},
		{config: "[Capabilities]\nBiometrics = false"},
		{
			config:     "[Capabilities]\nBiometrics = true",
			biometrics: 1,
		},
		{
			config:     "[Capabilities]\nMicrophone = true",
			microphone: 1,
		},
		{
			config:     "[Capabilities]\nBiometrics = true\nMicrophone = true",
			biometrics: 1,
			microphone: 1,
		},
	} {
		app, err := metadata.Load(strings.NewReader(tt.config))
		require.NoError(t, err)
		var capabilities metadata.Capabilities
		if app.Capabilities != nil {
			capabilities = *app.Capabilities
		}
		data, _, err := loadAndroidManifest(dir, "org.example.app", "app", "1.0", 1,
			"", "", "", "", capabilities, nil)
		require.NoError(t, err)
		manifest := string(data)
		assert.Equal(t, tt.biometrics, strings.Count(manifest, `android:name="android.permission.USE_BIOMETRIC"`), tt.config)
		assert.Equal(t, tt.microphone, strings.Count(manifest, `android:name="android.permission.RECORD_AUDIO"`), tt.config)
	}
}

// TestAndroidManifestCustom checks that capabilities leave a supplied manifest and its library name intact.
func TestAndroidManifestCustom(t *testing.T) {
	dir := t.TempDir()
	custom := []byte(`<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="org.example.app">
	<application>
		<activity android:name="org.golang.app.GoNativeActivity">
			<meta-data android:name="android.app.lib_name" android:value="custom" />
		</activity>
	</application>
</manifest>`)
	require.NoError(t, os.WriteFile(filepath.Join(dir, fileAndroidManifestXML), custom, 0600))
	capabilities := metadata.Capabilities{
		Biometrics: true,
		Microphone: true,
	}
	data, libName, err := loadAndroidManifest(dir, "org.example.app", "app", "1.0", 1,
		"", "", "", "", capabilities, nil)
	require.NoError(t, err)
	assert.Equal(t, custom, data)
	assert.Equal(t, "custom", libName)
}
