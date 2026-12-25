# FocusIsland · 专注岛

上班养岛，下班看海。FocusIsland 是一款 Windows 桌面应用计时器，收起时显示当前应用、分类和连续使用时间，展开后能看小岛成长、查用时、保存今日明信片。**0.2.8 桌面预览版，像素场景为程序绘制的预览，尚未正式发布。**

## 我的岛

- 第一次打开先点「开始记录」。累计 5 分钟活跃时间升到 2 级，15 分钟出现小屋。专注让岛上开花，摸鱼也能解锁沙滩伞。暂停不扣分，没有连续签到要求。
- 点小满听它说话，点雨云切换小雨，点奖章查看解锁进度。光照默认跟随本地时间，可在偏好设置中固定为清晨、晴昼、落日或星夜，或打开安静模式停止循环动画。
- 「统计」按日、周、月看应用排行。岛屿等级和徽章按全部可见历史计算，修改分类或忽略应用会重新计算，清空记录会重置成长。
- 「明信片」按今天的时间分配生成称号。有记录时可保存 864 × 864 PNG，只展示岛屿、日期、等级、称号与三类时长，不含应用名和收入。保存不会自动分享。

## 运行

Windows 10/11 x64，需要 Microsoft Edge WebView2 运行时。在便携包中解压并双击 `Mestor_T_FocusIsland.exe`。无需账号、服务器、管理员权限、Go 或 Node.js 开发环境。便携指免安装，记录保存在当前 Windows 用户目录，不随 EXE 移动。

预览包：登录 GitHub 后，从 [Windows preview](https://github.com/gxx111/FocusIsland/actions/workflows/windows.yml) 选择 `main` 上成功的构建，在 Artifacts 下载 `FocusIsland-windows-x64`，解压外层文件及其中的便携 ZIP。仅运行来源可信且符合设备管理要求的程序。

升级时先退出旧版，再打开新版，同一 Windows 用户的历史数据和分类沿用。若已启用登录启动，移动 EXE 或更换目录前先在旧版关闭该选项并保存，再到新位置重新开启。

1. 每次启动默认暂停。点「开始记录」，切换到其他应用。没有历史数据时自动收起。
2. 拖动小岛左侧手柄调整位置。点应用名或下箭头展开；上箭头或 Esc 回到顶部。电源图标退出。
3. 在排行中选择「专注 / 摸鱼 / 其他 / 忽略」。同名程序合并，分类会重新应用到历史统计。忽略会隐藏历史并停止新增；在设置里恢复默认分类后旧记录重新显示。
4. 在设置中填写下班时间、空闲阈值和可选时薪。设为 0 隐藏金额。预估收入 = 当前时薪 × 所选周期的活跃秒数 / 3600，包含摸鱼部分。不是实际考勤或薪资结算。
5. 点减号隐藏到托盘，保留原有计时状态。左键点托盘图标恢复面板，右键菜单可开始、暂停、显示、隐藏或退出。再次打开同一版本也会尝试恢复窗口。
6. 在偏好设置切换简体中文或 English，可选「登录 Windows 时启动」，保存生效。默认关闭；登录后仍需手动开始记录。启动项不可用时请检查系统权限或其他版本的启动项。
7. 点应用排行旁的下载按钮，选择 CSV 保存位置。按所选周期汇总全部未忽略的分类，不受排行筛选影响。文件为 UTF-8 BOM，包含起止日期、应用名、分类标识和秒数，不含时薪或金额。取消不写文件。

收到 Windows 休眠通知时停止采样。唤醒后保持原有记录开关，连续使用时长从新采样开始，不补记休眠时间。托盘中的窗口不会因此展开。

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
build/release/0.2.8/Mestor_T_FocusIsland.exe
build/release/0.2.8/Mestor_T_FocusIsland-Portable.zip
build/release/0.2.8/SHA256SUMS.txt
```

`npm run debug` 构建保留调试符号的 `Mestor_T_FocusIsland_Debug.exe`。在交互式 Windows 桌面完成 verify 后，可额外运行 `.\build\Mestor_T_FocusIsland.test.exe -test.run=TestNativeDesktop -desktop-smoke=5s -test.timeout=30s`。它使用独立的 `build/smoke` 数据目录，检查默认暂停、托盘、隐藏和恢复。发布前仍需在实际 Windows 设备验证多屏混合缩放、登录启动、锁屏、系统休眠和长时间运行。当前本地构建未做代码签名。

详细说明：[产品与路线图](docs/PRODUCT.md) · [小岛成长规则](docs/ISLAND.md) · [性能实测与待验收项](docs/RELIABILITY.md) · [隐私](PRIVACY.md) · [开发约定](AGENTS.md)
