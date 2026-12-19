package main

import (
	"context"
	"embed"
	"flag"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

//go:embed web
var webFS embed.FS

func main() {
	addr := flag.String("addr", "127.0.0.1:7878", "监听地址")
	brain := flag.String("brain", "", "大脑启动器 freefall-brain.cmd（留空自动寻找）")
	client := flag.String("client", "", "原生客户端 freefall-windows.exe（留空自动寻找）")
	open := flag.Bool("open", true, "启动后打开浏览器")
	watchdog := flag.String("watchdog", "", "看门狗模式：等这个 pid 死，然后杀掉端口上的 brain")
	oldGangster := flag.Bool("old-gangster", false,
		"老 Mac 特例（macOS 13 / x86_64 / Swift 5.8）：大脑用仓库 venv 启动器，而非 installed Freefall.app")
	repo := flag.String("freefall-repo", "", "freefall 检出路径（old-gangster 大脑的 venv 来源；留空用 $HOME/projects/freefall）")
	flag.Parse()
	if *watchdog != "" {
		pid, _ := strconv.Atoi(*watchdog)
		port, _ := strconv.Atoi(flag.Arg(0))
		runWatchdog(pid, port)
		return
	}

	bins := FindBin()
	if *brain != "" {
		bins.Brain = *brain
	}
	if *client != "" {
		bins.Client = *client
	}
	m, err := NewManager(bins)
	if err != nil {
		log.Fatal(err)
	}
	// The flag forces it on; otherwise the environment decides: an old Mac
	// defaults to the compat stack until the checkbox says otherwise.
	m.SetOldGangster(*oldGangster || detectOldGangster())
	if *repo != "" {
		m.SetFreefallRepo(*repo)
		m.mu.Lock()
		m.repoFromFlag = true
		m.mu.Unlock()
	} else {
		m.mu.Lock()
		m.freefallRepo = m.Store.FreefallRepo
		m.mu.Unlock()
	}
	// Whatever path main exits by, the brains and runs it started go with it.
	shutdown := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		m.Shutdown(ctx)
	}
	defer shutdown()
	watchConsoleClose(shutdown)

	mux := http.NewServeMux()
	web, _ := fs.Sub(webFS, "web")
	mux.Handle("/", http.FileServer(http.FS(web)))
	mux.HandleFunc("GET /api/state", m.handleState)
	mux.HandleFunc("POST /api/profiles", m.handleProfiles)
	mux.HandleFunc("DELETE /api/profiles", m.handleDelete)
	mux.HandleFunc("POST /api/activate", m.handleActivate)
	mux.HandleFunc("POST /api/keys", m.handleKeys)
	mux.HandleFunc("GET /api/import", m.handleImport)
	mux.HandleFunc("POST /api/serve/start", m.handleServeStart)
	mux.HandleFunc("POST /api/serve/stop", m.handleServeStop)
	mux.HandleFunc("POST /api/run", m.handleRun)
	mux.HandleFunc("POST /api/log/clear", m.handleLogClear)
	mux.HandleFunc("POST /api/run/stop", m.handleRunStop)
	mux.HandleFunc("POST /api/old-gangster", m.handleOldGangster)
	mux.HandleFunc("POST /api/freefall-repo", m.handleFreefallRepo)
	mux.HandleFunc("GET /api/apps", m.handleApps)
	mux.HandleFunc("GET /api/apps/table", m.handleAppsTable)
	mux.HandleFunc("GET /api/apps/resolve", m.handleAppsResolve)
	mux.HandleFunc("POST /api/apps/launch", m.handleAppsLaunch)
	mux.HandleFunc("POST /api/apps/alias", m.handleAppsAlias)
	mux.HandleFunc("DELETE /api/apps/alias", m.handleAppsAliasDel)

	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		sig := make(chan os.Signal, 1)
		// SIGHUP matters on unix: closing a terminal window sends it to the
		// foreground group, and without it the brains outlive the manager.
		signal.Notify(sig, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
		<-sig
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		m.Shutdown(ctx)
		_ = srv.Shutdown(ctx)
	}()

	log.Printf("freefall-mgr 监听 http://%s  (配置 %s)", *addr, m.Path())
	// 0.0.0.0 is a legal bind but the server has no auth: say so, and open the
	// browser on loopback so the URL always resolves.
	browse := *addr
	if h, po, err := net.SplitHostPort(*addr); err == nil && (h == "0.0.0.0" || h == "::" || h == "") {
		log.Printf("警告：绑定 %s 且无鉴权，勿暴露到不受信网络", *addr)
		browse = "127.0.0.1:" + po
	}
	if *open {
		go openBrowser("http://" + browse)
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		// log.Fatal would os.Exit past the deferred shutdown, leaving brains up.
		log.Print(err)
		shutdown()
		os.Exit(1)
	}
}
