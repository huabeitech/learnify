package main

import (
	"fmt"
	"log/slog"
	"os"
	"runtime"

	"learnify/server/internal/config"

	"github.com/mattn/go-isatty"
)

// 发布镜像通过 -ldflags "-X main.version=..." 注入版本。
var version = "dev"

const logo = `
  _                           _  __
 | |    ___  __ _ _ __ _ __ (_)/ _|_   _
 | |   / _ \/ _` + "`" + ` | '__| '_ \| | |_| | | |
 | |__|  __/ (_| | |  | | | | |  _| |_| |
 |_____\___|\__,_|_|  |_| |_|_|_|  \__, |
                                    |___/`

func printBanner() {
	cfg := config.Current()
	fd := os.Stdout.Fd()
	// 容器日志和重定向输出沿用现有日志格式，避免混入多行文本。
	if !isatty.IsTerminal(fd) && !isatty.IsCygwinTerminal(fd) {
		slog.Info("Learnify starting", "version", version, "env", cfg.AppEnv,
			"addr", cfg.HTTPAddr(), "go", runtime.Version())
		return
	}

	color := os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
	fmt.Print(renderBanner(cfg.AppEnv, cfg.HTTPAddr(), color))
}

func renderBanner(env, addr string, color bool) string {
	var green, bold, dim, reset string
	if color {
		green, bold, dim, reset = "\033[38;2;47;168;101m", "\033[1m", "\033[90m", "\033[0m"
	}
	field := func(label, value string) string {
		return fmt.Sprintf(" %s%-13s%s%s\n", dim, label, reset, value)
	}
	return green + logo + reset + "\n\n" +
		bold + " 青禾学院 · Learnify" + reset + "\n" +
		dim + " 开源、可自部署的企业培训与在线考试平台" + reset + "\n\n" +
		field("Version", version) +
		field("Environment", env) +
		field("Listen", addr) +
		field("Go Version", runtime.Version()) + "\n" +
		field("Website", "https://qinghe.huabei.pro/") +
		field("GitHub", "https://github.com/huabeitech/learnify") + "\n"
}
