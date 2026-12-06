package config

import (
	"path/filepath"
	"testing"
)

func TestSaveLoadAndRemoveConfig(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("LOCALAPPDATA", tmp)
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("HOME", tmp)

	want := Config{
		Lang:        "en",
		ManualPaths: []string{`D:\Custom\Antigravity`},
		ReplacedPaths: map[string]string{
			"desktop|c:\\ag": `D:\Moved\Antigravity`,
		},
		Deselected: []string{"desktop|c:\\ag"},
	}
	if err := Save(want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	got := Load()
	if got.Lang != "en" || len(got.ManualPaths) != 1 || got.ManualPaths[0] != want.ManualPaths[0] || len(got.Deselected) != 1 {
		t.Fatalf("unexpected loaded config: %+v", got)
	}
	if got.ReplacedPaths["desktop|c:\\ag"] != `D:\Moved\Antigravity` {
		t.Fatalf("expected replaced path persisted, got %+v", got.ReplacedPaths)
	}

	// Verify SaveTo/LoadFrom normalization
	p := filepath.Join(tmp, "sub", "cfg.json")
	if err := SaveTo(p, Config{Lang: "FR"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadFrom(p)
	if err != nil || loaded.Lang != "" {
		t.Fatalf("expected invalid lang normalized to empty, got %+v, err=%v", loaded, err)
	}

	if err := Remove(); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	if after := Load(); after.Lang != "" || len(after.ManualPaths) != 0 {
		t.Fatalf("expected empty config after Remove, got %+v", after)
	}
}
