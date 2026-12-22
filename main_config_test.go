package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"wkqcosoft.com/m/config"
)

func runConfigCommand(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.OutWriter = &out
	root.ErrWriter = &errOut

	err := root.Execute(append([]string{"config"}, args...))
	return out.String(), err
}

func TestConfigCommand_Registered(t *testing.T) {
	out, err := runConfigCommand(t, "--help")
	if err != nil {
		t.Fatalf("config --help 실패: %v", err)
	}
	for _, want := range []string{"init", "show", "set", "get", "path", "reset", "wizard"} {
		if !strings.Contains(out, want) {
			t.Errorf("config 도움말에 %q가 없습니다", want)
		}
	}
}

func TestConfigInit_CreatesFile(t *testing.T) {
	tempHome(t)

	out, err := runConfigCommand(t, "init")
	if err != nil {
		t.Fatalf("config init 실패: %v", err)
	}
	if !strings.Contains(out, config.DefaultPath()) {
		t.Errorf("출력에 설정 파일 경로가 없습니다: %q", out)
	}
	if _, err := os.Stat(config.DefaultPath()); err != nil {
		t.Errorf("설정 파일이 생성되지 않았습니다: %v", err)
	}
}

func TestConfigInit_ExistingFile_NoOverwrite(t *testing.T) {
	tempHome(t)

	if _, err := runConfigCommand(t, "init"); err != nil {
		t.Fatalf("config init 실패: %v", err)
	}

	// 파일 수정 후 다시 init
	cfg, _ := config.Load()
	cfg.AI.Model = "custom-model"
	if err := config.Save(cfg); err != nil {
		t.Fatalf("설정 저장 실패: %v", err)
	}

	out, err := runConfigCommand(t, "init")
	if err != nil {
		t.Fatalf("config init 재실행 실패: %v", err)
	}
	if !strings.Contains(out, "이미 존재") {
		t.Errorf("기존 파일 보호 메시지가 필요합니다: %q", out)
	}

	loaded, _ := config.Load()
	if loaded.AI.Model != "custom-model" {
		t.Errorf("기존 설정이 덮어써졌습니다: %q", loaded.AI.Model)
	}
}

func TestConfigShow_DisplaysValues(t *testing.T) {
	tempHome(t)

	out, err := runConfigCommand(t, "show")
	if err != nil {
		t.Fatalf("config show 실패: %v", err)
	}
	if !strings.Contains(out, "ollama") {
		t.Errorf("기본 프로바이더가 표시되어야 합니다: %q", out)
	}
	if !strings.Contains(out, "deepseek-v4.1-flash:1214-cloud") {
		t.Errorf("기본 모델이 표시되어야 합니다: %q", out)
	}
}

func TestConfigSet_Model(t *testing.T) {
	tempHome(t)

	if _, err := runConfigCommand(t, "set", "ai.model", "llama3.1"); err != nil {
		t.Fatalf("config set 실패: %v", err)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("설정 로드 실패: %v", err)
	}
	if loaded.AI.Model != "llama3.1" {
		t.Errorf("모델이 저장되지 않았습니다: %q", loaded.AI.Model)
	}
}

func TestConfigSet_Provider_Validation(t *testing.T) {
	tempHome(t)

	if _, err := runConfigCommand(t, "set", "ai.provider", "gemini"); err == nil {
		t.Error("지원하지 않는 프로바이더에서 에러가 발생해야 합니다")
	}
}

func TestConfigSet_UnknownKey(t *testing.T) {
	tempHome(t)

	if _, err := runConfigCommand(t, "set", "nope.key", "x"); err == nil {
		t.Error("알 수 없는 키에서 에러가 발생해야 합니다")
	}
}

func TestConfigSet_MissingValue(t *testing.T) {
	tempHome(t)

	if _, err := runConfigCommand(t, "set", "ai.model"); err == nil {
		t.Error("값이 없으면 에러가 발생해야 합니다")
	}
}

func TestConfigPathCommand(t *testing.T) {
	tempHome(t)
	out, err := runConfigCommand(t, "path")
	if err != nil {
		t.Fatalf("config path 실패: %v", err)
	}
	if !strings.Contains(out, config.DefaultPath()) {
		t.Errorf("출력 %q에 DefaultPath %q가 없습니다", out, config.DefaultPath())
	}
}

func TestConfigGetCommand(t *testing.T) {
	tempHome(t)
	out, err := runConfigCommand(t, "get", "ai.provider")
	if err != nil {
		t.Fatalf("config get ai.provider 실패: %v", err)
	}
	if !strings.Contains(out, "ollama") {
		t.Errorf("config get ai.provider = %q, want ollama", out)
	}

	if _, err := runConfigCommand(t, "get", "unknown.key"); err == nil {
		t.Error("알 수 없는 키 get에서 에러가 발생해야 합니다")
	}
}

func TestConfigSet_ExtendedKeys(t *testing.T) {
	tempHome(t)

	testCases := []struct {
		key   string
		val   string
		check func(*config.Config) bool
	}{
		{"ai.timeout", "60", func(c *config.Config) bool { return c.AI.TimeoutSeconds == 60 }},
		{"display.verbose", "true", func(c *config.Config) bool { return c.Display.Verbose }},
		{"display.json", "true", func(c *config.Config) bool { return c.Display.JSON }},
		{"display.quiet", "true", func(c *config.Config) bool { return c.Display.Quiet }},
		{"display.no_color", "true", func(c *config.Config) bool { return c.Display.NoColor }},
		{"collector.timeout", "10", func(c *config.Config) bool { return c.Collector.TimeoutSeconds == 10 }},
	}

	for _, tc := range testCases {
		if _, err := runConfigCommand(t, "set", tc.key, tc.val); err != nil {
			t.Fatalf("config set %s %s 실패: %v", tc.key, tc.val, err)
		}
		loaded, err := config.Load()
		if err != nil {
			t.Fatalf("config.Load 실패: %v", err)
		}
		if !tc.check(loaded) {
			t.Errorf("키 %s가 올바르게 설정되지 않았습니다: %+v", tc.key, loaded)
		}
	}
}

func TestConfigResetCommand(t *testing.T) {
	tempHome(t)

	// 값 변경
	_, _ = runConfigCommand(t, "set", "ai.model", "custom-model")
	_, _ = runConfigCommand(t, "set", "display.verbose", "true")

	// reset 실행
	out, err := runConfigCommand(t, "reset", "--force")
	if err != nil {
		t.Fatalf("config reset 실패: %v", err)
	}
	if !strings.Contains(out, "초기화") {
		t.Errorf("초기화 완료 메시지가 없습니다: %q", out)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load 실패: %v", err)
	}
	if loaded.AI.Model != "deepseek-v4.1-flash:1214-cloud" || loaded.Display.Verbose != false {
		t.Errorf("기본값으로 복구되지 않았습니다: %+v", loaded)
	}
}

func TestConfigInit_Force(t *testing.T) {
	tempHome(t)

	_, _ = runConfigCommand(t, "init")
	_, _ = runConfigCommand(t, "set", "ai.model", "custom-model")

	// --force로 덮어쓰기
	out, err := runConfigCommand(t, "init", "--force")
	if err != nil {
		t.Fatalf("config init --force 실패: %v", err)
	}
	if !strings.Contains(out, "생성되었습니다") {
		t.Errorf("생성 완료 메시지가 없습니다: %q", out)
	}

	loaded, _ := config.Load()
	if loaded.AI.Model != "deepseek-v4.1-flash:1214-cloud" {
		t.Errorf("기본 설정으로 덮어써지지 않았습니다: %q", loaded.AI.Model)
	}
}

func TestConfigWizard_Interactive(t *testing.T) {
	tempHome(t)

	// 1: ollama, llama3.2, (엔터-빈 URL), y (상세 모드)
	simulatedInput := "1\nllama3.2\n\ny\n"
	var out bytes.Buffer

	err := runConfigWizard(&out, strings.NewReader(simulatedInput))
	if err != nil {
		t.Fatalf("runConfigWizard 실패: %v", err)
	}

	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load 실패: %v", err)
	}

	if loaded.AI.Provider != "ollama" {
		t.Errorf("Provider = %q, want ollama", loaded.AI.Provider)
	}
	if loaded.AI.Model != "llama3.2" {
		t.Errorf("Model = %q, want llama3.2", loaded.AI.Model)
	}
	if !loaded.Display.Verbose {
		t.Error("Display.Verbose가 true여야 합니다")
	}
}
