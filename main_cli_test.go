package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/wkqco33/wcli/rich"
)

func TestNewRootCommand(t *testing.T) {
	root := newRootCommand()
	if root == nil {
		t.Fatal("newRootCommand()가 nil을 반환했습니다")
	}
	if !strings.HasPrefix(root.Use, "pcsc") {
		t.Errorf("Use = %q, pcsc 접두사가 필요합니다", root.Use)
	}
	if root.Short == "" {
		t.Error("Short 설명이 비어 있습니다")
	}
	if root.Version == "" {
		t.Error("Version이 설정되지 않았습니다")
	}
	if root.Run == nil {
		t.Error("Run이 nil입니다")
	}
	if root.Flags() == nil {
		t.Error("Flags가 초기화되지 않았습니다")
	}
}

func TestBuildTimeFlag(t *testing.T) {
	root := newRootCommand()
	if err := root.Execute([]string{"--build-time"}); err != nil {
		t.Fatalf("build-time 플래그 실행 실패: %v", err)
	}
}

func TestExecuteVersion(t *testing.T) {
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.Version = "9.9.9-test"
	root.OutWriter = &out
	root.ErrWriter = &errOut

	if err := root.Execute([]string{"--version"}); err != nil {
		t.Fatalf("Execute 실패: %v", err)
	}
	if !strings.Contains(out.String(), "9.9.9-test") {
		t.Errorf("버전 출력에 9.9.9-test가 없습니다: %q", out.String())
	}
	if errOut.Len() > 0 {
		t.Errorf("에러 출력이 예상치 않게 발생했습니다: %q", errOut.String())
	}
}

func TestExecuteHelp(t *testing.T) {
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.OutWriter = &out
	root.ErrWriter = &errOut

	if err := root.Execute([]string{"--help"}); err != nil {
		t.Fatalf("Execute 실패: %v", err)
	}
	outStr := out.String()
	if !strings.Contains(outStr, "pcsc") {
		t.Errorf("도움말에 pcsc가 없습니다: %q", outStr)
	}
	if !strings.Contains(outStr, "build-time") {
		t.Errorf("도움말에 build-time 플래그가 없습니다: %q", outStr)
	}
	if !strings.Contains(outStr, "verbose") {
		t.Errorf("도움말에 verbose 플래그가 없습니다: %q", outStr)
	}
}

func TestExecuteUnknownFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.OutWriter = &out
	root.ErrWriter = &errOut

	if err := root.Execute([]string{"--no-such-flag"}); err == nil {
		t.Error("알 수 없는 플래그에서 에러가 반환되어야 합니다")
	}
}

func TestCollectFlow(t *testing.T) {
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.OutWriter = &out
	root.ErrWriter = &errOut

	if err := root.Execute([]string{}); err != nil {
		t.Fatalf("Execute 실패: %v", err)
	}
	errStr := errOut.String()
	if !strings.Contains(errStr, "시스템 정보를 수집 중") {
		t.Errorf("stderr에 수집 시작 메시지가 없습니다: %q", errStr)
	}
	outStr := out.String()
	if strings.Contains(outStr, "시스템 정보를 수집 중") {
		t.Errorf("stdout에 수집 시작 메시지가 누출되었습니다: %q", outStr)
	}
	if !strings.Contains(outStr, "PC 사양 요약") {
		t.Errorf("stdout에 사양 요약 결과가 없습니다: %q", outStr)
	}
}

func TestQuietFlag(t *testing.T) {
	for _, flag := range []string{"--quiet", "-q"} {
		t.Run(flag, func(t *testing.T) {
			var out, errOut bytes.Buffer
			root := newRootCommand()
			root.OutWriter = &out
			root.ErrWriter = &errOut

			if err := root.Execute([]string{flag}); err != nil {
				t.Fatalf("Execute(%s) 실패: %v", flag, err)
			}
			if errOut.Len() > 0 {
				t.Errorf("%s 실행 시 stderr는 비어 있어야 합니다: %q", flag, errOut.String())
			}
			outStr := out.String()
			if !strings.Contains(outStr, "PC 사양 요약") {
				t.Errorf("stdout에 사양 요약 결과가 없습니다: %q", outStr)
			}
		})
	}
}

func TestJSONFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.OutWriter = &out
	root.ErrWriter = &errOut

	if err := root.Execute([]string{"--json"}); err != nil {
		t.Fatalf("Execute(--json) 실패: %v", err)
	}

	// stdout은 유효한 JSON이어야 함
	var raw map[string]any
	if err := json.Unmarshal(out.Bytes(), &raw); err != nil {
		t.Fatalf("JSON 파싱 실패: %v, raw output: %q", err, out.String())
	}

	// cpu 필드가 존재해야 함
	if _, ok := raw["cpu"]; !ok {
		t.Errorf("JSON에 cpu 필드가 없습니다: %v", raw)
	}
	// memory 필드가 존재해야 함
	if _, ok := raw["memory"]; !ok {
		t.Errorf("JSON에 memory 필드가 없습니다: %v", raw)
	}

	// stderr에 수집 메시지가 없어야 함 (--json 시 자동 quiet)
	if strings.Contains(errOut.String(), "시스템 정보를 수집 중") {
		t.Errorf("--json 모드에서 stderr에 불필요한 진행 메시지가 출력되었습니다: %q", errOut.String())
	}
}

func TestJSONWithAIFlag(t *testing.T) {
	var out, errOut bytes.Buffer
	root := newRootCommand()
	root.OutWriter = &out
	root.ErrWriter = &errOut

	// LLM 서버 없어도 JSON은 유효하게 출력되어야 함 (ai_error 필드 포함 등)
	if err := root.Execute([]string{"--json", "--ai"}); err != nil {
		t.Fatalf("Execute(--json --ai) 실패: %v", err)
	}

	var raw map[string]any
	if err := json.Unmarshal(out.Bytes(), &raw); err != nil {
		t.Fatalf("JSON 파싱 실패: %v, raw: %q", err, out.String())
	}
	if _, ok := raw["cpu"]; !ok {
		t.Errorf("JSON에 cpu 필드가 없습니다: %v", raw)
	}
}

func TestNoColorFlag(t *testing.T) {
	orig := rich.NoColor
	defer func() { rich.NoColor = orig }()

	rich.NoColor = false
	root := newRootCommand()
	var out, errOut bytes.Buffer
	root.OutWriter = &out
	root.ErrWriter = &errOut

	if err := root.Execute([]string{"--no-color"}); err != nil {
		t.Fatalf("Execute(--no-color) 실패: %v", err)
	}
	if !rich.NoColor {
		t.Error("--no-color 실행 후 rich.NoColor가 true여야 합니다")
	}
}

func TestDetermineExitCode(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"nil error is 0", nil, ExitSuccess},
		{"unknown flag is 2 (usage)", errors.New("command \"pcsc\" flag --unknown: unknown flag"), ExitUsage},
		{"unknown command is 2 (usage)", errors.New("unknown command: foo"), ExitUsage},
		{"config error is 3", errors.New("설정 파일을 읽을 수 없습니다"), ExitConfigError},
		{"general error is 1", errors.New("시스템 정보를 수집할 수 없습니다"), ExitGeneral},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := determineExitCode(tc.err)
			if got != tc.want {
				t.Errorf("determineExitCode(%v) = %d, want %d", tc.err, got, tc.want)
			}
		})
	}
}
