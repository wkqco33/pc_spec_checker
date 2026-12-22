# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- 기본 Ollama 모델을 `deepseek-v4.1-flash:1214-cloud`로 변경 (기존 `qwen3.4b`)

## [v0.3.0] - 2026-09-13

### Added
- `wcli` CLI 프레임워크를 최신 버전(v0.2.3)으로 업그레이드
- `pcsc config` 서브커맨드 대폭 확장:
  - `config wizard`: 대화형 마법사를 통해 단계별로 쉬운 설정 지원
  - `config init -i / -f`: 대화형 마법사(-i) 및 강제 덮어쓰기(-f) 지원
  - `config get <key>`: 특정 설정 키의 현재 값 단일 조회
  - `config path`: OS별 표준 설정 파일의 절대 경로 출력
  - `config reset -f`: 설정을 기본값으로 초기화
- 플랫폼별 OS 표준 설정 파일 경로 자동 지원 (`os.UserConfigDir()` 기반):
  - Linux: `~/.config/pcsc/config.json`
  - macOS: `~/Library/Application Support/pcsc/config.json`
  - Windows: `%APPDATA%\pcsc\config.json`
- 설정 항목 확장:
  - `ai.timeout_seconds` (alias `ai.timeout`): AI 응답 대기 시간 설정
  - `display.verbose`, `display.quiet`, `display.json`, `display.no_color`: 기본 출력 동작 설정
  - `collector.timeout_seconds` (alias `collector.timeout`): 하드웨어 수집 타임아웃 설정
- CLI 실행 시 명시적 플래그가 없을 때 설정 파일의 `display` 기본값 자동 반영
- `--json` 플래그 추가: 시스템 정보 및 AI 분석 결과를 기계 판독 가능한 JSON 포맷으로 출력
- `-q`, `--quiet` 플래그 추가: 수집 및 분석 진행 상태 메시지 출력 억제
- `--no-color` 플래그 및 `TERM=dumb` 환경변수 자동 감지를 통한 색상 비활성화 지원
- `PCSC_CONFIG` 환경변수를 통한 설정 파일 경로 커스텀 지원
- 표준 종료 코드(Exit Code 0, 1, 2, 3) 체계 정의 및 적용

### Changed
- 진행 상태 및 진단 메시지를 `stdout`에서 `stderr`로 분리 (파이프라인 및 리다이렉트 연동 개선)
- 외부 명령어(`lspci`, `nvidia-smi`, `sysctl`, `system_profiler`, `wmic`, `powershell`) 실행 시 5초 타임아웃 가드 적용 (프로세스 hang 방지)
- `CONTRIBUTING.md` 개발 환경 안내에 승인된 외부 의존성 명시

### Fixed
- macOS 및 Windows 환경에서 단위 테스트 경로 검증 및 임시 환경 변수 격리 호환성 수정

## [v0.2.1] - 2026-09-13

### Added
- 기본 사양 요약 모드 및 `-v`, `--verbose` 상세 사양 출력 모드 분리
- Windows 저장장치 수집 리팩터링 및 PowerShell CIM 폴백 강화

## [v0.2.0] - 2026-09-13

### Added
- `--ai` 플래그를 통한 LLM 기반 사양 분석 및 질문 답변 기능
- `pcsc config` 서브커맨드 (init, show, set) 추가
- 로컬 Ollama, OpenAI, Azure OpenAI 프로바이더 지원
- `wcli` 기반 CLI 프레임워크 전환

## [v0.1.1] - 2026-09-12

### Changed
- ppm 패키지 메타데이터 및 빌드 체크섬 생성 개선
- 크로스 컴파일 안정화

## [v0.1.0] - 2026-09-12

### Added
- 최초 릴리스: Linux, macOS, Windows 크로스 플랫폼 하드웨어 사양 수집 (CPU, RAM, Storage, GPU)
- Taskfile 빌드 자동화 및 GitHub Actions CI/Release 워크플로우
