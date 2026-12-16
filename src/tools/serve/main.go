package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

type config struct {
	Port        int
	ExitOnClose bool
	Idle        time.Duration
}
type registration struct {
	Path        string
	Root        string
	Prefix      string
	Route       string
	ExitOnClose bool
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "serve:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	port := fs.Int("port", 8787, "公開ポート（SERVE_PORT でも指定可能）")
	auto := fs.Bool("exit-on-close", false, "全タブ切断後に終了（サーバー全体に適用）")
	noOpen := fs.Bool("no-open", false, "ブラウザを開かない")
	idle := fs.Duration("idle-timeout", 30*time.Second, "全タブ切断から終了までの猶予（初回起動時のみ）")
	daemon := fs.Bool("daemon", false, "内部用")
	restore := fs.String("restore", "", "内部用: 再起動時の復元情報")
	asJSON := fs.Bool("json", false, "status を JSON で表示")
	grep := fs.String("grep", "", "status をファイル名・URL・公開元パスの部分一致で絞り込む")
	publicAs := fs.String("as", "", "公開先 URL（例: pitchfork）")
	stopID := fs.String("id", "", "stop の対象となる公開 ID")
	only := fs.String("only", "", "登録する形式（例: html,csv）")
	ignore := fs.String("ignore", "", "登録から除外する形式（例: json,csv）")
	htmlOnly := fs.Bool("html", false, "HTML を登録対象にする")
	mdOnly := fs.Bool("md", false, "Markdown を登録対象にする")
	markdownOnly := fs.Bool("markdown", false, "Markdown を登録対象にする（--md と同じ）")
	csvOnly := fs.Bool("csv", false, "CSV を登録対象にする")
	exclude := &excludeOption{}
	fs.Var(exclude, "exclude", "指定形式を除外（例: --exclude --json）")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "使い方: serve [オプション] <入力...> [--as 公開先]\n        serve status [--json] [--grep 検索語] | reload | restart | stop [フォルダ | --id ID]\n短縮形: -g = --grep, -j = --json, -p = --port\nオプションは入力の前後どちらにも指定できます。")
		fs.PrintDefaults()
	}
	if err := fs.Parse(normalizeCLIArgs(args)); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if os.Getenv("SERVE_PORT") != "" && !flagVisited(fs, "port") {
		n, err := strconv.Atoi(os.Getenv("SERVE_PORT"))
		if err != nil {
			return fmt.Errorf("SERVE_PORT が不正です")
		}
		*port = n
	}
	if *port < 1 || *port > 65535 {
		return fmt.Errorf("ポートは 1〜65535 で指定してください")
	}
	if *idle <= 0 {
		return fmt.Errorf("idle-timeout は正の時間にしてください")
	}
	cfg := config{*port, *auto, *idle}
	dir, err := stateDir(*port)
	if err != nil {
		return err
	}
	if *daemon {
		return runDaemon(dir, cfg, *restore)
	}
	remaining := fs.Args()
	if len(remaining) == 2 && remaining[0] == "status" && remaining[1] == "--json" {
		*asJSON = true
		remaining = remaining[:1]
	}
	idRequested := flagVisited(fs, "id")
	if len(remaining) >= 2 && remaining[0] == "stop" && remaining[1] == "--id" {
		if len(remaining) != 3 || remaining[2] == "" {
			return fmt.Errorf("serve stop --id <ID> のように公開 ID を指定してください")
		}
		*stopID = remaining[2]
		idRequested = true
		remaining = remaining[:1]
	}
	if idRequested && *stopID == "" {
		return fmt.Errorf("--id に公開 ID を指定してください")
	}
	if len(remaining) == 0 {
		fs.Usage()
		return fmt.Errorf("ファイル・ディレクトリまたはコマンドを指定してください")
	}
	client := controlClient(dir)
	arg := remaining[0]
	if flagVisited(fs, "grep") && arg != "status" {
		return fmt.Errorf("--grep は serve status に指定してください")
	}
	if flagVisited(fs, "ignore") && isControlCommand(arg) {
		return fmt.Errorf("--ignore は公開する入力に指定してください")
	}
	if *stopID != "" && (arg != "stop" || len(remaining) != 1) {
		return fmt.Errorf("--id は serve stop --id <ID> で指定してください")
	}
	if *asJSON && isControlCommand(arg) && arg != "status" {
		return fmt.Errorf("--json 出力は status に指定してください")
	}
	if flagVisited(fs, "as") && isControlCommand(arg) {
		return fmt.Errorf("--as は公開する入力に指定してください")
	}
	if isControlCommand(arg) && len(remaining) != 1 && !(arg == "stop" && len(remaining) == 2) {
		return fmt.Errorf("コマンドに余分な引数があります")
	}
	switch arg {
	case "restart":
		return restartServer(dir, client)
	case "status":
		var s status
		if err := call(client, "GET", "/status", nil, &s); err != nil {
			if unavailable(err) {
				if *asJSON {
					return printStatusJSON(status{Port: *port}, false)
				}
				fmt.Println("停止中")
				return nil
			}
			return err
		}
		if *asJSON {
			return printStatusJSON(filterStatus(s, *grep), true)
		}
		printStatus(os.Stdout, s, *grep)
		return nil
	case "stop", "reload":
		if arg == "stop" && *stopID != "" {
			return stopGroupID(dir, client, *stopID)
		}
		if arg == "stop" && len(remaining) == 2 {
			return stopFolder(dir, client, remaining[1])
		}
		if err := call(client, "POST", "/"+arg, nil, nil); err != nil {
			if unavailable(err) {
				if arg == "stop" {
					fmt.Println("停止中")
					return nil
				}
				return fmt.Errorf("サーバーは停止中です")
			}
			return err
		}
		if arg == "stop" {
			for i := 0; i < 100; i++ {
				var s status
				if call(client, "GET", "/status", nil, &s) != nil {
					fmt.Println("停止しました")
					return nil
				}
				time.Sleep(20 * time.Millisecond)
			}
			return fmt.Errorf("終了待ちがタイムアウトしました")
		}
		fmt.Println("全タブへリロードを通知しました")
		return nil
	}
	for _, arg := range args {
		if arg == "--" {
			remaining = append([]string{"--"}, remaining...)
			break
		}
	}
	if flagVisited(fs, "as") {
		remaining = append([]string{"--as", *publicAs}, remaining...)
	}
	filter, err := makeFileFilter(*only, flagVisited(fs, "only"), *exclude, map[string]bool{"html": *htmlOnly, "md": *mdOnly || *markdownOnly, "json": *asJSON, "csv": *csvOnly})
	if err != nil {
		return err
	}
	if flagVisited(fs, "ignore") {
		if err := filter.Ignore(*ignore); err != nil {
			return err
		}
	}
	inputs, err := collectFilteredInputs(remaining, filter)
	if err != nil {
		return err
	}
	// Serialize startup and registration across CLI invocations.
	lock, err := os.OpenFile(filepath.Join(dir, "startup.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	var s status
	if err := call(client, "GET", "/status", nil, &s); err != nil {
		if !unavailable(err) {
			return err
		}
		if err = startDaemon(dir, cfg, client, ""); err != nil {
			return err
		}
	}
	if err := call(client, "GET", "/status", nil, &s); err != nil {
		return err
	}
	if inputs.Advanced && !s.RootRegistration {
		return fmt.Errorf("サーバーの更新が必要です。serve restart を実行してください")
	}
	var openURL string
	for _, entry := range inputs.Entries {
		entry.ExitOnClose = *auto
		var p page
		if err := call(client, "POST", "/register", entry, &p); err != nil {
			return err
		}
		fmt.Println(p.URL)
		openURL = p.URL
	}
	if inputs.Portal {
		openURL = fmt.Sprintf("http://localhost:%d/", *port)
		fmt.Println(openURL)
	}
	if !*noOpen {
		if err := exec.Command("open", openURL).Run(); err != nil {
			return fmt.Errorf("URL は公開済みですがブラウザを開けません: %w", err)
		}
	}

	return nil
}

func flagVisited(fs *flag.FlagSet, name string) bool {
	found := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == name {
			found = true
		}
	})
	return found
}
func stateDir(port int) (string, error) {
	base := os.Getenv("SERVE_STATE_DIR")
	if base == "" {
		var err error
		base, err = os.UserCacheDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(base, "dotfiles-serve")
	}
	dir := filepath.Join(base, strconv.Itoa(port))
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}
func controlClient(dir string) *http.Client {
	return &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", filepath.Join(dir, "control.sock"))
	}}}
}
func unavailable(err error) bool {
	return errors.Is(err, syscall.ENOENT) || errors.Is(err, syscall.ECONNREFUSED)
}
func call(c *http.Client, method, path string, input, output any) error {
	var b bytes.Buffer
	if input != nil {
		if err := json.NewEncoder(&b).Encode(input); err != nil {
			return err
		}
	}
	req, err := http.NewRequest(method, "http://unix"+path, &b)
	if err != nil {
		return err
	}
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		data, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return fmt.Errorf("%s", strings.TrimSpace(string(data)))
	}
	if output != nil {
		return json.NewDecoder(res.Body).Decode(output)
	}
	return nil
}
func startDaemon(dir string, cfg config, client *http.Client, restore string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	log, err := os.OpenFile(filepath.Join(dir, "server.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer log.Close()
	args := []string{"--daemon", "--port", strconv.Itoa(cfg.Port), "--idle-timeout", cfg.Idle.String()}
	if restore != "" {
		args = append(args, "--restore", restore)
	}
	if cfg.ExitOnClose {
		args = append(args, "--exit-on-close")
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdout = log
	cmd.Stderr = log
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err = cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	for i := 0; i < 100; i++ {
		select {
		case err := <-done:
			data, _ := os.ReadFile(filepath.Join(dir, "server.log"))
			return fmt.Errorf("起動失敗: %v: %s", err, data)
		default:
		}
		var s status
		if call(client, "GET", "/status", nil, &s) == nil {
			return nil
		}
		time.Sleep(30 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return fmt.Errorf("起動待ちがタイムアウトしました: %s", filepath.Join(dir, "server.log"))
}
