package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/rich"

	"wkqcosoft.com/m/analyzer"
	"wkqcosoft.com/m/collector"
	"wkqcosoft.com/m/config"
	"wkqcosoft.com/m/formatter"
	"wkqcosoft.com/m/model"
)

var (
	// Version은 빌드 시 LDFLAGS를 통해 주입됩니다.
	Version = "dev"
	// BuildTime은 빌드 시 LDFLAGS를 통해 주입됩니다.
	BuildTime = "unknown"
)

// 종료 코드 상수 정의 (clig.dev 지침 준수)
const (
	ExitSuccess     = 0 // 정상 완료
	ExitGeneral     = 1 // 일반 오류 / 하드웨어 수집 실패
	ExitUsage       = 2 // 잘못된 플래그 또는 사용법 오류
	ExitConfigError = 3 // 설정 파일 읽기/쓰기 오류
)

func init() {
	if os.Getenv("TERM") == "dumb" || os.Getenv("NO_COLOR") != "" {
		rich.NoColor = true
	}
}

func main() {
	root := newRootCommand()
	if err := root.Execute(os.Args[1:]); err != nil {
		os.Exit(determineExitCode(err))
	}
}

// determineExitCode는 발생한 에러에 맞는 종료 코드를 판별합니다
func determineExitCode(err error) int {
	if err == nil {
		return ExitSuccess
	}
	msg := err.Error()
	if strings.Contains(msg, "unknown flag") || strings.Contains(msg, "flag provided but not defined") || strings.Contains(msg, "unknown command") {
		return ExitUsage
	}
	if strings.Contains(msg, "설정") || strings.Contains(msg, "config") {
		return ExitConfigError
	}
	return ExitGeneral
}

// collectOptions는 시스템 정보 수집 및 출력 옵션입니다
type collectOptions struct {
	showBuildTime bool
	showAI        bool
	verbose       bool
	quiet         bool
	outputJSON    bool
	noColor       bool
	aiModel       string
	question      string
}

// newRootCommand는 pcsc 루트 커맨드를 구성합니다
func newRootCommand() *wcli.Command {
	var (
		opts collectOptions
		root *wcli.Command
	)

	root = &wcli.Command{
		Use:   "pcsc",
		Short: "시스템 하드웨어 사양 정보를 수집하고 표시하는 CLI 도구입니다",
		Long: "pcsc는 Linux/macOS/Windows의 하드웨어 사양 정보를 수집해 콘솔에 표시합니다.\n\n" +
			"AI 분석:\n" +
			"  pcsc --ai                          사양 요약 분석\n" +
			"  pcsc --ai \"이 PC로 rust 개발 괜찮을까?\"  질문에 맞춘 사양 분석",
		Version: Version,
		Run: func(ctx *wcli.Context) error {
			opts.question = extractAIQuestion(os.Args[1:])
			applyConfigDefaults(&opts, os.Args[1:])
			return runCollect(root, opts)
		},
	}

	root.Flags().BoolVar(&opts.showBuildTime, "build-time", "", false, "빌드 시간을 함께 표시합니다")
	root.Flags().BoolVar(&opts.showAI, "ai", "", false, "AI 사양 분석을 함께 표시합니다 (기본: Ollama 로컬)")
	root.Flags().BoolVar(&opts.verbose, "verbose", "v", false, "시스템 정보를 상세하게 표시합니다")
	root.Flags().BoolVar(&opts.quiet, "quiet", "q", false, "진행 상태 메시지를 출력하지 않습니다")
	root.Flags().BoolVar(&opts.outputJSON, "json", "", false, "결과를 JSON 형식으로 출력합니다")
	root.Flags().BoolVar(&opts.noColor, "no-color", "", false, "색상 출력을 비활성화합니다")
	root.Flags().StringVar(&opts.aiModel, "ai-model", "", "", "AI 분석에 사용할 모델명 (기본: 설정 파일 또는 PCSC_AI_MODEL)")

	root.AddCommand(newConfigCommand(root))

	return root
}

// jsonOutput은 --json 모드 시 출력되는 최상위 데이터 구조입니다
type jsonOutput struct {
	*model.SystemInfo
	AI      any    `json:"ai,omitempty"`
	AIError string `json:"ai_error,omitempty"`
}

// aiAnswerOutput은 AI 질문 모드의 JSON 표현입니다
type aiAnswerOutput struct {
	Type     string `json:"type"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// runCollect는 시스템 정보를 수집하고 출력합니다
func runCollect(root *wcli.Command, opts collectOptions) error {
	w := root.OutWriter
	if w == nil {
		w = os.Stdout
	}
	errW := root.ErrWriter
	if errW == nil {
		errW = os.Stderr
	}

	if opts.noColor {
		rich.NoColor = true
	}

	// JSON 출력이거나 quiet 모드일 때는 stderr 진행 메시지를 끕니다
	showProgress := !opts.quiet && !opts.outputJSON

	if showProgress && opts.showBuildTime {
		rich.Fprintln(errW, "[dim]빌드 시간: %s[/dim]", BuildTime)
	}

	osName := getOSName()
	if showProgress {
		rich.Fprintln(errW, "[cyan]시스템 정보를 수집 중... (%s)[/cyan]", osName)
	}

	systemCollector, err := collector.NewCollector()
	if err != nil {
		return fmt.Errorf("수집기를 생성할 수 없습니다: %w", err)
	}

	systemInfo, err := systemCollector.CollectAll()
	if err != nil {
		return fmt.Errorf("시스템 정보를 수집할 수 없습니다: %w", err)
	}

	if opts.outputJSON {
		out := jsonOutput{SystemInfo: systemInfo}
		if opts.showAI {
			runAIAnalysisJSON(&out, systemInfo, opts.aiModel, opts.question)
		}
		data, err := json.MarshalIndent(out, "", "  ")
		if err != nil {
			return fmt.Errorf("JSON 직렬화 실패: %w", err)
		}
		_, _ = fmt.Fprintln(w, string(data))
		return nil
	}

	consoleFormatter := formatter.NewConsoleFormatter()
	if opts.verbose {
		_, _ = fmt.Fprint(w, consoleFormatter.FormatVerbose(systemInfo))
	} else {
		_, _ = fmt.Fprint(w, consoleFormatter.Format(systemInfo))
	}

	if opts.showAI {
		runAIAnalysisText(w, errW, systemInfo, opts.aiModel, opts.question, showProgress)
	}

	return nil
}

// runAIAnalysisText는 텍스트 모드에서 AI 분석을 수행하고 출력합니다
func runAIAnalysisText(w, errW io.Writer, systemInfo *model.SystemInfo, aiModel, question string, showProgress bool) {
	client, err := analyzer.NewClientFromConfig()
	if err != nil {
		rich.Fprintln(errW, "[yellow]AI 분석을 건너뜁니다: %v[/yellow]", err)
		return
	}

	if aiModel == "" {
		aiModel = analyzer.ModelWithConfig()
	}

	ai := analyzer.NewLLMAnalyzer(client, aiModel)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	if question != "" {
		if showProgress {
			rich.Fprintln(errW, "[cyan]AI 질문 분석 중... (LLM 응답 대기)[/cyan]")
		}
		answer, err := ai.Ask(ctx, systemInfo, question)
		if err != nil {
			rich.Fprintln(errW, "[yellow]AI 분석 실패 (기본 출력은 유지됩니다): %v[/yellow]", err)
			return
		}
		_, _ = fmt.Fprint(w, formatter.FormatAIAnswer(question, answer))
		return
	}

	if showProgress {
		rich.Fprintln(errW, "[cyan]AI 사양 분석 중... (LLM 응답 대기)[/cyan]")
	}
	result, err := ai.Analyze(ctx, systemInfo)
	if err != nil {
		rich.Fprintln(errW, "[yellow]AI 분석 실패 (기본 출력은 유지됩니다): %v[/yellow]", err)
		return
	}

	_, _ = fmt.Fprint(w, formatter.FormatAnalysis(result))
}

// runAIAnalysisJSON은 JSON 모드에서 AI 분석 결과를 채웁니다
func runAIAnalysisJSON(out *jsonOutput, systemInfo *model.SystemInfo, aiModel, question string) {
	client, err := analyzer.NewClientFromConfig()
	if err != nil {
		out.AIError = err.Error()
		return
	}

	if aiModel == "" {
		aiModel = analyzer.ModelWithConfig()
	}

	ai := analyzer.NewLLMAnalyzer(client, aiModel)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	if question != "" {
		answer, err := ai.Ask(ctx, systemInfo, question)
		if err != nil {
			out.AIError = err.Error()
			return
		}
		out.AI = aiAnswerOutput{
			Type:     "answer",
			Question: question,
			Answer:   answer,
		}
		return
	}

	result, err := ai.Analyze(ctx, systemInfo)
	if err != nil {
		out.AIError = err.Error()
		return
	}
	out.AI = map[string]any{
		"type":     "summary",
		"summary":  result.Summary,
		"verdicts": result.Verdicts,
		"upgrade":  result.Upgrade,
	}
}

// extractAIQuestion은 원본 인자에서 --ai 이후의 위치 인자(질문)를 추출합니다
func extractAIQuestion(args []string) string {
	var parts []string
	valueFlags := map[string]bool{"--ai-model": true}

	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			continue
		}
		if strings.HasPrefix(a, "-") {
			// 값을 별도 인자로 받는 플래그면 그 값도 건너뜀
			if valueFlags[a] && i+1 < len(args) {
				i++
			}
			continue
		}
		parts = append(parts, a)
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

// hasAIQuestion은 --ai 사용 시 위치 인자(질문)가 있는지 확인합니다
func hasAIQuestion(args []string) bool {
	return extractAIQuestion(args) != ""
}

// getOSName은 현재 운영체제의 이름을 반환합니다
func getOSName() string {
	switch runtime.GOOS {
	case "linux":
		return "Linux"
	case "darwin":
		return "macOS"
	case "windows":
		return "Windows"
	default:
		return runtime.GOOS
	}
}

// applyConfigDefaults는 명시적 플래그가 없을 때 설정 파일의 기본 디스플레이 옵션을 적용합니다
func applyConfigDefaults(opts *collectOptions, args []string) {
	cfg, err := config.Load()
	if err != nil || cfg == nil {
		return
	}
	if !hasFlag(args, "--verbose", "-v") && cfg.Display.Verbose {
		opts.verbose = true
	}
	if !hasFlag(args, "--quiet", "-q") && cfg.Display.Quiet {
		opts.quiet = true
	}
	if !hasFlag(args, "--json") && cfg.Display.JSON {
		opts.outputJSON = true
	}
	if !hasFlag(args, "--no-color") && cfg.Display.NoColor {
		opts.noColor = true
	}
}

// hasFlag는 args 목록에 특정 플래그가 포함되어 있는지 확인합니다
func hasFlag(args []string, flags ...string) bool {
	for _, a := range args {
		for _, f := range flags {
			if a == f || strings.HasPrefix(a, f+"=") {
				return true
			}
		}
	}
	return false
}
