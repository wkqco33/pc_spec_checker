// Package config는 pcsc의 설정 파일(~/.config/pcsc/config.json) 관리를 담당합니다
package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Config는 pcsc 설정 파일의 최상위 구조입니다
type Config struct {
	AI        AIConfig        `json:"ai"`
	Display   DisplayConfig   `json:"display"`
	Collector CollectorConfig `json:"collector"`
}

// AIConfig는 AI 분석 관련 설정입니다
type AIConfig struct {
	Provider       string `json:"provider"`        // ollama / openai / azure
	Model          string `json:"model"`           // 모델명
	OllamaBaseURL  string `json:"ollama_base_url"` // Ollama 엔드포인트 (비어있으면 라이브러리 기본값)
	TimeoutSeconds int    `json:"timeout_seconds"` // AI 응답 대기 시간 (초)
}

// DisplayConfig는 출력 형식 관련 설정입니다
type DisplayConfig struct {
	Verbose bool `json:"verbose"`  // 기본 상세 출력 모드 여부
	Quiet   bool `json:"quiet"`    // 기본 진행 메시지 억제 여부
	JSON    bool `json:"json"`     // 기본 JSON 출력 여부
	NoColor bool `json:"no_color"` // 기본 색상 비활성화 여부
}

// CollectorConfig는 하드웨어 정보 수집 관련 설정입니다
type CollectorConfig struct {
	TimeoutSeconds int `json:"timeout_seconds"` // 외부 명령어 타임아웃 (초)
}

// Default는 기본 설정을 반환합니다
func Default() *Config {
	return &Config{
		AI: AIConfig{
			Provider:       "ollama",
			Model:          "deepseek-v4.1-flash:1214-cloud",
			TimeoutSeconds: 180,
		},
		Display: DisplayConfig{
			Verbose: false,
			Quiet:   false,
			JSON:    false,
			NoColor: false,
		},
		Collector: CollectorConfig{
			TimeoutSeconds: 5,
		},
	}
}

// DefaultPath는 플랫폼별 기본 설정 파일 경로를 반환합니다 (PCSC_CONFIG 환경변수 우선)
func DefaultPath() string {
	if p := os.Getenv("PCSC_CONFIG"); p != "" {
		return p
	}
	base, err := os.UserConfigDir()
	if err != nil {
		home, err := os.UserHomeDir()
		if err != nil {
			home = "."
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "pcsc", "config.json")
}

// Load는 설정 파일을 읽습니다. 파일이 없으면 기본값을 반환합니다
func Load() (*Config, error) {
	c := Default()
	path := DefaultPath()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return nil, fmt.Errorf("설정 파일을 읽을 수 없습니다: %w", err)
	}

	if err := json.Unmarshal(data, c); err != nil {
		return nil, fmt.Errorf("설정 파일 파싱 실패 (%s): %w", path, err)
	}
	return c, nil
}

// Save는 설정 파일을 저장합니다. 디렉터리가 없으면 생성합니다
func Save(c *Config) error {
	path := DefaultPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("설정 디렉터리 생성 실패: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("설정 직렬화 실패: %w", err)
	}

	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("설정 파일 저장 실패: %w", err)
	}
	return nil
}
