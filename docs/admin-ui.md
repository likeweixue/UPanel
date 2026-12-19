# Wordpowered 后台界面规范

> UPanel 约定：后续新增功能与后台界面，一律遵循本规范；本文件为本地留存副本，来源见文末。

本文记录后台通用界面约定，新增页面时请优先复用已有样式，保持视觉统一。

## 表头菜单（Tabs）

同一页面内需要切换分组时（如「系统设置」的各设置页、「迁移」的来源选择），统一使用表头菜单：

- 菜单栏背景为浅灰 `#f5f5f5`，底部一条分隔线
- 当前选中项为白色背景，并加轻微阴影，与灰色菜单栏形成区分
- 未选中项文字为次要灰色，悬停时加深
- 菜单栏横向排列，不换行；窄屏下可横向滚动
- 暗色模式下菜单栏为深灰，选中项使用卡片背景色

### 结构示例

```html
<div class="card">
    <div class="theme-tabs">
        <a href="?page=settings&tab=site" class="theme-tab active">站点设置</a>
        <a href="?page=settings&tab=article" class="theme-tab">文章设置</a>
        <a href="?page=settings&tab=mail" class="theme-tab">邮箱设置</a>
    </div>

    <!-- 当前选中项的内容 -->
</div>
```

- `.theme-tabs`：菜单栏容器，放在 `.card` 顶部时会自动贴合卡片边缘
- `.theme-tab`：单个菜单项，当前项追加 `.active`
- 菜单项可以是 `<a>` 链接，也可以是 `<button type="button">`

### 使用约定

1. 后续后台页面的顶部切换菜单一律复用 `.theme-tabs` / `.theme-tab`，不再新造卡片或按钮组样式。
2. 菜单项数量建议 2–9 个，文案保持简短；超出时依赖横向滚动。
3. 选中项由服务端渲染 `.active`（如 `?tab=`、`?source=`），刷新后仍能定位到当前分组。
4. 暗色模式样式已统一在 `html.dark-mode .theme-tabs` 中，无需在页面内单独覆盖。

当前使用位置：系统设置（`?page=settings&tab=...`）、迁移（`?page=migrate&source=...`）。

---

来源：https://github.com/likeweixue/wordpowered/blob/main/docs/admin-ui.md
