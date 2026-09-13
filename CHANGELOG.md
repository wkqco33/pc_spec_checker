# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- `--json` 플래그 추가: 시스템 정보 및 AI 분석 결과를 기계 판독 가능한 JSON 포맷으로 출력
- `-q`, `--quiet` 플래그 추가: 수집 및 분석 진행 상태 메시지 출력 억제
- `--no-color` 플래그 및 `TERM=dumb` 환경변수 자동 감지를 통한 색상 비활성화 지원
- `PCSC_CONFIG` 환경변수를 통한 설정 파일 경로 커스텀 지원
- 표준 종료 코드(Exit Code 0, 1, 2, 3) 체계 정의 및 적용

### Changed
- 진행 상태 및 진단 메시지를 `stdout`에서 `stderr`로 분리 (파이프라인 및 리다이렉트 연동 개선)
- 외부 명령어(`lspci`, `nvidia-smi`, `sysctl`, `system_profiler`, `wmic`, `powershell`) 실행 시 5초 타임아웃 가드 적용 (프로세스 hang 방지)
- `CONTRIBUTING.md` 개발 환경 안내에 승인된 외부 의존성 명시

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
