package service

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"upanel/internal/config"
)

// ===== 运行环境（PHP / Go 等） =====
//
// 运行环境是「可复用的语言镜像」：安装后得到带指定扩展、来自指定镜像源的
// 本地镜像，建站时可直接选用，避免每个站点都拉一份官方镜像、重复装扩展。

// EnvType 运行环境类型
type EnvType string

const (
	EnvPHP    EnvType = "php"
	EnvGo     EnvType = "go"
	EnvJava   EnvType = "java"
	EnvNode   EnvType = "node"
	EnvPython EnvType = "python"
	EnvRuby   EnvType = "ruby"
)

// EnvVersion 一个可选版本（大版本 + 小版本）
type EnvVersion struct {
	Version string `json:"version"` // 完整版本标签，如 "8.2.18" / "1.22.5"，官方镜像 tag
	Major   string `json:"major"`   // 大版本，如 "8" / "1.22"
	Label   string `json:"label"`   // 展示名，如 "PHP 8.2.18"
}

// EnvSource 镜像源
type EnvSource struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Prefix  string `json:"prefix"` // 镜像名前缀，如 "docker.io/library"；为空表示官方默认
	Default bool   `json:"default"`
}

// EnvExtension 可安装的扩展
type EnvExtension struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category"` // core / pecl
	Desc     string `json:"desc"`
	Default  bool   `json:"default"`
	Builtin  bool   `json:"builtin"` // 官方镜像已自带，无需重新编译
}

// EnvDefinition 某类运行环境的完整定义
type EnvDefinition struct {
	Type        EnvType        `json:"type"`
	Name        string         `json:"name"`
	Icon        string         `json:"icon"`
	Description string         `json:"description"`
	ImageRepo   string         `json:"imageRepo"`  // 官方镜像仓库名，如 php / golang / eclipse-temurin
	TagSuffix   string         `json:"tagSuffix"`  // 版本 tag 后缀，如 -fpm / -jdk
	MajorHint   string         `json:"majorHint"`  // 大版本选择提示
	VersionHint string         `json:"versionHint"` // 小版本选择提示
	Majors      []string       `json:"majors"`     // 大版本列表
	Versions    []EnvVersion   `json:"versions"`   // 小版本列表
	Sources     []EnvSource    `json:"sources"`    // 镜像源
	Extensions  []EnvExtension `json:"extensions"` // 目前仅 PHP 支持扩展安装
}

// EnvCatalogPublic 返回运行环境目录（无需 Docker，供前端展示选项）
func EnvCatalogPublic() []EnvDefinition {
	return envCatalog()
}

// envSources 各类运行环境共用的镜像源列表
func envSources() []EnvSource {
	return []EnvSource{
		{ID: "official", Name: "Docker Hub 官方", Prefix: "", Default: true},
		{ID: "daocloud", Name: "DaoCloud 镜像", Prefix: "docker.m.daocloud.io/library"},
		{ID: "aliyun", Name: "阿里云加速器", Prefix: "registry.cn-hangzhou.aliyuncs.com/library"},
		{ID: "ustc", Name: "中科大镜像", Prefix: "docker.ustclug.org/library"},
		{ID: "custom", Name: "自定义镜像源", Prefix: ""},
	}
}

// envCatalog 内置运行环境目录
func envCatalog() []EnvDefinition {
	return []EnvDefinition{
		{
			Type:        EnvPHP,
			Name:        "PHP",
			Icon:        "code",
			Description: "PHP-FPM 运行环境，可自选版本、镜像源与扩展，建站时可直接选用",
			ImageRepo:   "php",
			TagSuffix:   "-fpm",
			MajorHint:   "选择主版本号，例如 PHP 8、7、5",
			VersionHint: "精确到补丁版本，镜像将使用该版本构建",
			Majors:      []string{"8", "7", "5"},
			Versions: []EnvVersion{
				{Version: "8.3.14", Major: "8", Label: "PHP 8.3.14"},
				{Version: "8.2.26", Major: "8", Label: "PHP 8.2.26"},
				{Version: "8.1.30", Major: "8", Label: "PHP 8.1.30"},
				{Version: "8.0.30", Major: "8", Label: "PHP 8.0.30"},
				{Version: "7.4.33", Major: "7", Label: "PHP 7.4.33"},
				{Version: "7.3.33", Major: "7", Label: "PHP 7.3.33"},
				{Version: "5.6.40", Major: "5", Label: "PHP 5.6.40"},
			},
			Sources: envSources(),
			Extensions: []EnvExtension{
				// 官方 php-fpm 镜像已自带，选中不会触发重新编译
				{ID: "pdo_mysql", Name: "pdo_mysql", Category: "core", Desc: "MySQL PDO 数据库驱动（官方镜像自带）", Default: true, Builtin: true},
				{ID: "mysqli", Name: "mysqli", Category: "core", Desc: "MySQLi 数据库驱动（官方镜像自带）", Default: true, Builtin: true},
				{ID: "opcache", Name: "opcache", Category: "core", Desc: "字节码缓存（官方镜像自带）", Default: true, Builtin: true},
				// 常用可选
				{ID: "pdo_pgsql", Name: "pdo_pgsql", Category: "core", Desc: "PostgreSQL PDO 驱动"},
				{ID: "gd", Name: "gd", Category: "core", Desc: "图像处理（验证码、缩略图）"},
				{ID: "zip", Name: "zip", Category: "core", Desc: "ZIP 压缩与解压"},
				{ID: "intl", Name: "intl", Category: "core", Desc: "国际化与本地化"},
				{ID: "bcmath", Name: "bcmath", Category: "core", Desc: "高精度数学运算"},
				{ID: "exif", Name: "exif", Category: "core", Desc: "读取图片 EXIF 信息"},
				{ID: "pcntl", Name: "pcntl", Category: "core", Desc: "进程控制（多进程脚本）"},
				{ID: "sockets", Name: "sockets", Category: "core", Desc: "底层 socket 通信"},
				{ID: "soap", Name: "soap", Category: "core", Desc: "SOAP Web 服务"},
				{ID: "ftp", Name: "ftp", Category: "core", Desc: "FTP 客户端"},
				{ID: "calendar", Name: "calendar", Category: "core", Desc: "日历运算"},
				// PECL 扩展
				{ID: "redis", Name: "redis", Category: "pecl", Desc: "Redis 客户端扩展"},
				{ID: "mongodb", Name: "mongodb", Category: "pecl", Desc: "MongoDB 客户端扩展"},
				{ID: "swoole", Name: "swoole", Category: "pecl", Desc: "高性能异步网络框架"},
				{ID: "xdebug", Name: "xdebug", Category: "pecl", Desc: "调试与性能分析"},
				{ID: "imagick", Name: "imagick", Category: "pecl", Desc: "ImageMagick 图像处理"},
				{ID: "apcu", Name: "apcu", Category: "pecl", Desc: "用户态缓存"},
			},
		},
		{
			Type:        EnvGo,
			Name:        "Go",
			Icon:        "terminal",
			Description: "Go 语言运行环境，自选版本与镜像源，用于编译与运行 Go 程序",
			ImageRepo:   "golang",
			MajorHint:   "选择 Go 大版本，例如 1.23、1.22",
			VersionHint: "精确到补丁版本，镜像将使用该版本构建",
			Majors:      []string{"1.23", "1.22", "1.21"},
			Versions: []EnvVersion{
				{Version: "1.23.4", Major: "1.23", Label: "Go 1.23.4"},
				{Version: "1.22.12", Major: "1.22", Label: "Go 1.22.12"},
				{Version: "1.21.13", Major: "1.21", Label: "Go 1.21.13"},
			},
			Sources:    envSources(),
			Extensions: []EnvExtension{},
		},
		{
			Type:        EnvJava,
			Name:        "Java",
			Icon:        "box",
			Description: "Eclipse Temurin JDK 运行环境，适用于 Java / Spring Boot 项目",
			ImageRepo:   "eclipse-temurin",
			TagSuffix:   "-jdk",
			MajorHint:   "选择 JDK 大版本，例如 21、17、8",
			VersionHint: "选择 JDK 版本，镜像将使用该版本构建",
			Majors:      []string{"21", "17", "11", "8"},
			Versions: []EnvVersion{
				{Version: "21", Major: "21", Label: "Java 21 (LTS)"},
				{Version: "17", Major: "17", Label: "Java 17 (LTS)"},
				{Version: "11", Major: "11", Label: "Java 11 (LTS)"},
				{Version: "8", Major: "8", Label: "Java 8 (LTS)"},
			},
			Sources:    envSources(),
			Extensions: []EnvExtension{},
		},
		{
			Type:        EnvNode,
			Name:        "Node.js",
			Icon:        "code",
			Description: "Node.js 运行环境，适用于前端构建与 Node 服务部署",
			ImageRepo:   "node",
			MajorHint:   "选择 Node.js 大版本，例如 22、20、18",
			VersionHint: "精确到补丁版本，镜像将使用该版本构建",
			Majors:      []string{"22", "20", "18"},
			Versions: []EnvVersion{
				{Version: "22.12.0", Major: "22", Label: "Node.js 22.12.0"},
				{Version: "20.18.1", Major: "20", Label: "Node.js 20.18.1"},
				{Version: "18.20.5", Major: "18", Label: "Node.js 18.20.5"},
			},
			Sources:    envSources(),
			Extensions: []EnvExtension{},
		},
		{
			Type:        EnvPython,
			Name:        "Python",
			Icon:        "terminal",
			Description: "Python 运行环境，适用于脚本、数据服务与 Python Web 项目",
			ImageRepo:   "python",
			MajorHint:   "选择 Python 大版本，例如 3.13、3.12",
			VersionHint: "精确到补丁版本，镜像将使用该版本构建",
			Majors:      []string{"3.13", "3.12", "3.11"},
			Versions: []EnvVersion{
				{Version: "3.13.1", Major: "3.13", Label: "Python 3.13.1"},
				{Version: "3.12.8", Major: "3.12", Label: "Python 3.12.8"},
				{Version: "3.11.10", Major: "3.11", Label: "Python 3.11.10"},
			},
			Sources:    envSources(),
			Extensions: []EnvExtension{},
		},
		{
			Type:        EnvRuby,
			Name:        "Ruby",
			Icon:        "code",
			Description: "Ruby 运行环境，适用于 Ruby 脚本与 Rails 项目",
			ImageRepo:   "ruby",
			MajorHint:   "选择 Ruby 大版本，例如 3.3、3.2",
			VersionHint: "精确到补丁版本，镜像将使用该版本构建",
			Majors:      []string{"3.3", "3.2", "3.1"},
			Versions: []EnvVersion{
				{Version: "3.3.5", Major: "3.3", Label: "Ruby 3.3.5"},
				{Version: "3.2.6", Major: "3.2", Label: "Ruby 3.2.6"},
				{Version: "3.1.7", Major: "3.1", Label: "Ruby 3.1.7"},
			},
			Sources:    envSources(),
			Extensions: []EnvExtension{},
		},
	}
}

// InstalledEnv 已安装运行环境
type InstalledEnv struct {
	Name        string    `json:"name"`
	Type        EnvType   `json:"type"`
	Version     string    `json:"version"`
	Major       string    `json:"major"`
	SourceID    string    `json:"sourceId"`
	Source      string    `json:"source"`    // 展示用镜像源名
	Image       string    `json:"image"`     // 最终本地镜像 tag
	BaseImage   string    `json:"baseImage"` // 来源镜像
	Extensions  []string  `json:"extensions"`
	Status      string    `json:"status"`
	Error       string    `json:"error,omitempty"`
	Path        string    `json:"path"`
	InstalledAt time.Time `json:"installedAt"`
}

// InstallEnvRequest 安装运行环境请求
type InstallEnvRequest struct {
	Type         string   `json:"type"`
	Version      string   `json:"version"`
	SourceID     string   `json:"sourceId"`
	CustomPrefix string   `json:"customPrefix"` // 自定义镜像源前缀
	Extensions   []string `json:"extensions"`
}

// EnvironmentService 运行环境服务
type EnvironmentService struct {
	rt  *Runtime
	cfg *config.Config
}

func NewEnvironmentService() (*EnvironmentService, error) {
	cfg := config.Current()
	s := &EnvironmentService{cfg: cfg}
	rt, err := NewRuntime()
	if err != nil {
		return s, err
	}
	s.rt = rt
	return s, nil
}

func (s *EnvironmentService) dockerReady() error {
	if s.rt == nil {
		return fmt.Errorf("Docker 未连接，无法安装运行环境")
	}
	// 面板启动时 Docker 可能还在，运行中才退出；此时客户端对象仍非 nil，
	// 必须实际探活，否则镜像拉取会挂起，前端一直显示"安装中"。
	return s.rt.Ping()
}

func (s *EnvironmentService) Close() error {
	if s.rt == nil {
		return nil
	}
	return s.rt.Close()
}

func (s *EnvironmentService) baseDir() string {
	return filepath.Join(s.cfg.DataPath, "environments")
}

func (s *EnvironmentService) metaPath(name string) string {
	return filepath.Join(s.baseDir(), name, "env.json")
}

// Catalog 返回运行环境目录（前端依据已安装列表自行标记状态）
func (s *EnvironmentService) Catalog() []EnvDefinition {
	return envCatalog()
}

// List 列出已安装运行环境
func (s *EnvironmentService) List() ([]InstalledEnv, error) {
	root := s.baseDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return []InstalledEnv{}, nil
		}
		return nil, fmt.Errorf("读取运行环境目录失败: %w", err)
	}
	out := make([]InstalledEnv, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, entry.Name(), "env.json"))
		if err != nil {
			continue
		}
		var env InstalledEnv
		if json.Unmarshal(data, &env) != nil {
			continue
		}
		// 镜像存在即视为可用（运行环境供建站引用，不常驻容器）
		if s.rt != nil && !s.rt.ImageExists(env.Image) {
			env.Status = "missing"
		} else {
			env.Status = "running"
		}
		out = append(out, env)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].InstalledAt.After(out[j].InstalledAt) })
	return out, nil
}

var envNameRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,31}$`)

// findDefinition 找运行环境定义
func findEnvDefinition(t EnvType) (EnvDefinition, bool) {
	for _, d := range envCatalog() {
		if d.Type == t {
			return d, true
		}
	}
	return EnvDefinition{}, false
}

// resolveSource 解析镜像源前缀
func resolveSource(def EnvDefinition, req *InstallEnvRequest) (EnvSource, string, error) {
	for _, src := range def.Sources {
		if src.ID == req.SourceID {
			prefix := src.Prefix
			if src.ID == "custom" {
				prefix = strings.TrimSpace(req.CustomPrefix)
				prefix = strings.TrimSuffix(prefix, "/")
			}
			return src, prefix, nil
		}
	}
	return EnvSource{}, "", fmt.Errorf("未知镜像源: %s", req.SourceID)
}

// envBaseImage 由源前缀 + 镜像仓库 + 版本 + tag 后缀构造基础镜像
func envBaseImage(prefix, version, repo, suffix string) string {
	if prefix == "" {
		return repo + ":" + version + suffix
	}
	return prefix + "/" + repo + ":" + version + suffix
}

// phpBaseImage 由源前缀 + 版本构造 PHP 基础镜像
func phpBaseImage(prefix, version string) string {
	return envBaseImage(prefix, version, "php", "-fpm")
}

// goBaseImage 由源前缀 + 版本构造 Go 基础镜像
func goBaseImage(prefix, version string) string {
	return envBaseImage(prefix, version, "golang", "")
}

// definitionBaseImage 按运行环境定义构造基础镜像
func definitionBaseImage(def EnvDefinition, prefix, version string) string {
	return envBaseImage(prefix, version, def.ImageRepo, def.TagSuffix)
}

// nonBuiltinExtensions 过滤出需要编译的扩展（排除官方镜像自带的）
func (s *EnvironmentService) nonBuiltinExtensions(reqExts []string) []string {
	builtin := map[string]bool{}
	valid := map[string]bool{}
	php, _ := findEnvDefinition(EnvPHP)
	for _, e := range php.Extensions {
		valid[e.ID] = true
		if e.Builtin {
			builtin[e.ID] = true
		}
	}
	out := []string{}
	for _, id := range reqExts {
		if valid[id] && !builtin[id] {
			out = append(out, id)
		}
	}
	return out
}

// buildPHPDockerfile 生成带扩展的 PHP Dockerfile
func buildPHPDockerfile(base string, exts []string) (string, error) {
	core := []string{}
	pecl := []string{}
	valid := map[string]EnvExtension{}
	php, _ := findEnvDefinition(EnvPHP)
	for _, e := range php.Extensions {
		valid[e.ID] = e
	}
	for _, id := range exts {
		e, ok := valid[id]
		if !ok {
			return "", fmt.Errorf("不支持的 PHP 扩展: %s", id)
		}
		if e.Category == "pecl" {
			pecl = append(pecl, id)
		} else {
			core = append(core, id)
		}
	}

	var b strings.Builder
	b.WriteString("FROM " + base + "\n")
	b.WriteString("LABEL managed-by=upanel env=php\n")

	// gd 需要系统依赖，单独处理
	needGD := false
	for _, e := range core {
		if e == "gd" {
			needGD = true
		}
	}
	if needGD {
		b.WriteString("RUN apt-get update && apt-get install -y --no-install-recommends \\\n")
		b.WriteString("      libfreetype6-dev libjpeg62-turbo-dev libpng-dev \\\n")
		b.WriteString("    && docker-php-ext-configure gd --with-freetype --with-jpeg \\\n")
		b.WriteString("    && rm -rf /var/lib/apt/lists/*\n")
	}
	if len(core) > 0 {
		b.WriteString("RUN docker-php-ext-install -j$(nproc)")
		for _, e := range core {
			b.WriteString(" " + e)
		}
		b.WriteString("\n")
	}
	if len(pecl) > 0 {
		b.WriteString("RUN pecl install")
		for _, e := range pecl {
			b.WriteString(" " + e)
		}
		b.WriteString(" \\\n    && docker-php-ext-enable")
		for _, e := range pecl {
			b.WriteString(" " + e)
		}
		b.WriteString("\n")
	}
	return b.String(), nil
}

// InstallEnv 安装运行环境（同步执行，异步封装在任务层）
func (s *EnvironmentService) InstallEnv(req *InstallEnvRequest) (*InstalledEnv, error) {
	if err := s.dockerReady(); err != nil {
		return nil, err
	}
	def, ok := findEnvDefinition(EnvType(req.Type))
	if !ok {
		return nil, fmt.Errorf("不支持的运行环境类型: %s", req.Type)
	}
	version := strings.TrimSpace(req.Version)
	verOK := false
	var major string
	for _, v := range def.Versions {
		if v.Version == version {
			verOK = true
			major = v.Major
			break
		}
	}
	if !verOK {
		return nil, fmt.Errorf("不支持的版本 %s", version)
	}
	src, prefix, err := resolveSource(def, req)
	if err != nil {
		return nil, err
	}
	if src.ID == "custom" && prefix == "" {
		return nil, fmt.Errorf("自定义镜像源前缀不能为空")
	}

	name := fmt.Sprintf("%s-%s", req.Type, strings.ReplaceAll(version, ".", "-"))
	if _, err := os.Stat(s.metaPath(name)); err == nil {
		return nil, fmt.Errorf("运行环境 %s 已安装", name)
	}

	envDir := filepath.Join(s.baseDir(), name)
	if err := os.MkdirAll(envDir, 0755); err != nil {
		return nil, fmt.Errorf("创建运行环境目录失败: %w", err)
	}

	var baseImage, finalImage string
	switch def.Type {
	case EnvPHP:
		baseImage = phpBaseImage(prefix, version)
		finalImage = "upanel-env/php:" + version
		// 过滤掉官方镜像已自带的扩展，只有真正需要编译的扩展才触发 build。
		// 这样绝大多数安装只是拉镜像 + 打 tag（秒级），避免在小机器上长时间编译拖垮服务器。
		buildExts := s.nonBuiltinExtensions(req.Extensions)
		if err := s.rt.PullImage(baseImage, nil); err != nil {
			return nil, err
		}
		if len(buildExts) == 0 {
			if err := s.rt.TagImage(baseImage, finalImage); err != nil {
				return nil, err
			}
		} else {
			dockerfile, err := buildPHPDockerfile(baseImage, buildExts)
			if err != nil {
				return nil, err
			}
			if err := s.rt.BuildImage(dockerfile, finalImage, nil, nil); err != nil {
				return nil, err
			}
		}
	default:
		// Go / Java / Node.js / Python / Ruby 等无需编译扩展：
		// 拉取对应版本的基础镜像后打一个本地 tag，便于统一管理。
		if def.ImageRepo == "" {
			return nil, fmt.Errorf("运行环境 %s 未配置镜像仓库", def.Type)
		}
		baseImage = definitionBaseImage(def, prefix, version)
		finalImage = fmt.Sprintf("upanel-env/%s:%s", def.Type, version)
		if err := s.rt.PullImage(baseImage, nil); err != nil {
			return nil, err
		}
		if err := s.rt.TagImage(baseImage, finalImage); err != nil {
			return nil, err
		}
	}

	env := &InstalledEnv{
		Name:        name,
		Type:        def.Type,
		Version:     version,
		Major:       major,
		SourceID:    src.ID,
		Source:      src.Name,
		Image:       finalImage,
		BaseImage:   baseImage,
		Extensions:  req.Extensions,
		Status:      "running", // 镜像已就绪即可被建站使用
		Path:        envDir,
		InstalledAt: time.Now(),
	}
	if err := s.saveMeta(env); err != nil {
		_ = os.RemoveAll(envDir)
		return nil, err
	}
	return env, nil
}

func (s *EnvironmentService) saveMeta(env *InstalledEnv) error {
	data, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(env.Path, "env.json"), data, 0644)
}

// SaveMeta 更新环境元数据（供状态维护使用）
func (s *EnvironmentService) SaveMeta(env *InstalledEnv) error {
	return s.saveMeta(env)
}

// DeleteEnv 卸载运行环境（删除镜像与元数据，不影响引用它的站点容器）
func (s *EnvironmentService) DeleteEnv(name string) error {
	meta := s.metaPath(name)
	data, err := os.ReadFile(meta)
	if err != nil {
		return fmt.Errorf("运行环境不存在: %s", name)
	}
	var env InstalledEnv
	if json.Unmarshal(data, &env) != nil {
		return fmt.Errorf("运行环境元数据损坏: %s", name)
	}
	_ = s.rt.RemoveImage(env.Image)
	return os.RemoveAll(filepath.Join(s.baseDir(), name))
}

// FindEnvImage 按类型+版本查找已安装运行环境的镜像（供建站使用）
func FindEnvImage(envType, version string) string {
	cfg := config.Current()
	root := filepath.Join(cfg.DataPath, "environments", fmt.Sprintf("%s-%s", envType, strings.ReplaceAll(version, ".", "-")), "env.json")
	data, err := os.ReadFile(root)
	if err != nil {
		return ""
	}
	var env InstalledEnv
	if json.Unmarshal(data, &env) != nil {
		return ""
	}
	return env.Image
}

// ResolveEnvImage 按运行环境名解析镜像，并校验类型。
// 返回 (image, major, version, error)。major 用于站点配置中的版本展示。
func ResolveEnvImage(name string, envType EnvType) (string, string, string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", "", fmt.Errorf("运行环境名不能为空")
	}
	cfg := config.Current()
	meta := filepath.Join(cfg.DataPath, "environments", name, "env.json")
	data, err := os.ReadFile(meta)
	if err != nil {
		return "", "", "", fmt.Errorf("运行环境 %s 未安装或不存在", name)
	}
	var env InstalledEnv
	if json.Unmarshal(data, &env) != nil {
		return "", "", "", fmt.Errorf("运行环境 %s 元数据损坏", name)
	}
	if env.Type != envType {
		return "", "", "", fmt.Errorf("运行环境 %s 类型不匹配", name)
	}
	return env.Image, env.Major, env.Version, nil
}

// ===== 异步安装任务 =====

type EnvInstallTask struct {
	ID         string        `json:"id"`
	Type       string        `json:"type"`
	Version    string        `json:"version"`
	Status     string        `json:"status"` // running | success | failed
	Message    string        `json:"message"`
	Env        *InstalledEnv `json:"env,omitempty"`
	StartedAt  time.Time     `json:"startedAt"`
	FinishedAt *time.Time    `json:"finishedAt,omitempty"`
}

var (
	envTaskMu  sync.Mutex
	envTasks   = map[string]*EnvInstallTask{}
	envTaskTTL = 30 * time.Minute
	// 单个安装任务的最长执行时间；超时后强制标记失败，避免任务永远处于 running，
	// 导致前端「开始安装」按钮一直转圈。
	envInstallTimeout = 20 * time.Minute
)

func (s *EnvironmentService) StartInstall(req *InstallEnvRequest) (string, error) {
	if err := s.dockerReady(); err != nil {
		return "", err
	}
	def, ok := findEnvDefinition(EnvType(req.Type))
	if !ok {
		return "", fmt.Errorf("不支持的运行环境类型: %s", req.Type)
	}
	version := strings.TrimSpace(req.Version)
	verOK := false
	for _, v := range def.Versions {
		if v.Version == version {
			verOK = true
			break
		}
	}
	if !verOK {
		return "", fmt.Errorf("不支持的版本 %s", version)
	}
	name := fmt.Sprintf("%s-%s", req.Type, strings.ReplaceAll(version, ".", "-"))
	if _, err := os.Stat(s.metaPath(name)); err == nil {
		return "", fmt.Errorf("运行环境 %s 已安装", name)
	}

	envTaskMu.Lock()
	now := time.Now()
	for id, t := range envTasks {
		if t.FinishedAt != nil && now.Sub(*t.FinishedAt) > envTaskTTL {
			delete(envTasks, id)
		}
	}
	id := fmt.Sprintf("%d-%s", now.UnixNano(), name)
	task := &EnvInstallTask{
		ID:        id,
		Type:      req.Type,
		Version:   version,
		Status:    "running",
		Message:   "正在准备运行环境，首次安装可能需要几分钟…",
		StartedAt: now,
	}
	envTasks[id] = task
	envTaskMu.Unlock()

	go func() {
		type installResult struct {
			env *InstalledEnv
			err error
		}
		done := make(chan installResult, 1)
		go func() {
			env, err := s.InstallEnv(req)
			done <- installResult{env: env, err: err}
		}()

		var res installResult
		timer := time.NewTimer(envInstallTimeout)
		defer timer.Stop()
		select {
		case res = <-done:
		case <-timer.C:
			res.err = fmt.Errorf("安装超时（%s），请检查 Docker 状态与镜像源后重试", envInstallTimeout)
		}

		finished := time.Now()
		envTaskMu.Lock()
		defer envTaskMu.Unlock()
		if task.FinishedAt != nil {
			return
		}
		task.FinishedAt = &finished
		if res.err != nil {
			task.Status = "failed"
			task.Message = res.err.Error()
			return
		}
		task.Status = "success"
		task.Message = "安装成功"
		task.Env = res.env
	}()
	return id, nil
}

func GetEnvInstallTask(id string) (*EnvInstallTask, bool) {
	envTaskMu.Lock()
	defer envTaskMu.Unlock()
	t, ok := envTasks[id]
	if !ok {
		return nil, false
	}
	cp := *t
	return &cp, true
}
