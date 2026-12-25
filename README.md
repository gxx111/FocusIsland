# FocusIsland · 专注岛

Windows 桌面上的个人应用计时器。收起时显示当前应用、分类和连续使用时间；展开后看今日、本周、本月的应用排行、专注和摸鱼时间。**0.1.0 本地预览版，尚未发布。**

## 运行

Windows 10/11 x64，需要 Microsoft Edge WebView2 运行时。在便携包中解压并双击 `Mestor_T_FocusIsland.exe`。无需账号、服务器、管理员权限、Go 或 Node.js 开发环境。便携指免安装，记录保存在当前 Windows 用户目录，不随 EXE 移动。

1. 每次启动默认暂停。点「开始记录」，切换到其他应用。没有历史数据时自动收起。
2. 拖动小岛左侧手柄调整位置。点应用名或下箭头展开；上箭头或 Esc 回到顶部。电源图标退出。
3. 在排行中选择「专注 / 摸鱼 / 其他 / 忽略」。同名程序合并，分类会重新应用到历史统计。忽略会隐藏历史并停止新增；在设置里恢复默认分类后旧记录重新显示。
4. 在设置中填写下班时间、空闲阈值和可选时薪。设为 0 隐藏金额。预估收入 = 当前时薪 × 所选周期的活跃秒数 / 3600，包含摸鱼部分。不是实际考勤或薪资结算。

本周从当地时间周一开始，本月从 1 日开始。每秒采样一次，短于一秒的切换可能漏记。无法读取的进程不计入统计。系统无输入达到阈值后停止计时，观看长视频等场景也可能进入空闲。浏览器默认归其他，不识别网站。获取不到图标时显示首字母。

## 从源码构建

在 Windows x64 上使用 Go 1.26、Node.js 24、npm、PowerShell 和 Edge，运行：

```powershell
npm ci
npm run verify
npm run test:ui
npm run package
```

`npm run verify` 构建内嵌资源，运行 Go 和前端逻辑测试、`go vet`。`npm run test:ui` 需要已构建的 `dist/` 和 Edge，使用模拟桌面接口，不读写真实统计。`npm run package` 产生以下文件并输出 SHA-256：

```text
build/release/Mestor_T_FocusIsland.exe
build/release/Mestor_T_FocusIsland-Portable.zip
build/release/SHA256SUMS.txt
```

`npm run debug` 构建保留调试符号的 `Mestor_T_FocusIsland_Debug.exe`。发布前需要在实际 Windows 设备验证缩放、锁屏、系统休眠和长时间运行。当前本地构建未做代码签名。

详细说明：[产品与路线图](docs/PRODUCT.md) · [隐私](PRIVACY.md) · [开发约定](AGENTS.md)
