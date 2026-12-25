# Windows 稳定性验收

以下测试使用模拟时钟、合成数据或隔离目录，不读写日常使用的 `activity.db`。测试通过不等于已完成 0.3 真机验收。

## 可重复检查

在 Windows x64 项目目录运行 `npm ci`、`npm run verify` 和 `npm run test:ui`。`verify` 会生成测试程序。桌面测试会短暂打开独立的预览窗口。

```powershell
& '.\build\Mestor_T_FocusIsland.test.exe' '-test.run=^TestNativeDesktop$' '-desktop-smoke=6s' '-test.timeout=45s' '-test.v'
& '.\build\Mestor_T_FocusIsland.test.exe' '-test.run=^$' '-test.bench=BenchmarkIslandHistory' '-test.benchmem' '-test.benchtime=1s' '-test.count=3'
```

| 检查 | 本机结果 | 边界 |
| --- | --- | --- |
| 连续采样 | 模拟 8 小时共 28,800 秒，三种分类各 9,600 秒 | 秒按采样时刻归属，跨日、周、月同时切换，午夜前后分别 14,399 和 14,401 秒 |
| 写入失败 | 数据库只读时暂停并报告异常，恢复可写后再次执行暂停逻辑，只计入一次 | 属于数据层重试测试，不代表界面有独立重试按钮 |
| 异常退出 | 19 秒样本中已提交的 10 秒和偏好保留，重开时暂停 | 跳过应用关闭前的写入，丢失内存尾部 9 秒；不模拟断电或 SQLite 文件损坏。持续写入失败时损失可能更大 |
| Windows 桌面 | 默认暂停，托盘隐藏和恢复通过 | 使用 `build/smoke` 和独立窗口类 |
| Edge 界面 | 中英文、紧凑态、四种光照、动效与安静模式、徽章、清空重置、PNG 和 CSV 入口通过 | 使用模拟桌面接口，未操作系统保存对话框；PNG 尺寸校验和重新编码另有 Go 测试 |

## 0.2.9 排行图标

```powershell
& '.\build\Mestor_T_FocusIsland.test.exe' '-test.run=^TestNativeDesktop$' '-desktop-smoke=1s' '-check-icons' '-test.timeout=35s' '-test.v'
```

隔离数据库写入合成应用记录和 Windows 共享图标，再重新打开。WebView2 在暂停、无前台应用时成功从排行解码 32 × 32 PNG。Edge 测试覆盖托盘期间新增图标、切换周期不重复读取、缺图回退和忽略。Go 测试覆盖默认不保存、主动开启、关闭、忽略、清空和失败重试。尚未逐个验证第三方应用是否提供可读图标。

## 0.2.8 启动、唤醒与升级

```powershell
& '.\build\Mestor_T_FocusIsland.test.exe' '-test.run=^TestNativeDesktop$' '-desktop-smoke=1s' '-missing-show' '-test.timeout=35s' '-test.v'
& '.\build\Mestor_T_FocusIsland.test.exe' '-test.run=^TestNativeDesktop$' '-desktop-smoke=350ms' '-restore-cycles=8' '-test.timeout=45s' '-test.v'
```

- 隔离窗口使用 `-missing-show` 模拟首次未显示。修复前页面已就绪但 `IsWindowVisible` 为 0；加入一次性检查后，普通启动、模拟漏显、快速隐藏和 8 轮收起、隐藏、恢复均通过。只复现了现象，尚未确定原始偶发问题的根因。
- `TestPowerNotifications` 调用实际注册的电源回调，用虚拟时钟推进 8 小时。暂停不自启、连续时长重置、只读失败后重试、快速休眠唤醒和手动暂停通过。Edge 模拟唤醒时，暂停的紧凑态只刷新一次，隐藏状态不刷新。没有让测试机实际休眠。
- `TestUpgradeFromV02` 用旧版表结构创建隔离数据库，跨日合计专注 150 秒、当天 60 秒。升级后保留英文、分类、时薪、下班时间和空闲阈值，新增光照和安静模式使用默认值；取消忽略并重开后找回原有 25 秒。未读取真实用户目录或修改注册表。

## 历史查询基线

内存 SQLite，365 天 × 100 个应用，每条 300 秒。三轮计时取中位数。仅测 Go 的 `tracker.snapshot`，不含磁盘、进程读取、WebView2、IPC、绘图或整个应用内存。

| 场景 | 0.2.6 每次耗时 / 分配量 | 0.2.7 每次耗时 / 分配量 |
| --- | ---: | ---: |
| 紧凑态 `live` | 32 ns / 0 B | 28 ns / 0 B |
| 今日统计与缓存成长 `island` | 0.177 ms / 约 25 KiB | 207 ns / 80 B |
| 强制每次重建历史汇总 | 29.25 ms / 约 32 KiB | 34.31 ms / 约 10 KiB |

0.2.7 将今日合计与累计值一起缓存，不再为每秒的岛屿刷新查询应用排行。代价是冷查询稍慢。跨日、偏好保存、清空后重新汇总；统计和 CSV 继续使用完整排行。

## 桌面短测

```powershell
& '.\build\Mestor_T_FocusIsland.test.exe' '-test.run=^TestNativeDesktop$' '-desktop-smoke=5s' '-profile-seconds=12' '-restore-cycles=3' '-test.timeout=120s' '-test.v'
```

Windows x64，暂停记录，默认动画。按展开、紧凑、隐藏顺序，测量测试进程及其 WebView2 子进程（本机共 7 个）。每段间隔约 13.5 秒，CPU 为进程树累计 CPU 时间差除以实测时间和逻辑处理器数，专用内存为每段末尾的 Private Bytes 合计，不等于物理驻留内存。测量脚本独立运行，不计入进程树。可加 `-hardware` 对照硬件加速。以下历史对照在性能模式下显式显示窗口；从 0.2.8 起所有模式均检查首次可见性。

| 状态 | 0.2.6 CPU / MiB | 0.2.7 CPU / MiB |
| --- | ---: | ---: |
| 展开 | 4.236% / 291.8 | 0.366% / 202.3 |
| 紧凑 | 0.289% / 305.8 | 0.103% / 195.6 |
| 托盘 | 0.103% / 305.8 | 0.084% / 196.1 |

以上为单机短时样本，不是资源上限。不同测试轮次的展开态 CPU 波动较大，不能据此推断长时间耗电。同版开启硬件加速的对照里，托盘专用内存为 299.1 MiB。普通启动及连续 12 轮收起、隐藏和恢复通过，但隔离启动曾出现 WebView 内容已就绪而 Windows 外层窗口不可见，硬件加速对照中也出现过恢复后画布等待超时。

Edge 另用延迟响应复现了恢复时的重复轮询：快照尚未返回，下一秒的请求便使旧结果失效。现已让自动轮询等待当前请求结束，用户操作仍可立即切换视图。该竞态不一定是上述原生窗口问题的唯一原因，仍需多环境冷启动验证。

## 0.3 待验收

- 真机运行一个工作日，分展开、紧凑、托盘三种状态记录 CPU、进程树内存、句柄和唤醒后计时，核对是否持续增长。
- 两台不同缩放比例的显示器之间拖动、断开副屏、改变任务栏位置，确认窗口仍可操作。
- 验证锁屏、休眠、系统恢复、只读目录、大文件导出取消，以及系统保存对话框的覆盖行为。
- 用隔离的旧版程序实际升级并检查启动项、分类、空闲阈值与历史总数。另用全新 Windows 用户验证免安装启动。
