package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/wkqco33/wcli"
	"github.com/wkqco33/wcli/rich"

	"wkqcosoft.com/m/config"
)

// newConfigCommand는 pcsc config 서브커맨드 그룹을 반환합니다
func newConfigCommand(root *wcli.Command) *wcli.Command {
	var (
		forceInit       bool
		interactiveInit bool
		forceReset      bool
	)

	initCmd := &wcli.Command{
		Use:   "init",
		Short: "기본 설정 파일을 생성합니다",
		Long:  "설정 파일이 없으면 새로 생성합니다. --interactive로 마법사를 실행하거나 --force로 덮어쓸 수 있습니다.",
		Run: func(ctx *wcli.Context) error {
			if interactiveInit {
				return runConfigWizard(writerOf(root), os.Stdin)
			}
			return runConfigInit(writerOf(root), forceInit)
		},
	}
	initCmd.Flags().BoolVar(&forceInit, "force", "f", false, "기존 설정 파일이 있어도 기본값으로 덮어씁니다")
	initCmd.Flags().BoolVar(&interactiveInit, "interactive", "i", false, "대화형 마법사를 통해 설정을 입력합니다")

	showCmd := &wcli.Command{
		Use:   "show",
		Short: "현재 설정을 표시합니다",
		Run: func(ctx *wcli.Context) error {
			return runConfigShow(writerOf(root))
		},
	}

	setCmd := &wcli.Command{
		Use:   "set <key> <value>",
		Short: "설정 값을 변경합니다 (예: pcsc config set ai.model llama3.1)",
		Run: func(ctx *wcli.Context) error {
			if len(ctx.Args) != 2 {
				return fmt.Errorf("키와 값을 모두 지정해야 합니다 (예: pcsc config set ai.model llama3.1)")
			}
			return runConfigSet(writerOf(root), ctx.Args[0], ctx.Args[1])
		},
	}

	getCmd := &wcli.Command{
		Use:   "get <key>",
		Short: "설정 키의 값을 확인합니다 (예: pcsc config get ai.provider)",
		Run: func(ctx *wcli.Context) error {
			if len(ctx.Args) != 1 {
				return fmt.Errorf("조회할 키를 지정해야 합니다 (예: pcsc config get ai.provider)")
			}
			return runConfigGet(writerOf(root), ctx.Args[0])
		},
	}

	pathCmd := &wcli.Command{
		Use:   "path",
		Short: "설정 파일의 전체 경로를 표시합니다",
		Run: func(ctx *wcli.Context) error {
			return runConfigPath(writerOf(root))
		},
	}

	resetCmd := &wcli.Command{
		Use:   "reset",
		Short: "설정을 기본값으로 초기화합니다",
		Run: func(ctx *wcli.Context) error {
			return runConfigReset(writerOf(root), forceReset)
		},
	}
	resetCmd.Flags().BoolVar(&forceReset, "force", "f", false, "확인 없이 기본 설정으로 초기화합니다")

	wizardCmd := &wcli.Command{
		Use:   "wizard",
		Short: "대화형 마법사로 설정을 단계별로 진행합니다",
		Run: func(ctx *wcli.Context) error {
			return runConfigWizard(writerOf(root), os.Stdin)
		},
	}

	configCmd := &wcli.Command{
		Use:   "config",
		Short: "설정 파일을 관리합니다 (init/show/set/get/path/reset/wizard)",
		Long: "pcsc 설정 파일(" + config.DefaultPath() + ")을 관리합니다.\n\n" +
			"사용 가능한 서브커맨드:\n" +
			"  init    기본 설정 파일 생성 (대화형: -i, 덮어쓰기: -f)\n" +
			"  show    현재 설정 전체 출력\n" +
			"  get     특정 설정 키 값 조회\n" +
			"  set     특정 설정 키 값 수정\n" +
			"  path    설정 파일 경로 출력\n" +
			"  reset   설정 파일 기본값 초기화\n" +
			"  wizard  대화형 설정 마법사 실행",
	}

	configCmd.AddCommand(initCmd, showCmd, setCmd, getCmd, pathCmd, resetCmd, wizardCmd)
	return configCmd
}

// writerOf는 루트 커맨드의 출력 대상을 반환합니다
func writerOf(root *wcli.Command) io.Writer {
	if root == nil || root.OutWriter == nil {
		return os.Stdout
	}
	return root.OutWriter
}

func parseBool(v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1", "yes", "on":
		return true, nil
	case "false", "0", "no", "off":
		return false, nil
	default:
		return false, fmt.Errorf("불리언 값(true/false)이어야 합니다: %s", v)
	}
}

func parseInt(v string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return 0, fmt.Errorf("정수 숫자여야 합니다: %s", v)
	}
	return n, nil
}

// setSupportedKeys는 config set으로 변경 가능한 키와 적용 함수입니다
var setSupportedKeys = map[string]func(*config.Config, string) error{
	"ai.provider": func(c *config.Config, v string) error {
		switch v {
		case "ollama", "openai", "azure":
			c.AI.Provider = v
			return nil
		default:
			return fmt.Errorf("지원하지 않는 프로바이더입니다: %s (ollama/openai/azure)", v)
		}
	},
	"ai.model": func(c *config.Config, v string) error {
		c.AI.Model = strings.TrimSpace(v)
		return nil
	},
	"ai.ollama_base_url": func(c *config.Config, v string) error {
		c.AI.OllamaBaseURL = strings.TrimSpace(v)
		return nil
	},
	"ai.timeout": func(c *config.Config, v string) error {
		n, err := parseInt(v)
		if err != nil {
			return err
		}
		c.AI.TimeoutSeconds = n
		return nil
	},
	"ai.timeout_seconds": func(c *config.Config, v string) error {
		n, err := parseInt(v)
		if err != nil {
			return err
		}
		c.AI.TimeoutSeconds = n
		return nil
	},
	"display.verbose": func(c *config.Config, v string) error {
		b, err := parseBool(v)
		if err != nil {
			return err
		}
		c.Display.Verbose = b
		return nil
	},
	"display.quiet": func(c *config.Config, v string) error {
		b, err := parseBool(v)
		if err != nil {
			return err
		}
		c.Display.Quiet = b
		return nil
	},
	"display.json": func(c *config.Config, v string) error {
		b, err := parseBool(v)
		if err != nil {
			return err
		}
		c.Display.JSON = b
		return nil
	},
	"display.no_color": func(c *config.Config, v string) error {
		b, err := parseBool(v)
		if err != nil {
			return err
		}
		c.Display.NoColor = b
		return nil
	},
	"collector.timeout": func(c *config.Config, v string) error {
		n, err := parseInt(v)
		if err != nil {
			return err
		}
		c.Collector.TimeoutSeconds = n
		return nil
	},
	"collector.timeout_seconds": func(c *config.Config, v string) error {
		n, err := parseInt(v)
		if err != nil {
			return err
		}
		c.Collector.TimeoutSeconds = n
		return nil
	},
}

// getSupportedKeys는 config get으로 조회 가능한 키와 추출 함수입니다
var getSupportedKeys = map[string]func(*config.Config) string{
	"ai.provider":               func(c *config.Config) string { return c.AI.Provider },
	"ai.model":                  func(c *config.Config) string { return c.AI.Model },
	"ai.ollama_base_url":        func(c *config.Config) string { return c.AI.OllamaBaseURL },
	"ai.timeout":                func(c *config.Config) string { return strconv.Itoa(c.AI.TimeoutSeconds) },
	"ai.timeout_seconds":        func(c *config.Config) string { return strconv.Itoa(c.AI.TimeoutSeconds) },
	"display.verbose":           func(c *config.Config) string { return strconv.FormatBool(c.Display.Verbose) },
	"display.quiet":             func(c *config.Config) string { return strconv.FormatBool(c.Display.Quiet) },
	"display.json":              func(c *config.Config) string { return strconv.FormatBool(c.Display.JSON) },
	"display.no_color":          func(c *config.Config) string { return strconv.FormatBool(c.Display.NoColor) },
	"collector.timeout":         func(c *config.Config) string { return strconv.Itoa(c.Collector.TimeoutSeconds) },
	"collector.timeout_seconds": func(c *config.Config) string { return strconv.Itoa(c.Collector.TimeoutSeconds) },
}

// runConfigInit은 기본 설정 파일을 생성합니다
func runConfigInit(w io.Writer, force bool) error {
	path := config.DefaultPath()

	if !force {
		if _, err := os.Stat(path); err == nil {
			_, _ = fmt.Fprintln(w, "설정 파일이 이미 존재합니다: "+path)
			return nil
		}
	}

	if err := config.Save(config.Default()); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(w, "설정 파일이 생성되었습니다: "+path)
	return nil
}

// runConfigShow는 현재 설정을 출력합니다
func runConfigShow(w io.Writer) error {
	c, err := config.Load()
	if err != nil {
		return err
	}
	_, _ = fmt.Fprint(w, formatConfig(c))
	return nil
}

// runConfigSet은 설정 키의 값을 저장합니다
func runConfigSet(w io.Writer, key, value string) error {
	setter, ok := setSupportedKeys[key]
	if !ok {
		keys := make([]string, 0, len(setSupportedKeys))
		for k := range setSupportedKeys {
			keys = append(keys, k)
		}
		return fmt.Errorf("알 수 없는 설정 키입니다: %s (가능한 키: %s)", key, strings.Join(keys, ", "))
	}

	c, err := config.Load()
	if err != nil {
		return err
	}

	if err := setter(c, value); err != nil {
		return err
	}

	if err := config.Save(c); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "설정이 저장되었습니다: %s = %s\n", key, value)
	return nil
}

// runConfigGet은 설정 키의 값을 출력합니다
func runConfigGet(w io.Writer, key string) error {
	getter, ok := getSupportedKeys[key]
	if !ok {
		keys := make([]string, 0, len(getSupportedKeys))
		for k := range getSupportedKeys {
			keys = append(keys, k)
		}
		return fmt.Errorf("알 수 없는 설정 키입니다: %s (가능한 키: %s)", key, strings.Join(keys, ", "))
	}

	c, err := config.Load()
	if err != nil {
		return err
	}

	_, _ = fmt.Fprintln(w, getter(c))
	return nil
}

// runConfigPath는 설정 파일의 전체 경로를 출력합니다
func runConfigPath(w io.Writer) error {
	_, _ = fmt.Fprintln(w, config.DefaultPath())
	return nil
}

// runConfigReset은 설정을 기본값으로 초기화합니다
func runConfigReset(w io.Writer, force bool) error {
	if !force {
		ok, err := rich.Confirm("정말로 설정을 기본값으로 초기화하시겠습니까?", false)
		if err != nil || !ok {
			_, _ = fmt.Fprintln(w, "초기화가 취소되었습니다.")
			return nil
		}
	}

	if err := config.Save(config.Default()); err != nil {
		return err
	}
	_, _ = fmt.Fprintf(w, "설정이 기본값으로 초기화되었습니다: %s\n", config.DefaultPath())
	return nil
}

// runConfigWizard는 대화형 마법사로 설정을 진행합니다
func runConfigWizard(w io.Writer, in io.Reader) error {
	if in == nil {
		in = os.Stdin
	}
	c, err := config.Load()
	if err != nil {
		c = config.Default()
	}

	rich.Fprintln(w, "[cyan]=== PC Spec Checker 설정 마법사 ===[/cyan]")

	// 1. 프로바이더 선택
	provider, err := rich.FSelect(w, in, "AI 프로바이더를 선택하세요", []string{"ollama", "openai", "azure"})
	if err == nil && provider != "" {
		c.AI.Provider = provider
	}

	// 2. 모델명 입력
	defaultModel := c.AI.Model
	if c.AI.Provider == "openai" && (defaultModel == "" || defaultModel == "deepseek-v4.1-flash:1214-cloud") {
		defaultModel = "gpt-4o-mini"
	}
	model, err := rich.FPrompt(w, in, "AI 모델명을 입력하세요", defaultModel)
	if err == nil && model != "" {
		c.AI.Model = strings.TrimSpace(model)
	}

	// 3. Ollama URL 입력
	if c.AI.Provider == "ollama" {
		url, err := rich.FPrompt(w, in, "Ollama Base URL (비어있으면 기본 로컬 호스트)", c.AI.OllamaBaseURL)
		if err == nil {
			c.AI.OllamaBaseURL = strings.TrimSpace(url)
		}
	}

	// 4. 기본 출력 상세 모드 여부
	verbose, err := rich.FConfirm(w, in, "기본적으로 상세 사양(-v)을 출력하시겠습니까?", c.Display.Verbose)
	if err == nil {
		c.Display.Verbose = verbose
	}

	if err := config.Save(c); err != nil {
		return err
	}
	rich.Fprintln(w, "[green]설정이 저장되었습니다: %s[/green]", config.DefaultPath())
	return nil
}

// formatConfig는 설정을 사람이 읽을 수 있는 형태로 포맷팅합니다
func formatConfig(c *config.Config) string {
	var b strings.Builder
	b.WriteString("┌─ pcsc 설정 (" + config.DefaultPath() + ")\n")
	b.WriteString("│  [AI 설정]\n")
	fmt.Fprintf(&b, "│    AI 프로바이더   : %s\n", c.AI.Provider)
	fmt.Fprintf(&b, "│    AI 모델         : %s\n", c.AI.Model)
	if c.AI.OllamaBaseURL != "" {
		fmt.Fprintf(&b, "│    Ollama URL      : %s\n", c.AI.OllamaBaseURL)
	}
	fmt.Fprintf(&b, "│    AI 타임아웃     : %d초\n", c.AI.TimeoutSeconds)
	b.WriteString("│\n")
	b.WriteString("│  [기본 출력 설정]\n")
	fmt.Fprintf(&b, "│    상세 모드(-v)   : %t\n", c.Display.Verbose)
	fmt.Fprintf(&b, "│    조용한 모드(-q) : %t\n", c.Display.Quiet)
	fmt.Fprintf(&b, "│    JSON 모드       : %t\n", c.Display.JSON)
	fmt.Fprintf(&b, "│    색상 끄기       : %t\n", c.Display.NoColor)
	b.WriteString("│\n")
	b.WriteString("│  [수집기 설정]\n")
	fmt.Fprintf(&b, "│    명령 타임아웃   : %d초\n", c.Collector.TimeoutSeconds)
	b.WriteString("└─────────────────────────────────────────────────────────────────\n")
	return b.String()
}
