package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func tempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("AppData", filepath.Join(home, "AppData", "Roaming"))
	t.Setenv("USERPROFILE", home)
	return home
}

func TestDefaultConfig(t *testing.T) {
	c := Default()
	if c.AI.Provider != "ollama" {
		t.Errorf("기본 프로바이더는 ollama여야 합니다: %q", c.AI.Provider)
	}
	if c.AI.Model != "deepseek-v4.1-flash:1214-cloud" {
		t.Errorf("기본 모델은 deepseek-v4.1-flash:1214-cloud여야 합니다: %q", c.AI.Model)
	}
	if c.AI.OllamaBaseURL != "" {
		t.Errorf("Ollama URL 기본값은 비어 있어야 합니다(라이브러리 기본 사용): %q", c.AI.OllamaBaseURL)
	}
	if c.AI.TimeoutSeconds != 180 {
		t.Errorf("AI 타임아웃 기본값은 180초여야 합니다: %d", c.AI.TimeoutSeconds)
	}
	if c.Display.Verbose {
		t.Error("Display.Verbose 기본값은 false여야 합니다")
	}
	if c.Display.Quiet {
		t.Error("Display.Quiet 기본값은 false여야 합니다")
	}
	if c.Display.JSON {
		t.Error("Display.JSON 기본값은 false여야 합니다")
	}
	if c.Display.NoColor {
		t.Error("Display.NoColor 기본값은 false여야 합니다")
	}
	if c.Collector.TimeoutSeconds != 5 {
		t.Errorf("Collector.TimeoutSeconds 기본값은 5초여야 합니다: %d", c.Collector.TimeoutSeconds)
	}
}

func TestConfigPath(t *testing.T) {
	home := tempHome(t)
	got := DefaultPath()

	var want string
	switch runtime.GOOS {
	case "darwin":
		want = filepath.Join(home, "Library", "Application Support", "pcsc", "config.json")
	case "windows":
		want = filepath.Join(home, "AppData", "Roaming", "pcsc", "config.json")
	default:
		want = filepath.Join(home, ".config", "pcsc", "config.json")
	}

	if got != want {
		t.Errorf("ConfigPath = %q, want %q", got, want)
	}
}

func TestConfigPath_PCSCConfigEnv(t *testing.T) {
	tempDir := t.TempDir()
	customPath := filepath.Join(tempDir, "custom_config.json")
	t.Setenv("PCSC_CONFIG", customPath)

	got := DefaultPath()
	if got != customPath {
		t.Errorf("DefaultPath() = %q, want %q", got, customPath)
	}
}

func TestLoad_NoFile(t *testing.T) {
	tempHome(t)
	c, err := Load()
	if err != nil {
		t.Fatalf("파일이 없어도 에러 없이 기본값을 반환해야 합니다: %v", err)
	}
	if c.AI.Provider != "ollama" {
		t.Errorf("기본값이 반환되어야 합니다: %q", c.AI.Provider)
	}
}

func TestSaveLoad_RoundTrip(t *testing.T) {
	tempHome(t)

	c := Default()
	c.AI.Provider = "openai"
	c.AI.Model = "gpt-4o-mini"
	c.AI.OllamaBaseURL = "http://localhost:1234/v1"

	if err := Save(c); err != nil {
		t.Fatalf("저장 실패: %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("로드 실패: %v", err)
	}
	if loaded.AI.Provider != "openai" {
		t.Errorf("Provider 라운드트립 실패: %q", loaded.AI.Provider)
	}
	if loaded.AI.Model != "gpt-4o-mini" {
		t.Errorf("Model 라운드트립 실패: %q", loaded.AI.Model)
	}
	if loaded.AI.OllamaBaseURL != "http://localhost:1234/v1" {
		t.Errorf("OllamaBaseURL 라운드트립 실패: %q", loaded.AI.OllamaBaseURL)
	}
}

func TestSave_CreatesDir(t *testing.T) {
	home := tempHome(t)

	c := Default()
	if err := Save(c); err != nil {
		t.Fatalf("저장 실패: %v", err)
	}
	path := DefaultPath()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("설정 파일이 생성되어야 합니다: %v", err)
	}
	if filepath.Base(path) != "config.json" || filepath.Base(filepath.Dir(path)) != "pcsc" {
		t.Errorf("경로가 pcsc/config.json이어야 합니다: %q", path)
	}
	if !strings.HasPrefix(path, home) {
		t.Errorf("경로가 임시 홈 디렉터리 하위여야 합니다: %q, home: %q", path, home)
	}
}

func TestSaveLoad_InvalidJSON(t *testing.T) {
	tempHome(t)
	target := DefaultPath()
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatalf("디렉터리 생성 실패: %v", err)
	}
	if err := os.WriteFile(target, []byte("{invalid"), 0o644); err != nil {
		t.Fatalf("파일 작성 실패: %v", err)
	}

	if _, err := Load(); err == nil {
		t.Error("잘못된 JSON에서 에러가 반환되어야 합니다")
	}
}
