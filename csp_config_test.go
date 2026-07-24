package servermanager

import (
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestCSPExtraOptions_ReadWrite(t *testing.T) {
	// Set up temporary server install path
	tmpDir, err := ioutil.TempDir("", "sm-test-csp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	oldServerInstallPath := ServerInstallPath
	oldServerConfigPath := ServerConfigPath

	ServerInstallPath = tmpDir
	ServerConfigPath = "cfg"

	err = os.MkdirAll(filepath.Join(ServerInstallPath, ServerConfigPath), 0755)
	if err != nil {
		t.Fatal(err)
	}

	defer func() {
		ServerInstallPath = oldServerInstallPath
		ServerConfigPath = oldServerConfigPath
	}()

	opts := CSPExtraOptions{}
	opts.ExtraRules.AllowWrongWay = 1
	opts.ExtraRules.SurfacesFX = 1
	opts.PitsSpeedLimiter.KeepCollisions = 1
	opts.Chat.ServerMessagesOnly = 1

	err = opts.Write()
	if err != nil {
		t.Fatalf("Failed to write CSP extra options: %v", err)
	}

	// Read options back in
	optsRead := CSPExtraOptions{}
	err = optsRead.Read()
	if err != nil {
		t.Fatalf("Failed to read CSP extra options: %v", err)
	}

	if optsRead.ExtraRules.AllowWrongWay != 1 {
		t.Errorf("Expected AllowWrongWay to be 1, got %v", optsRead.ExtraRules.AllowWrongWay)
	}
	if optsRead.ExtraRules.SurfacesFX != 1 {
		t.Errorf("Expected SurfacesFX to be 1, got %v", optsRead.ExtraRules.SurfacesFX)
	}
	if optsRead.PitsSpeedLimiter.KeepCollisions != 1 {
		t.Errorf("Expected KeepCollisions to be 1, got %v", optsRead.PitsSpeedLimiter.KeepCollisions)
	}
	if optsRead.Chat.ServerMessagesOnly != 1 {
		t.Errorf("Expected ServerMessagesOnly to be 1, got %v", optsRead.Chat.ServerMessagesOnly)
	}
}
