package service

import (
	"strings"
	"testing"
	"time"
)

func TestEnvCatalog(t *testing.T) {
	catalog := envCatalog()
	wantTypes := []EnvType{EnvPHP, EnvGo, EnvJava, EnvNode, EnvPython, EnvRuby}
	if len(catalog) != len(wantTypes) {
		t.Fatalf("期望 %d 类运行环境，实际 %d", len(wantTypes), len(catalog))
	}
	byType := map[EnvType]EnvDefinition{}
	for _, def := range catalog {
		byType[def.Type] = def
		if def.ImageRepo == "" {
			t.Errorf("%s 缺少镜像仓库配置", def.Type)
		}
		if len(def.Versions) == 0 || len(def.Majors) == 0 {
			t.Errorf("%s 缺少版本配置", def.Type)
		}
		majors := map[string]bool{}
		for _, m := range def.Majors {
			majors[m] = true
		}
		for _, v := range def.Versions {
			if !majors[v.Major] {
				t.Errorf("%s 版本 %s 的大版本 %s 不在 majors 中", def.Type, v.Version, v.Major)
			}
		}
	}
	for _, typ := range wantTypes {
		if _, ok := byType[typ]; !ok {
			t.Errorf("缺少运行环境: %s", typ)
		}
	}
	if len(byType[EnvPHP].Extensions) < 10 {
		t.Errorf("PHP 扩展不完整: %d", len(byType[EnvPHP].Extensions))
	}
}

func TestPHPBaseImage(t *testing.T) {
	cases := []struct{ prefix, version, want string }{
		{"", "8.2.26", "php:8.2.26-fpm"},
		{"docker.m.daocloud.io/library", "8.2.26", "docker.m.daocloud.io/library/php:8.2.26-fpm"},
		{"registry.example.com/library", "7.4.33", "registry.example.com/library/php:7.4.33-fpm"},
	}
	for _, c := range cases {
		if got := phpBaseImage(c.prefix, c.version); got != c.want {
			t.Errorf("phpBaseImage(%q,%q) = %q, want %q", c.prefix, c.version, got, c.want)
		}
	}
}

func TestGoBaseImage(t *testing.T) {
	if got := goBaseImage("", "1.23.4"); got != "golang:1.23.4" {
		t.Errorf("官方 Go 镜像错误: %s", got)
	}
	if got := goBaseImage("docker.m.daocloud.io/library", "1.23.4"); got != "docker.m.daocloud.io/library/golang:1.23.4" {
		t.Errorf("镜像源 Go 镜像错误: %s", got)
	}
}

func TestNewEnvBaseImages(t *testing.T) {
	cases := []struct {
		envType EnvType
		prefix  string
		version string
		want    string
	}{
		{EnvJava, "", "21", "eclipse-temurin:21-jdk"},
		{EnvJava, "docker.m.daocloud.io/library", "17", "docker.m.daocloud.io/library/eclipse-temurin:17-jdk"},
		{EnvNode, "", "22.12.0", "node:22.12.0"},
		{EnvPython, "docker.m.daocloud.io/library", "3.12.8", "docker.m.daocloud.io/library/python:3.12.8"},
		{EnvRuby, "", "3.3.5", "ruby:3.3.5"},
	}
	for _, c := range cases {
		def, ok := findEnvDefinition(c.envType)
		if !ok {
			t.Errorf("未找到运行环境 %s", c.envType)
			continue
		}
		if got := definitionBaseImage(def, c.prefix, c.version); got != c.want {
			t.Errorf("%s 基础镜像 = %q, want %q", c.envType, got, c.want)
		}
	}
}

func TestBuildPHPDockerfile(t *testing.T) {
	// 默认扩展：core，无 PECL
	df, err := buildPHPDockerfile("php:8.2.26-fpm", []string{"pdo_mysql", "mysqli", "opcache"})
	if err != nil {
		t.Fatalf("生成 Dockerfile 失败: %v", err)
	}
	if !strings.Contains(df, "FROM php:8.2.26-fpm") {
		t.Errorf("缺少 FROM 指令: %s", df)
	}
	if !strings.Contains(df, "docker-php-ext-install") {
		t.Errorf("缺少扩展安装指令: %s", df)
	}
	if strings.Contains(df, "apt-get") {
		t.Errorf("无系统依赖时不应有 apt-get: %s", df)
	}

	// gd 需要系统依赖
	df2, err := buildPHPDockerfile("php:8.2.26-fpm", []string{"gd"})
	if err != nil {
		t.Fatalf("生成带 gd 的 Dockerfile 失败: %v", err)
	}
	if !strings.Contains(df2, "apt-get") || !strings.Contains(df2, "libpng-dev") {
		t.Errorf("gd 应安装系统依赖: %s", df2)
	}
	if !strings.Contains(df2, "docker-php-ext-configure gd") {
		t.Errorf("gd 应配置 configure: %s", df2)
	}

	// PECL 扩展
	df3, err := buildPHPDockerfile("php:8.2.26-fpm", []string{"redis", "mongodb"})
	if err != nil {
		t.Fatalf("生成带 PECL 的 Dockerfile 失败: %v", err)
	}
	if !strings.Contains(df3, "pecl install redis mongodb") || !strings.Contains(df3, "docker-php-ext-enable redis mongodb") {
		t.Errorf("PECL 扩展指令错误: %s", df3)
	}

	// 非法扩展应报错
	if _, err := buildPHPDockerfile("php:8.2.26-fpm", []string{"not-a-real-ext"}); err == nil {
		t.Error("非法扩展应返回错误")
	}
}

func TestNonBuiltinExtensions(t *testing.T) {
	s := &EnvironmentService{}
	// 只选自带扩展 -> 无需编译
	got := s.nonBuiltinExtensions([]string{"pdo_mysql", "mysqli", "opcache"})
	if len(got) != 0 {
		t.Errorf("自带扩展不应触发编译: %v", got)
	}
	// 混合：自带 + 需编译 -> 只返回需编译的
	got = s.nonBuiltinExtensions([]string{"pdo_mysql", "gd", "redis"})
	if len(got) != 2 || got[0] != "gd" || got[1] != "redis" {
		t.Errorf("过滤结果错误: %v", got)
	}
	// 非法扩展被忽略
	got = s.nonBuiltinExtensions([]string{"not-real", "zip"})
	if len(got) != 1 || got[0] != "zip" {
		t.Errorf("非法扩展未被忽略: %v", got)
	}
}

func TestDockerReadyWithoutRuntime(t *testing.T) {
	s := &EnvironmentService{}
	err := s.dockerReady()
	if err == nil || !strings.Contains(err.Error(), "Docker 未连接") {
		t.Fatalf("无运行时应返回明确错误，实际: %v", err)
	}
}

func TestEnvInstallTimeoutGuard(t *testing.T) {
	if envInstallTimeout <= 0 || envInstallTimeout > 60*time.Minute {
		t.Fatalf("安装任务超时时间不合理: %v", envInstallTimeout)
	}
	task := &EnvInstallTask{ID: "guard-test", Status: "running"}
	envTaskMu.Lock()
	envTasks[task.ID] = task
	envTaskMu.Unlock()
	defer func() {
		envTaskMu.Lock()
		delete(envTasks, task.ID)
		envTaskMu.Unlock()
	}()
	got, ok := GetEnvInstallTask("guard-test")
	if !ok || got.Status != "running" {
		t.Fatalf("任务查询失败: ok=%v task=%+v", ok, got)
	}
	got.Status = "success"
	if task.Status != "running" {
		t.Error("GetEnvInstallTask 应返回副本，不能让外部修改内部任务状态")
	}
}

func TestResolveSource(t *testing.T) {
	def := envCatalog()[0]
	// 官方默认
	src, prefix, err := resolveSource(def, &InstallEnvRequest{SourceID: "official"})
	if err != nil || prefix != "" {
		t.Errorf("官方源解析错误: src=%v prefix=%q err=%v", src, prefix, err)
	}
	// 自定义
	src, prefix, err = resolveSource(def, &InstallEnvRequest{SourceID: "custom", CustomPrefix: "mirror.example.com/library"})
	if err != nil || src.ID != "custom" || prefix != "mirror.example.com/library" {
		t.Errorf("自定义源解析错误: prefix=%q err=%v", prefix, err)
	}
	// 未知源
	if _, _, err := resolveSource(def, &InstallEnvRequest{SourceID: "unknown"}); err == nil {
		t.Error("未知镜像源应返回错误")
	}
}
