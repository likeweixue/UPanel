package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"upanel/internal/config"
	"upanel/internal/middleware"
)

const setupServiceName = "upanel"

var (
	entryPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_/-]*$`)
	userPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)
	hasLetterRe  = regexp.MustCompile(`[A-Za-z]`)
	hasDigitRe   = regexp.MustCompile(`[0-9]`)
)

// setupRequest 浏览器安装向导提交的参数
type setupRequest struct {
	Token           string `json:"token"`
	Port            string `json:"port"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
	SecurityEntry   string `json:"security_entry"`
	GatewayHTTP     string `json:"gateway_http"`
	GatewayHTTPS    string `json:"gateway_https"`
}

type setupStatus struct {
	Initialized   bool              `json:"initialized"`
	Version       string            `json:"version"`
	TokenRequired bool              `json:"token_required"`
	SetupPort     string            `json:"setup_port"`
	OS            string            `json:"os"`
	Arch          string            `json:"arch"`
	Docker        bool              `json:"docker"`
	DockerVersion string            `json:"docker_version"`
	BaseDir       string            `json:"base_dir"`
	Systemd       bool              `json:"systemd"`
	Defaults      map[string]string `json:"defaults"`
	PortsInUse    []string          `json:"ports_in_use"`
}

// runSetupMode 在面板未初始化时启动浏览器安装向导。
// 只暴露 /api/setup/* 与前端静态资源，其余 API 一律拒绝；
// 向导提交后写配置、注册 systemd 服务、释放引导端口并退出。
func runSetupMode(cfg *config.Config) {
	if err := cfg.EnsureDirs(); err != nil {
		log.Printf("警告: 创建数据目录失败: %v", err)
	}
	token, err := ensureSetupToken(cfg)
	if err != nil {
		log.Fatalf("生成安装令牌失败: %v", err)
	}

	done := make(chan *setupRequest, 1)
	r := gin.New()
	gin.SetMode(gin.ReleaseMode)
	r.SetTrustedProxies(nil)
	r.Use(gin.Recovery())
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.BodyLimit())

	setup := r.Group("/api/setup")
	setup.Use(middleware.NoCacheAPI())
	{
		setup.GET("/status", func(c *gin.Context) {
			c.JSON(http.StatusOK, collectSetupStatus(cfg))
		})
		setup.POST("/check", func(c *gin.Context) {
			var req setupRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
				return
			}
			if !checkSetupToken(c, cfg, &req) {
				return
			}
			errs := validateSetup(&req, cfg.Port)
			warnings := setupWarnings(&req)
			c.JSON(http.StatusOK, gin.H{"ok": len(errs) == 0, "errors": errs, "warnings": warnings})
		})
		setup.POST("/install", func(c *gin.Context) {
			var req setupRequest
			if err := c.ShouldBindJSON(&req); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式错误"})
				return
			}
			if !checkSetupToken(c, cfg, &req) {
				return
			}
			if errs := validateSetup(&req, cfg.Port); len(errs) > 0 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "参数校验失败", "errors": errs})
				return
			}
			if err := applySetup(cfg, &req); err != nil {
				log.Printf("安装失败: %v", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
				return
			}
			entry := "/" + strings.Trim(req.SecurityEntry, "/")
			if req.SecurityEntry == "" {
				entry = ""
			}
			c.JSON(http.StatusOK, gin.H{
				"ok":       true,
				"port":     req.Port,
				"username": req.Username,
				"entry":    entry,
			})
			done <- &req
		})
	}

	// 前端静态资源（向导页复用同一份 Vue 构建产物）
	assetsDir := filepath.Join(cfg.StaticPath, "assets")
	assetHandler := func(c *gin.Context) {
		rel := strings.TrimPrefix(c.Param("filepath"), "/")
		clean := filepath.Clean(rel)
		if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) || filepath.IsAbs(clean) {
			c.Status(http.StatusNotFound)
			return
		}
		full := filepath.Join(assetsDir, clean)
		info, err := os.Stat(full)
		if err != nil || info.IsDir() {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.File(full)
	}
	r.GET("/assets/*filepath", assetHandler)
	r.HEAD("/assets/*filepath", assetHandler)

	for _, name := range []string{"favicon.svg", "favicon.ico"} {
		file := filepath.Join(cfg.StaticPath, name)
		if _, err := os.Stat(file); err == nil {
			n := file
			r.GET("/"+name, func(c *gin.Context) { c.File(n) })
		}
	}

	serveIndex := func(c *gin.Context) {
		html := loadIndexHTML(cfg.StaticPath, "", nil)
		if html == nil {
			c.Data(http.StatusServiceUnavailable, "text/html; charset=utf-8",
				[]byte("<h1>UPanel 前端资源缺失</h1><p>请确认 web/ 目录存在，或重新解压发布包。</p>"))
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", html)
	}
	r.GET("/", serveIndex)
	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "面板尚未初始化，请先完成安装向导"})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}
		serveIndex(c)
	})

	addr := cfg.BindIP + ":" + cfg.Port
	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("安装向导服务启动失败: %v", err)
		}
	}()

	printSetupBanner(cfg, token)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	var req *setupRequest
	select {
	case <-quit:
		log.Println("安装向导已中止")
		return
	case req = <-done:
	}

	// 先释放引导端口，再启动正式服务（用户可能选择与向导相同的端口）
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("警告: 关闭向导服务超时: %v", err)
	}
	cancel()
	startPanelService(cfg, req)
}

func printSetupBanner(cfg *config.Config, token string) {
	fmt.Println("════════════════════════════════════════════════")
	fmt.Printf("  UPanel %s 安装向导已启动\n", Version)
	fmt.Printf("  浏览器打开: http://<服务器IP>:%s/\n", cfg.Port)
	fmt.Printf("  安装令牌:   %s\n", token)
	fmt.Printf("  令牌文件:   %s\n", cfg.SetupTokenFile())
	fmt.Println("  请妥善保管令牌，任何人拿到它都能完成安装")
	fmt.Println("════════════════════════════════════════════════")
}

// ensureSetupToken 读取或生成一次性安装令牌，权限 0600
func ensureSetupToken(cfg *config.Config) (string, error) {
	path := cfg.SetupTokenFile()
	if b, err := os.ReadFile(path); err == nil {
		if t := strings.TrimSpace(string(b)); t != "" {
			return t, nil
		}
	}
	if err := os.MkdirAll(cfg.DataPath, 0755); err != nil {
		return "", err
	}
	token := config.RandomPassword(32)
	if err := os.WriteFile(path, []byte(token+"\n"), 0600); err != nil {
		return "", err
	}
	return token, nil
}

func checkSetupToken(c *gin.Context, cfg *config.Config, req *setupRequest) bool {
	expected, err := os.ReadFile(cfg.SetupTokenFile())
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "安装令牌不可用，请重启安装向导"})
		return false
	}
	got := req.Token
	if got == "" {
		got = c.GetHeader("X-Setup-Token")
	}
	if subtle.ConstantTimeCompare([]byte(got), []byte(strings.TrimSpace(string(expected)))) != 1 {
		c.JSON(http.StatusForbidden, gin.H{"error": "安装令牌不正确"})
		return false
	}
	return true
}

func collectSetupStatus(cfg *config.Config) setupStatus {
	s := setupStatus{
		Version:       Version,
		TokenRequired: true,
		SetupPort:     cfg.Port,
		OS:            runtime.GOOS,
		Arch:          runtime.GOARCH,
		BaseDir:       cfg.BaseDir,
		Defaults: map[string]string{
			"port":          cfg.Port,
			"username":      "admin",
			"gateway_http":  "80",
			"gateway_https": "443",
		},
	}
	if out, err := exec.Command("docker", "version", "--format", "{{.Server.Version}}").Output(); err == nil {
		s.Docker = true
		s.DockerVersion = strings.TrimSpace(string(out))
	}
	if _, err := exec.LookPath("systemctl"); err == nil {
		s.Systemd = true
	}
	for _, p := range []string{"80", "443", "8080", "8088", "8443"} {
		if !portAvailable(p) {
			s.PortsInUse = append(s.PortsInUse, p)
		}
	}
	return s
}

func portAvailable(port string) bool {
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func validPort(p string) bool {
	n, err := strconv.Atoi(strings.TrimSpace(p))
	return err == nil && n >= 1 && n <= 65535
}

func validateSetup(req *setupRequest, setupPort string) map[string]string {
	errs := map[string]string{}

	req.Port = strings.TrimSpace(req.Port)
	req.Username = strings.TrimSpace(req.Username)
	req.SecurityEntry = strings.Trim(strings.TrimSpace(req.SecurityEntry), "/")
	req.GatewayHTTP = strings.TrimSpace(req.GatewayHTTP)
	req.GatewayHTTPS = strings.TrimSpace(req.GatewayHTTPS)

	if !validPort(req.Port) {
		errs["port"] = "端口必须为 1-65535 的数字"
	} else if req.Port != setupPort && !portAvailable(req.Port) {
		errs["port"] = "端口 " + req.Port + " 已被占用"
	}
	if req.Username == "" {
		errs["username"] = "请输入管理员用户名"
	} else if !userPattern.MatchString(req.Username) {
		errs["username"] = "用户名只能包含字母、数字、- 和 _"
	}
	if len(req.Password) < 8 {
		errs["password"] = "密码至少 8 位"
	} else if !hasLetterRe.MatchString(req.Password) || !hasDigitRe.MatchString(req.Password) {
		errs["password"] = "密码必须同时包含字母和数字"
	}
	if req.Password != req.PasswordConfirm {
		errs["password_confirm"] = "两次输入的密码不一致"
	}
	if req.SecurityEntry != "" && !entryPattern.MatchString(req.SecurityEntry) {
		errs["security_entry"] = "安全入口只能包含字母、数字、-、_ 和 /"
	}
	if !validPort(req.GatewayHTTP) {
		errs["gateway_http"] = "网关 HTTP 端口无效"
	}
	if !validPort(req.GatewayHTTPS) {
		errs["gateway_https"] = "网关 HTTPS 端口无效"
	}
	return errs
}

func setupWarnings(req *setupRequest) []string {
	var w []string
	if !portAvailable(req.GatewayHTTP) && req.GatewayHTTP != req.Port {
		w = append(w, "网关 HTTP 端口 "+req.GatewayHTTP+" 已被占用，网站网关可能无法启动")
	}
	if req.GatewayHTTPS != req.GatewayHTTP && !portAvailable(req.GatewayHTTPS) {
		w = append(w, "网关 HTTPS 端口 "+req.GatewayHTTPS+" 已被占用，部署证书后可能无法启动")
	}
	if req.SecurityEntry != "" {
		w = append(w, "启用安全入口后，需通过 /"+req.SecurityEntry+" 访问面板")
	}
	return w
}

// applySetup 落盘配置并注册 systemd 服务
func applySetup(cfg *config.Config, req *setupRequest) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("生成密码哈希失败: %w", err)
	}
	if err := cfg.SaveWith(func(c *config.Config) {
		c.Port = req.Port
		c.Username = req.Username
		c.PasswordHash = string(hash)
		c.SecurityEntry = req.SecurityEntry
		c.GatewayHTTPPort = req.GatewayHTTP
		c.GatewayHTTPSPort = req.GatewayHTTPS
	}); err != nil {
		return fmt.Errorf("写入配置失败: %w", err)
	}
	if err := writeSystemdUnit(cfg); err != nil {
		log.Printf("警告: 注册 systemd 服务失败: %v", err)
	}
	// 令牌一次性使用：安装成功后立即删除，向导不可再次进入
	if err := os.Remove(cfg.SetupTokenFile()); err != nil && !os.IsNotExist(err) {
		log.Printf("警告: 删除安装令牌失败: %v", err)
	}
	return nil
}

func writeSystemdUnit(cfg *config.Config) error {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return fmt.Errorf("未检测到 systemd")
	}
	if os.Geteuid() != 0 {
		return fmt.Errorf("非 root 用户，跳过服务注册")
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	unit := fmt.Sprintf(`[Unit]
Description=UPanel - Lightweight Docker Management Panel
Documentation=https://github.com/likeweixue/UPanel
After=network-online.target docker.service
Wants=network-online.target

[Service]
Type=simple
User=root
WorkingDirectory=%s
ExecStart=%s
Restart=always
RestartSec=5
LimitNOFILE=65535
Environment="UPANEL_BASE_DIR=%s"
Environment="GIN_MODE=release"

[Install]
WantedBy=multi-user.target
`, cfg.BaseDir, exe, cfg.BaseDir)
	path := "/etc/systemd/system/" + setupServiceName + ".service"
	return os.WriteFile(path, []byte(unit), 0644)
}

func startPanelService(cfg *config.Config, req *setupRequest) {
	if _, err := exec.LookPath("systemctl"); err != nil {
		log.Printf("未检测到 systemd，请手动启动: UPANEL_BASE_DIR=%s %s/bin/upanel", cfg.BaseDir, cfg.BaseDir)
		return
	}
	if os.Geteuid() != 0 {
		log.Printf("非 root 用户，请手动启动面板服务")
		return
	}
	_ = exec.Command("systemctl", "daemon-reload").Run()
	_ = exec.Command("systemctl", "enable", setupServiceName).Run()
	if out, err := exec.Command("systemctl", "restart", setupServiceName).CombinedOutput(); err != nil {
		log.Printf("警告: 启动面板服务失败: %v %s", err, strings.TrimSpace(string(out)))
		return
	}
	entry := ""
	if req.SecurityEntry != "" {
		entry = "/" + req.SecurityEntry
	}
	log.Printf("面板已启动: http://<服务器IP>:%s%s/", req.Port, entry)
}
